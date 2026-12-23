package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spacegoose02/banditbox/server/internal/ai"
)

func TestAISuggest(t *testing.T) {
	claude := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case !strings.Contains(r.Header.Get("Authorization")+r.Header.Get("X-Api-Key"), "good-key"):
			w.WriteHeader(401)
			_, _ = io.WriteString(w, `{"type":"error","error":{"type":"authentication_error","message":"no"}}`)
		case r.Method == http.MethodGet:
			_, _ = io.WriteString(w, `{"id":"`+ai.Model+`","type":"model"}`)
		default:
			_, _ = io.WriteString(w, `{"id":"m","type":"message","role":"assistant","stop_reason":"end_turn","content":[{"type":"text","text":`+
				`"{\"summary\":\"One row.\",\"theme\":\"laser\",\"accent\":\"theme\",\"wallpaper\":\"theme\",\"rowAlign\":\"top\",\"hero\":true,\"topBarWeather\":\"keep\",\"rows\":[{\"id\":\"r_1\",\"type\":\"recent\",\"title\":\"Recent\"}]}"}]}`)
		}
	}))
	defer claude.Close()
	e := newEnvWith(t, func(d *Deps) { d.AI = &ai.Builder{BaseURL: claude.URL} })
	const suggest = "/api/v1/profiles/p_default/suggest"
	ask := map[string]any{"prompt": "just recent apps"}

	if c := e.do("POST", suggest, ask, nil); c != 401 {
		t.Fatalf("signed out = %d", c)
	}
	e.signIn()
	if c := e.do("POST", suggest, ask, nil); c != 409 {
		t.Fatalf("no key = %d", c)
	}
	if c := e.do("PUT", "/api/v1/ai", map[string]string{"key": "bad"}, nil); c != 502 {
		t.Fatalf("bad key = %d", c)
	}
	var view map[string]any
	if c := e.do("PUT", "/api/v1/ai", map[string]string{"key": " good-key "}, &view); c != 200 || view["hasKey"] != true {
		t.Fatalf("save key = %d %v", c, view)
	}
	view = nil
	if e.do("GET", "/api/v1/ai", nil, &view); len(view) != 2 || view["hasKey"] != true {
		t.Fatalf("view = %v", view)
	}
	if c := e.do("POST", suggest, map[string]any{"prompt": " "}, nil); c != 400 {
		t.Fatalf("empty prompt = %d", c)
	}
	var s suggestion
	if c := e.do("POST", suggest, ask, &s); c != 200 || s.Summary != "One row." || s.Look.Theme != "Laser" || s.Notes == nil {
		t.Fatalf("suggest = %d %+v", c, s)
	}
	// Nothing was saved; the suggestion saves like any other edit.
	var doc map[string]any
	e.do("GET", "/api/v1/profiles/p_default/layout", nil, &doc)
	if doc["version"] != 0.0 {
		t.Fatalf("version = %v", doc["version"])
	}
	if c := e.do("PUT", "/api/v1/profiles/p_default/layout", s.Doc, &doc); c != 200 || doc["version"] != 1.0 {
		t.Fatalf("save = %d %v", c, doc)
	}
	if e.do("PUT", "/api/v1/ai", map[string]string{"key": ""}, &view); view["hasKey"] != false {
		t.Fatalf("removed key: %v", view)
	}
}
