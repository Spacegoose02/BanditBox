package ai

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const folderPrefix = "folder:"

var (
	idRE    = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	colorRE = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)
	feedRE  = regexp.MustCompile(`^[a-z0-9_-]+(\.[a-z0-9_-]+)+$`)
)

// Apply puts a proposal into a copy of doc and returns it with notes on what was left
// out. Only rows, folders, hidden apps, the theme, the row position, the banner and the
// top bar's weather change; every other field stays as it was. Apps and feeds that are
// neither in the catalog nor already on this home screen are dropped.
func Apply(doc map[string]any, p Proposal, c Catalog) (map[string]any, []string, error) {
	out, err := clone(doc)
	if err != nil {
		return nil, nil, err
	}
	a := applier{doc: out, catalog: c, apps: map[string]bool{}, feeds: map[string]bool{}}
	a.collect()
	a.folders(p.Folders)
	a.rows(p.Rows)
	hidden := []any{}
	for _, pkg := range a.packages(p.HiddenApps) {
		hidden = append(hidden, pkg)
	}
	setList(out, "hiddenApps", hidden)
	home := child(out, "home")
	home["rowAlign"], home["hero"] = p.RowAlign, p.Hero
	a.theme(p)
	a.weather(p.TopBarWeather)
	return out, a.notes, nil
}

type applier struct {
	doc     map[string]any
	catalog Catalog
	apps    map[string]bool
	feeds   map[string]bool
	// folderIDs maps the proposal's folder ids to the ones used.
	folderIDs map[string]string
	notes     []string
}

func (a *applier) note(format string, args ...any) {
	if n := fmt.Sprintf(format, args...); !slices.Contains(a.notes, n) {
		a.notes = append(a.notes, n)
	}
}

// collect lists what may be used: the catalog, and what this home screen shows already
// (an app may be installed on a TV that hasn't reported it yet).
func (a *applier) collect() {
	for _, app := range a.catalog.Apps {
		a.apps[app.Package] = true
	}
	for _, f := range a.catalog.Feeds {
		a.feeds[f.ID] = true
	}
	for _, key := range []string{"rows", "folders"} {
		for _, r := range objects(a.doc[key]) {
			for _, it := range texts(r["items"]) {
				a.apps[it] = true
			}
			if f, _ := r["feed"].(string); f != "" {
				a.feeds[f] = true
			}
		}
	}
	for _, pkg := range texts(a.doc["hiddenApps"]) {
		a.apps[pkg] = true
	}
}

// packages keeps the known apps of items, each once.
func (a *applier) packages(items []string) []string {
	out := []string{}
	for _, it := range items {
		switch {
		case strings.HasPrefix(it, folderPrefix) || slices.Contains(out, it):
		case !a.apps[it]:
			a.note("Left out %s: it isn't available to this profile.", it)
		default:
			out = append(out, it)
		}
	}
	return out
}

func (a *applier) folders(folders []Folder) {
	a.folderIDs = map[string]string{}
	old := byID(a.doc["folders"])
	used := map[string]bool{}
	list := []any{}
	for _, f := range folders {
		if _, dup := a.folderIDs[f.ID]; dup {
			continue
		}
		id := freeID(f.ID, "f", used)
		a.folderIDs[f.ID] = id
		m := old[id]
		if m == nil {
			m = map[string]any{}
		}
		m["id"], m["name"] = id, clip(f.Name, 40, "Folder")
		m["items"] = anys(a.packages(f.Items))
		list = append(list, m)
	}
	setList(a.doc, "folders", list)
}

func (a *applier) rows(rows []Row) {
	old := byID(a.doc["rows"])
	used := map[string]bool{}
	list := []any{}
	for _, r := range rows {
		prev := old[r.ID]
		same := prev != nil && prev["type"] == r.Type && !used[r.ID]
		if r.Type == "channel" && !same {
			a.note("App channel rows can only be added on the TV.")
			continue
		}
		if r.Type == "widget" && !a.feeds[r.Feed] {
			a.note("Left out a widget row: there is no feed %q for this profile.", r.Feed)
			continue
		}
		m := map[string]any{}
		if same {
			m = prev // keeps what the proposal doesn't cover, such as a channel's app
		}
		id := freeID(r.ID, "r", used)
		m["id"], m["type"] = id, r.Type
		if t := clip(r.Title, 60, ""); t != "" {
			m["title"] = t
		} else {
			delete(m, "title")
		}
		switch r.Type {
		case "apps":
			m["items"] = anys(a.rowItems(r.Items))
			setTile(m, r)
		case "recent":
			setTile(m, r)
			setLimit(m, r.Limit, 20)
		case "widget":
			m["feed"] = r.Feed
		case "watchnext", "channel":
			setDefault(m, "size", r.Size, "medium")
			setLimit(m, r.Limit, 50)
		}
		list = append(list, m)
	}
	a.doc["rows"] = list
}

func (a *applier) rowItems(items []string) []string {
	out := []string{}
	for _, it := range items {
		if ref, ok := strings.CutPrefix(it, folderPrefix); ok {
			if id, ok := a.folderIDs[ref]; ok && !slices.Contains(out, folderPrefix+id) {
				out = append(out, folderPrefix+id)
			}
			continue
		}
		for _, pkg := range a.packages([]string{it}) {
			if !slices.Contains(out, pkg) {
				out = append(out, pkg)
			}
		}
	}
	return out
}

func (a *applier) theme(p Proposal) {
	theme := child(a.doc, "theme")
	if p.Theme != "keep" && p.Theme != theme["id"] {
		if _, ok := preset(p.Theme); ok {
			theme["id"] = p.Theme
			// The old theme's own overrides would hide the new one.
			delete(theme, "colors")
			delete(theme, "accent")
			delete(theme, "adaptiveAccent")
		}
	}
	switch {
	case p.Accent == "theme":
		delete(theme, "accent")
		delete(theme, "adaptiveAccent")
	case colorRE.MatchString(p.Accent):
		theme["accent"] = strings.ToUpper(p.Accent)
		delete(theme, "adaptiveAccent")
	}
	_, known := wallpaperRefs()[p.Wallpaper]
	switch {
	case p.Wallpaper == "theme":
		delete(theme, "wallpaper")
		delete(theme, "wallpaperDim")
	case p.Wallpaper == "none", known:
		if theme["wallpaper"] != p.Wallpaper {
			theme["wallpaper"] = p.Wallpaper
			delete(theme, "wallpaperDim")
		}
	}
	if len(theme) == 0 {
		delete(a.doc, "theme")
	}
}

// weather sets the weather feed in the top bar, after the clock.
func (a *applier) weather(feed string) {
	if feed == "keep" {
		return
	}
	isWeather := map[string]bool{}
	for _, f := range a.catalog.Feeds {
		isWeather[f.ID] = f.Template == "weather"
	}
	if feed != "" && !isWeather[feed] {
		a.note("Left the top bar as it was: there is no weather feed %q.", feed)
		return
	}
	bar := []string{}
	for _, it := range texts(a.doc["topBar"]) {
		if w, known := isWeather[it]; !feedRE.MatchString(it) || (known && !w) {
			bar = append(bar, it)
		}
	}
	if feed != "" {
		bar = slices.Insert(bar, slices.Index(bar, "clock")+1, feed)
	}
	setList(a.doc, "topBar", anys(bar))
}

func setTile(m map[string]any, r Row) {
	tile := child(m, "tile")
	setDefault(tile, "size", r.Size, "medium")
	setDefault(tile, "style", r.Style, "banner")
	setDefault(tile, "shape", r.Shape, "rounded")
	if len(tile) == 0 {
		delete(m, "tile")
	}
}

// setDefault stores v, or removes the field when v is the default.
func setDefault(m map[string]any, key, v, def string) {
	if v == def || v == "" {
		delete(m, key)
	} else {
		m[key] = v
	}
}

func setLimit(m map[string]any, n, most int) {
	if n <= 0 {
		delete(m, "limit")
	} else {
		m["limit"] = min(n, most)
	}
}

// setList stores list, without adding an empty one to a document that had none.
func setList(m map[string]any, key string, list []any) {
	if _, had := m[key]; had || len(list) > 0 {
		m[key] = list
	}
}

// freeID returns id if it is valid and unused, or a new one, and marks it used.
func freeID(id, prefix string, used map[string]bool) string {
	if !idRE.MatchString(id) || used[id] {
		for n := 1; ; n++ {
			id = fmt.Sprintf("%s_new%d", prefix, n)
			if !used[id] {
				break
			}
		}
	}
	used[id] = true
	return id
}

func clip(s string, most int, fallback string) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > most {
		s = strings.TrimSpace(string(r[:most]))
	}
	if s == "" {
		return fallback
	}
	return s
}

func clone(doc map[string]any) (map[string]any, error) {
	b, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = json.Unmarshal(b, &out)
	return out, err
}

// child returns the object at key, adding an empty one if it is missing.
func child(m map[string]any, key string) map[string]any {
	c, _ := m[key].(map[string]any)
	if c == nil {
		c = map[string]any{}
		m[key] = c
	}
	return c
}

func objects(v any) []map[string]any {
	list, _ := v.([]any)
	var out []map[string]any
	for _, x := range list {
		if m, ok := x.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func byID(v any) map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, m := range objects(v) {
		if id, _ := m["id"].(string); id != "" {
			out[id] = m
		}
	}
	return out
}

func texts(v any) []string {
	list, _ := v.([]any)
	var out []string
	for _, x := range list {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func anys(list []string) []any {
	out := make([]any, len(list))
	for i, s := range list {
		out[i] = s
	}
	return out
}
