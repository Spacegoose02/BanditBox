package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/spacegoose02/banditbox/server/internal/schema"
	"github.com/spacegoose02/banditbox/server/internal/syncdoc"
)

// historyKeep is how many earlier versions of each layout are kept.
const historyKeep = 50

// ErrVersionConflict means the layout changed since the caller read it.
var ErrVersionConflict = errors.New("layout changed since it was read")

// ProfileSummary is one row of the profile list.
type ProfileSummary struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Version int64     `json:"version"`
	Updated time.Time `json:"updated"`
}

// Layout is a stored layout document with its version.
type Layout struct {
	ProfileID string
	Version   int64
	Doc       json.RawMessage
}

// ListProfiles returns every profile, ordered by id.
func (s *Store) ListProfiles(ctx context.Context) ([]ProfileSummary, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, version, json_extract(doc, '$.profile.name'), updated_at FROM profiles ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ProfileSummary{}
	for rows.Next() {
		var p ProfileSummary
		var updated int64
		if err := rows.Scan(&p.ID, &p.Version, &p.Name, &updated); err != nil {
			return nil, err
		}
		p.Updated = time.UnixMilli(updated).UTC()
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetLayout returns a profile's current layout document.
func (s *Store) GetLayout(ctx context.Context, profileID string) (Layout, error) {
	l := Layout{ProfileID: profileID}
	var doc string
	err := s.db.QueryRowContext(ctx, `SELECT version, doc FROM profiles WHERE id = ?`, profileID).Scan(&l.Version, &doc)
	if errors.Is(err, sql.ErrNoRows) {
		return Layout{}, ErrNotFound
	}
	l.Doc = json.RawMessage(doc)
	return l, err
}

// PutLayout validates doc and saves it as the profile's new layout.
//
// baseVersion is the version the caller edited: if the stored layout has moved on,
// ErrVersionConflict is returned and nothing changes. Use -1 to create a profile
// that must not exist yet. The saved document's version is baseVersion+1 and its
// profileId is forced to match. The previous document is kept in history.
func (s *Store) PutLayout(ctx context.Context, profileID string, baseVersion int64, doc json.RawMessage) (Layout, error) {
	return s.putLayout(ctx, profileID, baseVersion, doc, "")
}

// CreateProfileFrom saves a profile made on a TV. If that same TV already made it (the
// reply to its first try got lost), the stored layout is returned unchanged, so the
// retry doesn't end in a second copy, and created is false. Any other profile with the
// id is ErrVersionConflict.
func (s *Store) CreateProfileFrom(ctx context.Context, deviceID, profileID string, doc json.RawMessage) (l Layout, created bool, err error) {
	l, err = s.putLayout(ctx, profileID, -1, doc, deviceID)
	if !errors.Is(err, ErrVersionConflict) {
		return l, err == nil, err
	}
	var by string
	if err := s.db.QueryRowContext(ctx, `SELECT created_by FROM profiles WHERE id = ?`, profileID).Scan(&by); err != nil {
		return Layout{}, false, err
	}
	if by != deviceID {
		return Layout{}, false, ErrVersionConflict
	}
	l, err = s.GetLayout(ctx, profileID)
	return l, false, err
}

func (s *Store) putLayout(ctx context.Context, profileID string, baseVersion int64, doc json.RawMessage, createdBy string) (Layout, error) {
	var m map[string]any
	if err := json.Unmarshal(doc, &m); err != nil {
		return Layout{}, &ValidationError{Err: fmt.Errorf("not a JSON object: %w", err)}
	}
	next := baseVersion + 1
	m["profileId"] = profileID
	m["version"] = next
	raw, err := json.Marshal(m)
	if err != nil {
		return Layout{}, err
	}
	if err := schema.ValidateLayout(raw); err != nil {
		return Layout{}, &ValidationError{Err: err}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Layout{}, err
	}
	defer tx.Rollback()

	var current int64
	var prevDoc string
	err = tx.QueryRowContext(ctx, `SELECT version, doc FROM profiles WHERE id = ?`, profileID).Scan(&current, &prevDoc)
	exists := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Layout{}, err
	}
	switch {
	case baseVersion == -1 && exists:
		return Layout{}, ErrVersionConflict
	case baseVersion >= 0 && !exists:
		return Layout{}, ErrNotFound
	case exists && current != baseVersion:
		return Layout{}, ErrVersionConflict
	}

	now := time.Now().UnixMilli()
	if exists {
		var prev syncdoc.Doc
		if err := json.Unmarshal([]byte(prevDoc), &prev); err != nil {
			return Layout{}, err
		}
		if err := recordChanges(ctx, tx, profileID, next, "admin", "", "", changedPaths(prev, m)); err != nil {
			return Layout{}, err
		}
	}
	if err := saveVersion(ctx, tx, profileID, next, raw, exists, current, prevDoc, now); err != nil {
		return Layout{}, err
	}
	if createdBy != "" {
		if _, err := tx.ExecContext(ctx, `UPDATE profiles SET created_by = ? WHERE id = ?`, createdBy, profileID); err != nil {
			return Layout{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Layout{}, err
	}
	return Layout{ProfileID: profileID, Version: next, Doc: raw}, nil
}

// saveVersion writes the new document, moving the previous one into history.
func saveVersion(ctx context.Context, tx *sql.Tx, profileID string, next int64, raw []byte, exists bool, current int64, prevDoc string, now int64) error {
	if exists {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR REPLACE INTO layout_history (profile_id, version, doc, saved_at) VALUES (?, ?, ?, ?)`,
			profileID, current, prevDoc, now); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM layout_history WHERE profile_id = ? AND version <= ?`, profileID, current-historyKeep); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM layout_changes WHERE profile_id = ? AND version <= ?`, profileID, next-changesKeep); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx,
		`INSERT INTO profiles (id, version, doc, updated_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET version = excluded.version, doc = excluded.doc, updated_at = excluded.updated_at`,
		profileID, next, string(raw), now)
	return err
}

// DeleteProfile removes a profile and its history.
func (s *Store) DeleteProfile(ctx context.Context, profileID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM profiles WHERE id = ?`, profileID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	for _, q := range []string{
		`DELETE FROM layout_history WHERE profile_id = ?`,
		`DELETE FROM layout_changes WHERE profile_id = ?`,
		`DELETE FROM applied_ops WHERE profile_id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, q, profileID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// LayoutHistory returns the kept earlier versions of a profile's layout, newest first.
func (s *Store) LayoutHistory(ctx context.Context, profileID string) ([]Layout, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT version, doc FROM layout_history WHERE profile_id = ? ORDER BY version DESC`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Layout{}
	for rows.Next() {
		l := Layout{ProfileID: profileID}
		var doc string
		if err := rows.Scan(&l.Version, &doc); err != nil {
			return nil, err
		}
		l.Doc = json.RawMessage(doc)
		out = append(out, l)
	}
	return out, rows.Err()
}

// DefaultProfileID matches the TV app's first profile, so a TV's local profile and
// the server's line up when it first syncs.
const DefaultProfileID = "p_default"

// EnsureDefaultProfile creates the "Home" profile when the server has none.
func (s *Store) EnsureDefaultProfile(ctx context.Context) error {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM profiles`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	doc := json.RawMessage(`{
		"schema": 1,
		"profileId": "p_default",
		"version": 0,
		"profile": { "name": "Home" },
		"rows": [ { "id": "favorites", "type": "apps", "title": "Favorites", "tile": { "size": "large" }, "items": [] } ],
		"topBar": ["clock", "profile", "inputs", "network", "settings"]
	}`)
	_, err := s.PutLayout(ctx, DefaultProfileID, -1, doc)
	return err
}

// UsesMedia reports whether any profile's layout, or an earlier version kept in its
// history, refers to the picture media:sha256-<sha>.
func (s *Store) UsesMedia(ctx context.Context, sha string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM profiles WHERE instr(doc, ?1)) OR EXISTS (SELECT 1 FROM layout_history WHERE instr(doc, ?1))`,
		"media:sha256-"+sha).Scan(&n)
	return n != 0, err
}

// ValidationError means a document doesn't match the schema.
type ValidationError struct{ Err error }

func (e *ValidationError) Error() string { return "invalid layout: " + e.Err.Error() }
func (e *ValidationError) Unwrap() error { return e.Err }

// PushProfile makes the server's copy of a profile win on every TV: changes TVs made
// before now and haven't sent yet are refused as stale, and those TVs take this copy.
func (s *Store) PushProfile(ctx context.Context, profileID string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE profiles SET min_base = version WHERE id = ?`, profileID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
