package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spacegoose02/banditbox/server/internal/store"
)

func jpeg(n int) (body []byte, sha string) {
	body = append([]byte("\xff\xd8\xff\xe0"), fmt.Sprintf("picture %d", n)...)
	sum := sha256.Sum256(body)
	return body, hex.EncodeToString(sum[:])
}

func (e *env) media(method, sha, token string, body []byte) (int, []byte) {
	e.t.Helper()
	req, _ := http.NewRequest(method, e.srv.URL+"/api/v1/media/"+sha, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	return res.StatusCode, out
}

func TestWallpaperUpload(t *testing.T) {
	e := newEnv(t)
	e.signIn()
	token, _ := e.pairTV(nil)
	body, sha := jpeg(1)
	_, other := jpeg(2)

	if c, _ := e.media("HEAD", sha, token, nil); c != 404 {
		t.Fatalf("before upload = %d", c)
	}
	if c, _ := e.media("PUT", sha, "wrong", body); c != 401 {
		t.Fatalf("no token = %d", c)
	}
	if c, _ := e.media("PUT", other, token, body); c != 422 {
		t.Fatalf("wrong address = %d", c)
	}
	html := []byte("<html><script>1</script>")
	sum := sha256.Sum256(html)
	if c, _ := e.media("PUT", hex.EncodeToString(sum[:]), token, html); c != 415 {
		t.Fatalf("not a picture = %d", c)
	}
	if c, _ := e.media("PUT", sha, token, make([]byte, maxWallpaper+1)); c != 413 {
		t.Fatalf("too big = %d", c)
	}
	for range 2 { // sending it twice is fine
		if c, _ := e.media("PUT", sha, token, body); c != 204 {
			t.Fatalf("upload = %d", c)
		}
	}
	if c, got := e.media("GET", sha, token, nil); c != 200 || !bytes.Equal(got, body) {
		t.Fatalf("download = %d %q", c, got)
	}
}

func TestOldUnusedWallpapersMakeRoom(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	s := &server{Deps: Deps{Store: st, WallpaperDir: t.TempDir()}}
	var shas []string
	for i := range maxWallpapers {
		body, sha := jpeg(i)
		p := filepath.Join(s.WallpaperDir, sha)
		if err := os.WriteFile(p, body, 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Unix(int64(1_000_000+i), 0)
		_ = os.Chtimes(p, at, at)
		shas = append(shas, sha)
	}
	// The oldest is in use, so the second oldest goes.
	if _, err := st.PutLayout(ctx, "p_a", -1, raw(`{"schema":1,"profileId":"p_a","version":0,"profile":{"name":"A"},"rows":[],"theme":{"id":"neon","wallpaper":"media:sha256-`+shas[0]+`"}}`)); err != nil {
		t.Fatal(err)
	}
	if room, err := s.makeWallpaperRoom(ctx); err != nil || !room {
		t.Fatalf("room = %v %v", room, err)
	}
	for i, want := range []bool{true, false, true} {
		if _, err := os.Stat(filepath.Join(s.WallpaperDir, shas[i])); (err == nil) != want {
			t.Errorf("picture %d kept = %v, want %v", i, err == nil, want)
		}
	}
}
