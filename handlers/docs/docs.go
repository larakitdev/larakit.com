// Package docs serves the documentation pages, in English at /docs/... and
// in every other locale under its own prefix, such as /tr/docs/....
package docs

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	"go.laravel.com/db"
	"go.laravel.com/head"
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
	return to(r, localeOf(r), Latest, "go", "")
}

// Short handles /docs/go, /docs/rust and /docs/0.2.
func Short(r *web.Request) *web.Response {
	if name := r.PathValue("name"); slices.Contains(docs.Languages, name) {
		return to(r, localeOf(r), Latest, name, "")
	} else {
		return to(r, localeOf(r), name, "go", "")
	}
}

// localeOf reads the locale from the start of the address: /tr/docs/... is in
// Turkish, /docs/... in English.
func localeOf(r *web.Request) string {
	first, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if first != "docs" && docs.IsLocale(first) {
		return first
	}
	return docs.DefaultLocale
}

func to(r *web.Request, locale, edition, lang, page string) *web.Response {
	if edition == Latest {
		e, err := newest(r)
		if err != nil {
			return web.Fail(err)
		}
		edition = e.Name
	}
	return web.Redirect(docs.URL(locale, edition, lang, page))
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
	locale, name, lang, path := localeOf(r), r.PathValue("edition"), r.PathValue("lang"), strings.Trim(r.PathValue("page"), "/")
	if !slices.Contains(docs.Languages, lang) {
		return web.Abort(http.StatusNotFound)
	}
	if name == Latest {
		return to(r, locale, Latest, lang, path)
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

	versions, err := model.Query[models.DocPage]().WhereEq("edition", name).WhereEq("path", path).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	page, translated := pick(versions, locale)
	if page == nil {
		// A page that moved goes to its new address; another page that this edition doesn't have,
		// such as after switching versions, goes to the edition's start.
		if moved, ok := docs.Moved[path]; ok {
			res := web.Redirect(docs.URL(locale, name, lang, moved))
			res.Status = http.StatusMovedPermanently
			return res
		}
		if path != "" {
			return to(r, locale, name, lang, "")
		}
		return web.Abort(http.StatusNotFound)
	}

	file := docs.File(page.Locale, path)
	key := fmt.Sprintf("%d|%d|%s|%s", page.ID, page.UpdatedAt.UnixNano(), locale, lang)
	cached, ok := rendered.Load(key)
	if !ok {
		out, err := docs.Render(page.Body, docs.Location{Edition: name, Ref: edition.Ref, Locale: locale, Lang: lang, File: file})
		if err != nil {
			return web.Fail(err)
		}
		cached, _ = rendered.LoadOrStore(key, out)
	}
	out := cached.(docs.Page)

	nav, err := navOf(r, name, locale, lang)
	if err != nil {
		return web.Fail(err)
	}
	list := make([]editionProp, len(editions))
	for i, e := range editions {
		list[i] = editionProp{Name: e.Name, Ref: e.Ref}
	}
	source := fmt.Sprintf("https://github.com/%s/blob/%s/docs/%s", docs.Repository, edition.Ref, file)
	if edition.Name == docs.Main {
		source = fmt.Sprintf("https://github.com/%s/edit/main/docs/%s", docs.Repository, file)
	}

	language := map[string]string{"go": "Go", "rust": "Rust"}[lang]
	meta := head.Head{
		Title:         fmt.Sprintf("%s · %s · Larakit %s", page.Title, language, name),
		TitleTemplate: "%s",
		Description:   page.Description,
		Links:         alternates(versions, name, lang, path),
	}
	if page.Locale != locale {
		// The English page stands in for a missing translation: search engines should index the English one.
		meta.Canonical = head.CanonicalURL(docs.URL(page.Locale, name, lang, path))
	}
	head.Merge(r, meta)
	inertia.ViewData(r, "lang", locale)

	return inertia.Render("Docs/Show", inertia.Props{
		"editions":    list,
		"edition":     name,
		"locale":      locale,
		"locales":     docs.Locales,
		"translated":  translated,
		"lang":        lang,
		"path":        path,
		"title":       page.Title,
		"description": page.Description,
		"html":        out.HTML,
		"headings":    out.Headings,
		"nav":         nav,
		"source":      source,
		"file":        "docs/" + file,
	})
}

// pick is the version of a page to show in locale: its translation, or else
// the English page. It also lists the locales the page is written in.
func pick(versions []models.DocPage, locale string) (*models.DocPage, []string) {
	var page *models.DocPage
	var translated []string
	for i, v := range versions {
		translated = append(translated, v.Locale)
		if v.Locale == locale || (v.Locale == docs.DefaultLocale && page == nil) {
			page = &versions[i]
		}
	}
	slices.Sort(translated)
	return page, translated
}

// alternates links a page to its versions in the other locales, for search
// engines. English is the default for every other language.
func alternates(versions []models.DocPage, edition, lang, path string) []head.Link {
	var links []head.Link
	for _, v := range versions {
		url := docs.URL(v.Locale, edition, lang, path)
		links = append(links, head.Link{Rel: "alternate", Href: url, Hreflang: v.Locale})
		if v.Locale == docs.DefaultLocale {
			links = append(links, head.Link{Rel: "alternate", Href: url, Hreflang: "x-default"})
		}
	}
	return links
}

func navOf(r *web.Request, edition, locale, lang string) ([]docs.Group, error) {
	text, err := indexed(r, edition, locale, lang, "nav")
	if err != nil || text == "" {
		return nil, err
	}
	var nav []docs.Group
	err = json.Unmarshal([]byte(text), &nav)
	return nav, err
}

// Search sends the search index of an edition in a locale and language. The
// dialog reads it once and searches it in the browser.
func Search(r *web.Request) *web.Response {
	lang := r.PathValue("lang")
	if !slices.Contains(docs.Languages, lang) {
		return web.Abort(http.StatusNotFound)
	}
	text, err := indexed(r, r.PathValue("edition"), localeOf(r), lang, "search")
	if err != nil {
		return web.Fail(err)
	}
	if text == "" {
		return web.Abort(http.StatusNotFound)
	}
	res := web.JSON(json.RawMessage(text)).WithHeader("Cache-Control", "public, max-age=300").WithHeader("Vary", "Accept-Encoding")
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		// The index is the one large response of the site, and a third of its size gzipped.
		var zipped bytes.Buffer
		w := gzip.NewWriter(&zipped)
		if _, err := w.Write(res.Body); err == nil && w.Close() == nil {
			res.Body = zipped.Bytes()
			res.WithHeader("Content-Encoding", "gzip")
		}
	}
	return res
}

// indexed reads a column of an edition's index in locale and lang. It is ""
// when the edition has no index.
func indexed(r *web.Request, edition, locale, lang, column string) (string, error) {
	text, err := db.Table("doc_indexes").WhereEq("edition", edition).WhereEq("locale", locale).
		WhereEq("lang", lang).Value[string](r, column)
	if db.IsNotFound(err) {
		return "", nil
	}
	return text, err
}
