package plugins

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Card is what a plugin list shows of a plugin.
type Card struct {
	Slug      string   `json:"slug"`
	Name      string   `json:"name"`
	Summary   string   `json:"summary"`
	Author    string   `json:"author"`
	Brings    string   `json:"brings"`
	Version   string   `json:"version"`
	AIReady   bool     `json:"aiReady"`
	Languages []string `json:"languages"`
}

func CardOf(p *models.Plugin) Card {
	return Card{
		Slug: p.Slug, Name: p.Name, Summary: p.Summary, Author: p.Author, Brings: p.Brings,
		Version: p.Version, AIReady: p.AIReady, Languages: p.Languages(),
	}
}

// Listed returns the plugins that show on the site, newest first.
func Listed(r *web.Request, limit int) ([]Card, error) {
	query := model.Query[models.Plugin]().WhereEq("status", "approved").Latest("created_at")
	if limit > 0 {
		query = query.Limit(limit)
	}
	list, err := query.Get(r)
	if err != nil {
		return nil, err
	}
	cards := make([]Card, 0, len(list))
	for _, p := range list {
		cards = append(cards, CardOf(&p))
	}
	return cards, nil
}

func Index(r *web.Request) *web.Response {
	cards, err := Listed(r, 0)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Plugins/Index", inertia.Props{"plugins": cards})
}

var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM))

func Show(r *web.Request) *web.Response {
	p, err := model.Query[models.Plugin]().
		WhereEq("status", "approved").
		WhereEq("slug", r.PathValue("plugin")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}
	// Raw HTML in a README is left out: goldmark escapes it unless told otherwise.
	var readme bytes.Buffer
	if err := markdown.Convert([]byte(p.Description), &readme); err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Plugins/Show", inertia.Props{
		"plugin":     CardOf(&p),
		"repository": p.Repository,
		"goModule":   p.GoModule,
		"rustCrate":  p.RustCrate,
		"readme":     readme.String(),
	})
}
