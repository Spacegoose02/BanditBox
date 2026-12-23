package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"

	"github.com/spacegoose02/banditbox/server/internal/store"
)

const (
	// maxWallpaper caps one picture. TVs shrink them to 1080p first, so most are under 1 MB.
	maxWallpaper = 8 << 20
	// maxWallpapers is how many pictures are kept before unused ones are cleared out.
	maxWallpapers = 200
)

var shaHex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// deviceMedia serves a picture stored on the server: GET /api/v1/media/{sha256}. It is
// either one a connector copied or a wallpaper a TV uploaded.
func (s *server) deviceMedia(w http.ResponseWriter, r *http.Request, _ store.Device) {
	sha := r.PathValue("sha")
	if !shaHex.MatchString(sha) {
		writeError(w, http.StatusNotFound, "no such picture")
		return
	}
	for _, dir := range []string{s.MediaDir, s.WallpaperDir} {
		if dir == "" {
			continue
		}
		f, err := os.Open(filepath.Join(dir, sha))
		if err != nil {
			continue
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			s.internal(w, r, err)
			return
		}
		// Named by its content, so it never changes.
		w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		http.ServeContent(w, r, "", info.ModTime(), f)
		return
	}
	writeError(w, http.StatusNotFound, "no such picture")
}

// uploadMedia stores a wallpaper picture added on a TV, so the other TVs that use the
// profile can fetch it: PUT /api/v1/media/{sha256} with the picture as the body.
func (s *server) uploadMedia(w http.ResponseWriter, r *http.Request, d store.Device) {
	sha := r.PathValue("sha")
	if !shaHex.MatchString(sha) || s.WallpaperDir == "" {
		writeError(w, http.StatusNotFound, "not a picture address")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWallpaper))
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		writeError(w, http.StatusRequestEntityTooLarge, "the picture is larger than 8 MB")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "upload interrupted")
		return
	}
	switch http.DetectContentType(body) {
	case "image/jpeg", "image/png", "image/webp":
	default:
		writeError(w, http.StatusUnsupportedMediaType, "send a JPEG, PNG or WebP picture")
		return
	}
	if sum := sha256.Sum256(body); hex.EncodeToString(sum[:]) != sha {
		writeError(w, http.StatusUnprocessableEntity, "the picture doesn't match its address")
		return
	}
	if err := os.MkdirAll(s.WallpaperDir, 0o750); err != nil {
		s.internal(w, r, err)
		return
	}
	target := filepath.Join(s.WallpaperDir, sha)
	if _, err := os.Stat(target); err == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	room, err := s.makeWallpaperRoom(r.Context())
	if err != nil {
		s.internal(w, r, err)
		return
	}
	if !room {
		writeError(w, http.StatusInsufficientStorage, "too many wallpapers are in use")
		return
	}
	if err := writeFile(target, body); err != nil {
		s.internal(w, r, err)
		return
	}
	s.Log.Info("wallpaper stored", "device", d.ID, "sha256", sha, "size", len(body))
	w.WriteHeader(http.StatusNoContent)
}

// writeFile writes body to target through a temporary file, so a reader never sees half of it.
func writeFile(target string, body []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(target), ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op once renamed
	_, err = tmp.Write(body)
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}

// makeWallpaperRoom deletes the oldest pictures no layout (or kept earlier version) uses
// once there are maxWallpapers, and reports whether another one fits.
func (s *server) makeWallpaperRoom(ctx context.Context) (bool, error) {
	entries, err := os.ReadDir(s.WallpaperDir)
	if err != nil {
		return false, err
	}
	var files []os.FileInfo
	for _, e := range entries {
		if info, err := e.Info(); err == nil && shaHex.MatchString(e.Name()) {
			files = append(files, info)
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].ModTime().Before(files[j].ModTime()) })
	left := len(files)
	for _, f := range files {
		if left < maxWallpapers {
			break
		}
		used, err := s.Store.UsesMedia(ctx, f.Name())
		if err != nil {
			return false, err
		}
		if !used && os.Remove(filepath.Join(s.WallpaperDir, f.Name())) == nil {
			left--
		}
	}
	return left < maxWallpapers, nil
}
