// Package docs serves the documentation pages.
package docs

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/docs"
	"app/models"
)

// Latest stands for the newest released edition in an address, such as
// /docs/latest/go/resources/tables.
const Latest = "latest"

// Index sends /docs to the newest edition's first page, in Go.
func Index(r *web.Request) *web.Response {
	return to(r, Latest, "go", "")
}

// Short handles /docs/go, /docs/rust and /docs/0.2.
func Short(r *web.Request) *web.Response {
	if name := r.PathValue("name"); slices.Contains(docs.Languages, name) {
		return to(r, Latest, name, "")
	} else {
		return to(r, name, "go", "")
	}
}

func to(r *web.Request, edition, lang, page string) *web.Response {
	if edition == Latest {
		e, err := newest(r)
		if err != nil {
			return web.Fail(err)
		}
		edition = e.Name
	}
	url := fmt.Sprintf("/docs/%s/%s", edition, lang)
	if page != "" {
		url += "/" + page
	}
	return web.Redirect(url)
}

// newest is the newest released edition, or main when there is none yet.
func newest(r *web.Request) (models.DocEdition, error) {
	return model.Query[models.DocEdition]().OrderBy("position").First(r)
}

type editionProp struct {
	Name string `json:"name"`
	Ref  string `json:"ref"`
}

var rendered sync.Map

func Show(r *web.Request) *web.Response {
	name, lang, path := r.PathValue("edition"), r.PathValue("lang"), strings.Trim(r.PathValue("page"), "/")
	if !slices.Contains(docs.Languages, lang) {
		return web.Abort(http.StatusNotFound)
	}
	if name == Latest {
		return to(r, Latest, lang, path)
	}
	editions, err := model.Query[models.DocEdition]().OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	i := slices.IndexFunc(editions, func(e models.DocEdition) bool { return e.Name == name })
	if i < 0 {
		return web.Abort(http.StatusNotFound)
	}
	edition := editions[i]

	page, err := model.Query[models.DocPage]().WhereEq("edition", name).WhereEq("path", path).First(r)
	if err != nil {
		// A page that this edition doesn't have, such as after switching versions: go to its start.
		if path != "" {
			return to(r, name, lang, "")
		}
		return web.Fail(err)
	}

	key := fmt.Sprintf("%d|%d|%s", page.ID, page.UpdatedAt.UnixNano(), lang)
	cached, ok := rendered.Load(key)
	if !ok {
		out, err := docs.Render(page.Body, name, edition.Ref, lang, path)
		if err != nil {
			return web.Fail(err)
		}
		cached, _ = rendered.LoadOrStore(key, out)
	}
	out := cached.(docs.Page)

	var nav []docs.Group
	_ = json.Unmarshal([]byte(edition.Nav), &nav)
	list := make([]editionProp, len(editions))
	for i, e := range editions {
		list[i] = editionProp{Name: e.Name, Ref: e.Ref}
	}
	file := "docs/" + cmp(path, "README") + ".md"
	source := fmt.Sprintf("https://github.com/%s/blob/%s/%s", docs.Repository, edition.Ref, file)
	if edition.Name == docs.Main {
		source = fmt.Sprintf("https://github.com/%s/edit/main/%s", docs.Repository, file)
	}

	return inertia.Render("Docs/Show", inertia.Props{
		"editions":    list,
		"edition":     name,
		"lang":        lang,
		"path":        path,
		"title":       page.Title,
		"description": page.Description,
		"html":        out.HTML,
		"headings":    out.Headings,
		"nav":         nav,
		"source":      source,
		"file":        file,
	})
}

func cmp(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
