package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/spacegoose02/banditbox/server/internal/ai"
	"github.com/spacegoose02/banditbox/server/internal/schema"
	"github.com/spacegoose02/banditbox/server/internal/store"
)

const (
	// aiKeySetting holds the admin's Claude API key. It is never sent back to the web UI.
	aiKeySetting = "ai.key"
	maxAIPrompt  = 2000
)

// aiView says whether the AI builder is set up, without the key.
type aiView struct {
	HasKey bool   `json:"hasKey"`
	Model  string `json:"model"`
}

func (s *server) getAI(w http.ResponseWriter, r *http.Request, _ store.Admin) {
	key, err := s.Store.Setting(r.Context(), aiKeySetting)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, aiView{HasKey: key != "", Model: ai.Model})
}

// putAI saves the API key once the Claude API accepts it; an empty key removes it.
func (s *server) putAI(w http.ResponseWriter, r *http.Request, a store.Admin) {
	var b struct {
		Key string `json:"key"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	b.Key = strings.TrimSpace(b.Key)
	if b.Key != "" {
		if strings.ContainsFunc(b.Key, func(c rune) bool { return c <= ' ' || c > '~' }) {
			writeError(w, http.StatusBadRequest, "that doesn't look like an API key")
			return
		}
		if err := s.AI.CheckKey(r.Context(), b.Key); s.aiError(w, r, err) {
			return
		}
	}
	if err := s.Store.SetSetting(r.Context(), aiKeySetting, b.Key); err != nil {
		s.internal(w, r, err)
		return
	}
	s.Log.Info("ai key changed", "by", a.Username, "set", b.Key != "")
	writeJSON(w, http.StatusOK, aiView{HasKey: b.Key != "", Model: ai.Model})
}

type suggestion struct {
	Doc     map[string]any `json:"doc"`
	Look    ai.Look        `json:"look"`
	Summary string         `json:"summary"`
	// Notes say what the suggestion couldn't do or left out.
	Notes []string `json:"notes"`
}

// suggestLayout asks Claude for a home screen: POST /api/v1/profiles/{id}/suggest with the
// request and the document being edited. Nothing is saved; the web UI shows the result and
// saves it with a normal PUT.
func (s *server) suggestLayout(w http.ResponseWriter, r *http.Request, a store.Admin) {
	var b struct {
		Prompt string          `json:"prompt"`
		Doc    json.RawMessage `json:"doc"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	b.Prompt = strings.TrimSpace(b.Prompt)
	if n := utf8.RuneCountInString(b.Prompt); n == 0 || n > maxAIPrompt {
		writeError(w, http.StatusBadRequest, "describe the home screen in up to 2000 characters")
		return
	}
	saved, err := s.Store.GetLayout(r.Context(), r.PathValue("id"))
	if s.layoutError(w, r, err) {
		return
	}
	if len(b.Doc) == 0 {
		b.Doc = saved.Doc
	}
	if err := schema.ValidateLayout(b.Doc); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	var doc map[string]any
	if err := json.Unmarshal(b.Doc, &doc); err != nil {
		s.internal(w, r, err)
		return
	}
	if doc["profileId"] != saved.ProfileID {
		writeError(w, http.StatusBadRequest, "the document is for another profile")
		return
	}
	key, err := s.Store.Setting(r.Context(), aiKeySetting)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	if key == "" {
		writeError(w, http.StatusConflict, "add a Claude API key under Settings first")
		return
	}
	if !s.aiBusy.TryLock() {
		writeError(w, http.StatusTooManyRequests, "another home screen is being designed; try again in a moment")
		return
	}
	defer s.aiBusy.Unlock()

	known, err := s.Store.KnownApps(r.Context())
	if err != nil {
		s.internal(w, r, err)
		return
	}
	_, feeds := s.Widgets.Feeds()
	catalog := ai.CatalogFor(doc, known, feeds)
	p, err := s.AI.Suggest(r.Context(), key, doc, catalog, b.Prompt)
	if s.aiError(w, r, err) {
		return
	}
	out, notes, err := ai.Apply(doc, p, catalog)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	raw, err := json.Marshal(out)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	if err := schema.ValidateLayout(raw); err != nil {
		s.Log.Warn("ai suggestion doesn't fit the schema", "err", err)
		writeError(w, http.StatusBadGateway, "Claude's answer couldn't be used. Try again.")
		return
	}
	s.Log.Info("ai home screen suggested", "by", a.Username, "profile", saved.ProfileID)
	writeJSON(w, http.StatusOK, suggestion{
		Doc: out, Look: ai.LookOf(out), Summary: p.Summary, Notes: append(append([]string{}, p.CannotDo...), notes...),
	})
}

func (s *server) aiError(w http.ResponseWriter, r *http.Request, err error) bool {
	var ue *ai.UserError
	switch {
	case err == nil:
		return false
	case errors.As(err, &ue):
		writeError(w, http.StatusBadGateway, ue.Msg)
	default:
		s.internal(w, r, err)
	}
	return true
}
