package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/spacegoose02/banditbox/server/internal/schema"
	"github.com/spacegoose02/banditbox/server/internal/store"
	"github.com/spacegoose02/banditbox/server/internal/widgets"
)

const layout = `{
  "schema": 1, "profileId": "p_a", "version": 3,
  "profile": {"name": "Secret name", "pin": "secret-hash", "autoLogin": true},
  "theme": {"id": "neon", "accent": "#112233", "iconPack": "banditbox-mono", "screensaver": {"type": "oled-drift"}},
  "rows": [
    {"id": "r_fav", "type": "apps", "title": "Favorites", "items": ["com.plex.tv", "folder:f_games", "com.gone.app"]},
    {"id": "r_yt", "type": "channel", "title": "YouTube", "package": "com.youtube.tv", "channel": "Subscriptions"}
  ],
  "folders": [{"id": "f_games", "name": "Games", "items": ["com.steam.link"]}],
  "topBar": ["clock", "weather.now", "settings"],
  "remap": [{"key": "PROG_RED", "press": "short", "action": {"type": "home"}}]
}`

var catalogue = Catalog{
	Apps:  []App{{"com.plex.tv", "Plex"}, {"com.youtube.tv", "YouTube"}, {"com.steam.link", "Steam Link"}},
	Feeds: []Feed{{"weather.now", "Weather", "weather"}, {"stats.nfl", "NFL", "scoreboard"}},
}

func parse(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func valid(t *testing.T, doc map[string]any) {
	t.Helper()
	b, _ := json.Marshal(doc)
	if err := schema.ValidateLayout(b); err != nil {
		t.Fatalf("invalid layout: %v\n%s", err, b)
	}
}

func proposal() Proposal {
	return Proposal{
		Theme: "cinematic", Accent: "keep", Wallpaper: "pack:space/nebula", RowAlign: "bottom", TopBarWeather: "keep",
		Rows: []Row{
			{ID: "r_yt", Type: "channel", Title: "From YouTube", Size: "large", Limit: 99},
			{ID: "r_nfl", Type: "widget", Title: "Scores", Feed: "stats.nfl"},
			{ID: "r_bad", Type: "widget", Title: "Nope", Feed: "stats.curling"},
			{ID: "r_ch", Type: "channel", Title: "New channel"},
			{ID: "bad id!", Type: "apps", Title: strings.Repeat("x", 80), Items: []string{"com.plex.tv", "com.plex.tv", "com.evil.app", "folder:g 2", "folder:none"}, Style: "icon", Size: "medium", Shape: "rounded"},
		},
		Folders: []Folder{{ID: "g 2", Name: "", Items: []string{"com.steam.link", "folder:x"}}},
	}
}

func TestApplyKeepsWhatItMayNotChange(t *testing.T) {
	doc := parse(t, layout)
	before := parse(t, layout)
	out, notes, err := Apply(doc, proposal(), catalogue)
	if err != nil {
		t.Fatal(err)
	}
	valid(t, out)
	if !reflect.DeepEqual(doc, before) {
		t.Error("the original document changed")
	}
	for _, k := range []string{"schema", "profileId", "version", "profile", "remap", "topBar"} {
		if !reflect.DeepEqual(out[k], before[k]) {
			t.Errorf("%s changed to %v", k, out[k])
		}
	}
	wantTheme := parse(t, `{"id":"cinematic","wallpaper":"pack:space/nebula","iconPack":"banditbox-mono","screensaver":{"type":"oled-drift"}}`)
	if !reflect.DeepEqual(out["theme"], any(wantTheme)) {
		t.Errorf("theme = %v", out["theme"])
	}
	rows := objects(out["rows"])
	if len(rows) != 3 {
		t.Fatalf("rows = %v", rows)
	}
	if rows[0]["channel"] != "Subscriptions" || rows[0]["package"] != "com.youtube.tv" || rows[0]["limit"] != 50 {
		t.Errorf("channel row = %v", rows[0])
	}
	if got := texts(rows[2]["items"]); !reflect.DeepEqual(got, []string{"com.plex.tv", "folder:f_new1"}) {
		t.Errorf("items = %v", got)
	}
	if len(notes) != 3 {
		t.Errorf("notes = %q", notes)
	}
}

func TestApplyKeepsAppsAlreadyOnTheHomeScreen(t *testing.T) {
	p := Proposal{Theme: "keep", Accent: "#abcdef", Wallpaper: "keep", RowAlign: "top", Hero: true, Rows: []Row{
		{ID: "r_fav", Type: "apps", Items: []string{"com.gone.app"}},
	}}
	out, notes, err := Apply(parse(t, layout), p, catalogue)
	if err != nil {
		t.Fatal(err)
	}
	valid(t, out)
	if len(notes) != 0 || !reflect.DeepEqual(texts(objects(out["rows"])[0]["items"]), []string{"com.gone.app"}) {
		t.Errorf("rows = %v, notes = %v", out["rows"], notes)
	}
	if theme := out["theme"].(map[string]any); theme["id"] != "neon" || theme["accent"] != "#ABCDEF" {
		t.Errorf("theme = %v", theme)
	}
	// topBarWeather "" removes the weather.
	if got := texts(out["topBar"]); !reflect.DeepEqual(got, []string{"clock", "settings"}) {
		t.Errorf("topBar = %v", got)
	}
}

func TestKidsGetOnlyWhatIsApproved(t *testing.T) {
	doc := parse(t, `{"schema":1,"profileId":"p_k","version":0,"rows":[],"theme":{"id":"neon"},
		"profile":{"name":"Kid","kids":{"parentPin":"parent-hash","approvedApps":["com.pbs.kids"]}}}`)
	c := CatalogFor(doc,
		[]store.KnownApp{{App: store.App{PackageName: "com.pbs.kids", Label: "PBS"}}, {App: store.App{PackageName: "com.netflix", Label: "Netflix"}}},
		[]widgets.Feed{{ID: "a.safe", KidsSafe: true}, {ID: "a.other"}})
	if len(c.Apps) != 1 || len(c.Feeds) != 1 {
		t.Fatalf("catalog = %+v", c)
	}
	out, notes, err := Apply(doc, Proposal{Theme: "keep", Wallpaper: "keep", RowAlign: "top", TopBarWeather: "keep", Rows: []Row{
		{ID: "r_1", Type: "apps", Items: []string{"com.pbs.kids", "com.netflix"}},
		{ID: "r_2", Type: "widget", Feed: "a.other"},
	}}, c)
	if err != nil {
		t.Fatal(err)
	}
	valid(t, out)
	if rows := objects(out["rows"]); len(rows) != 1 || len(texts(rows[0]["items"])) != 1 || len(notes) != 2 {
		t.Errorf("rows = %v, notes = %v", rows, notes)
	}
	if l := LookOf(out); l.Theme != "Night light" {
		t.Errorf("a kids profile is drawn with %q", l.Theme)
	}
}

// fakeClaude answers Messages requests with the given replies, one after another.
func fakeClaude(t *testing.T, status int, replies ...string) (*Builder, *[]string) {
	t.Helper()
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, string(b))
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("x-should-retry", "false")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, replies[min(len(got), len(replies))-1])
	}))
	t.Cleanup(srv.Close)
	return &Builder{BaseURL: srv.URL}, &got
}

func reply(stop, text string) string {
	b, _ := json.Marshal(map[string]any{
		"id": "msg_1", "type": "message", "role": "assistant", "model": Model, "stop_reason": stop,
		"content": []any{map[string]any{"type": "text", "text": text}},
		"usage":   map[string]any{"input_tokens": 1, "output_tokens": 1},
	})
	return string(b)
}

func TestSuggest(t *testing.T) {
	b, got := fakeClaude(t, 200, reply("schema_enforcement_failed", "{"), reply("end_turn", `{"summary":"Done.","theme":"dark"}`))
	p, err := b.Suggest(context.Background(), "key", parse(t, layout), catalogue, "make it dark")
	if err != nil || p.Summary != "Done." || p.Theme != "dark" {
		t.Fatalf("suggest = %+v %v", p, err)
	}
	if len(*got) != 2 {
		t.Fatalf("%d requests, want a second try", len(*got))
	}
	for _, private := range []string{"secret-hash", "Secret name", "PROG_RED"} {
		if strings.Contains((*got)[0], private) {
			t.Errorf("%q was sent to the API", private)
		}
	}
	for _, want := range []string{`"fallbacks":"default"`, `"json_schema"`, "make it dark", "com.steam.link"} {
		if !strings.Contains((*got)[0], want) {
			t.Errorf("request lacks %s", want)
		}
	}
}

func TestSuggestFailuresAreExplained(t *testing.T) {
	apiErr := `{"type":"error","error":{"type":"x","message":"no"}}`
	for name, tc := range map[string]struct {
		status int
		body   string
		want   string
	}{
		"refusal":   {200, reply("refusal", ""), "declined"},
		"cut short": {200, reply("max_tokens", "{"), "cut short"},
		"bad key":   {401, apiErr, "didn't accept the key"},
		"no access": {404, apiErr, "can't use"},
		"limit":     {429, apiErr, "limit was reached"},
		"down":      {529, apiErr, "having trouble"},
	} {
		b, _ := fakeClaude(t, tc.status, tc.body)
		_, err := b.Suggest(context.Background(), "key", parse(t, layout), catalogue, "x")
		var ue *UserError
		if !errors.As(err, &ue) || !strings.Contains(ue.Msg, tc.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
