package ai

import (
	"encoding/json"
	"sync"

	"github.com/spacegoose02/banditbox/server/internal/schema"
)

// Preset is a theme from themes.json.
type Preset struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Colors   struct {
		Background string `json:"background"`
		Surface    string `json:"surface"`
		Text       string `json:"text"`
	} `json:"colors"`
	Accent    string `json:"accent"`
	Wallpaper string `json:"wallpaper"`
}

type wallpaper struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Palette []string `json:"palette"`
}

type catalog struct {
	DefaultTheme   string   `json:"defaultTheme"`
	Presets        []Preset `json:"presets"`
	WallpaperPacks []struct {
		ID         string      `json:"id"`
		Wallpapers []wallpaper `json:"wallpapers"`
	} `json:"wallpaperPacks"`
}

var themes = sync.OnceValue(func() catalog {
	var c catalog
	if err := json.Unmarshal(schema.Themes, &c); err != nil {
		panic("embedded themes.json: " + err.Error())
	}
	return c
})

const kidsCategory = "kids-dark"

// presets lists the themes a profile can use: a kids profile only draws the kids ones.
func presets(kids bool) []Preset {
	var out []Preset
	for _, p := range themes().Presets {
		if !kids || p.Category == kidsCategory {
			out = append(out, p)
		}
	}
	return out
}

func preset(id string) (Preset, bool) {
	for _, p := range themes().Presets {
		if p.ID == id {
			return p, true
		}
	}
	return Preset{}, false
}

// wallpaperRefs maps each pack wallpaper's address, pack:<pack>/<wallpaper>, to it.
func wallpaperRefs() map[string]wallpaper {
	out := map[string]wallpaper{}
	for _, p := range themes().WallpaperPacks {
		for _, w := range p.Wallpapers {
			out["pack:"+p.ID+"/"+w.ID] = w
		}
	}
	return out
}

// Look is what the web UI needs to draw a preview of a layout's theme.
type Look struct {
	Theme      string `json:"theme"`
	Background string `json:"background"`
	Surface    string `json:"surface"`
	Text       string `json:"text"`
	Accent     string `json:"accent"`
	// Wallpaper is the wallpaper's name, "" for none.
	Wallpaper string `json:"wallpaper"`
	// Palette is the pack wallpaper's colors; empty for the user's own picture.
	Palette []string `json:"palette,omitempty"`
}

// LookOf works out the colors a layout document is drawn with.
func LookOf(doc map[string]any) Look {
	theme, _ := doc["theme"].(map[string]any)
	str := func(m map[string]any, key, fallback string) string {
		if s, _ := m[key].(string); s != "" {
			return s
		}
		return fallback
	}
	id := str(theme, "id", themes().DefaultTheme)
	p, ok := preset(id)
	if isKids(doc) && p.Category != kidsCategory {
		p, _ = preset(kidsCategory)
	} else if !ok {
		p, _ = preset(themes().DefaultTheme)
	}
	colors, _ := theme["colors"].(map[string]any)
	l := Look{
		Theme:      p.Name,
		Background: str(colors, "background", p.Colors.Background),
		Surface:    str(colors, "surface", p.Colors.Surface),
		Text:       str(colors, "text", p.Colors.Text),
		Accent:     str(theme, "accent", p.Accent),
	}
	ref := str(theme, "wallpaper", p.Wallpaper)
	if w, ok := wallpaperRefs()[ref]; ok {
		l.Wallpaper, l.Palette = w.Name, w.Palette
	} else if ref != "none" {
		l.Wallpaper = "Your picture"
	}
	return l
}

func isKids(doc map[string]any) bool {
	profile, _ := doc["profile"].(map[string]any)
	return profile["kids"] != nil
}
