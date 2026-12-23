package ai

import (
	"slices"

	"github.com/spacegoose02/banditbox/server/internal/store"
	"github.com/spacegoose02/banditbox/server/internal/widgets"
)

// CatalogFor lists the apps and feeds doc's profile can show. A kids profile gets its
// approved apps and kids-safe feeds only.
func CatalogFor(doc map[string]any, apps []store.KnownApp, feeds []widgets.Feed) Catalog {
	c := Catalog{Apps: []App{}, Feeds: []Feed{}}
	var approved []string
	kids := isKids(doc)
	if kids {
		rules, _ := doc["profile"].(map[string]any)["kids"].(map[string]any)
		approved = texts(rules["approvedApps"])
	}
	for _, a := range apps {
		if !kids || slices.Contains(approved, a.PackageName) {
			c.Apps = append(c.Apps, App{Package: a.PackageName, Label: a.Label})
		}
	}
	for _, f := range feeds {
		if !kids || f.KidsSafe {
			c.Feeds = append(c.Feeds, Feed{ID: f.ID, Name: f.Name, Template: f.Template})
		}
	}
	return c
}
