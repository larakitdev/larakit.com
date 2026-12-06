package docs

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Sync reads every edition from source and replaces the stored docs with it.
// Editions that no longer exist are removed. It reports what it read.
func Sync(ctx context.Context, source Source) ([]string, error) {
	tags, err := source.Tags(ctx)
	if err != nil {
		return nil, err
	}
	editions := Editions(tags)
	// A tag never changes, so an edition already read from the same tag is
	// kept; only its place in the list moves. main is read every time.
	known := map[string]string{}
	stored, err := model.Query[models.DocEdition]().Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, e := range stored {
		known[e.Name] = e.Ref
	}
	var done []string
	for position, edition := range editions {
		if edition.Ref != Main && known[edition.Name] == edition.Ref {
			if _, err := db.Table("doc_editions").WhereEq("name", edition.Name).Update(ctx, db.Values{"position": position}); err != nil {
				return done, err
			}
			continue
		}
		files, err := source.Files(ctx, edition.Ref)
		if err != nil {
			return done, fmt.Errorf("docs: edition %s (%s): %w", edition.Name, edition.Ref, err)
		}
		pages := Pages(files)
		if err := store(ctx, edition, position, pages); err != nil {
			return done, err
		}
		done = append(done, fmt.Sprintf("%s (%s): %d pages", edition.Name, edition.Ref, len(pages)))
	}
	names := make([]string, len(editions))
	for i, e := range editions {
		names[i] = e.Name
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, table := range []string{"doc_pages", "doc_indexes"} {
			if _, err := db.Table(table).WhereNotIn("edition", names).Delete(ctx); err != nil {
				return err
			}
		}
		_, err := db.Table("doc_editions").WhereNotIn("name", names).Delete(ctx)
		return err
	})
	return done, err
}

func store(ctx context.Context, edition Edition, position int, pages []SourcePage) error {
	now := time.Now()
	rows := make([]db.Values, 0, len(pages))
	for _, p := range pages {
		rows = append(rows, db.Values{
			"edition": edition.Name, "locale": p.Locale, "path": p.Path, "title": p.Title,
			"description": p.Description, "body": p.Body, "created_at": now, "updated_at": now,
		})
	}
	var indexes []db.Values
	for _, locale := range Locales {
		for _, lang := range Languages {
			nav, search, err := Index(pages, edition, locale, lang)
			if err != nil {
				return err
			}
			indexes = append(indexes, db.Values{
				"edition": edition.Name, "locale": locale, "lang": lang, "nav": string(nav), "search": string(search),
				"created_at": now, "updated_at": now,
			})
		}
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		for _, table := range []string{"doc_pages", "doc_indexes"} {
			if _, err := db.Table(table).WhereEq("edition", edition.Name).Delete(ctx); err != nil {
				return err
			}
		}
		if len(rows) > 0 {
			if err := db.Table("doc_pages").Insert(ctx, rows...); err != nil {
				return err
			}
		}
		if err := db.Table("doc_indexes").Insert(ctx, indexes...); err != nil {
			return err
		}
		_, err := db.Table("doc_editions").Upsert(ctx,
			[]db.Values{{"name": edition.Name, "ref": edition.Ref, "position": position, "created_at": now, "updated_at": now}},
			[]string{"name"},
			[]string{"ref", "position", "updated_at"},
		)
		return err
	})
}

// A SourcePage is one Markdown file of the docs, in a locale.
type SourcePage struct {
	Locale, Path, File, Title, Description, Body string
}

// Pages reads the pages out of the files of docs/. The README translations in
// docs/readme/ are not pages of the docs.
func Pages(files map[string][]byte) []SourcePage {
	var pages []SourcePage
	for name, body := range files {
		locale, rest := SplitLocale(name)
		if !strings.HasSuffix(rest, ".md") || strings.HasPrefix(rest, "readme/") {
			continue
		}
		meta, text := FrontMatter(string(body))
		pages = append(pages, SourcePage{
			Locale: locale, File: name,
			Path:  strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(rest, ".md"), "README"), "/"),
			Title: cmpOr(meta["title"], firstHeading(text), rest), Description: meta["description"], Body: text,
		})
	}
	slices.SortFunc(pages, func(a, b SourcePage) int { return cmp.Or(cmp.Compare(a.Locale, b.Locale), cmp.Compare(a.Path, b.Path)) })
	return pages
}

// A SearchPage is a page of the search index, and its sections.
type SearchPage struct {
	Path     string    `json:"p"`
	Title    string    `json:"t"`
	Sections []Section `json:"s"`
}

// Index builds the menu and the search index of an edition in locale and lang,
// as JSON. A page the locale lacks is taken from English, as the site shows it.
func Index(pages []SourcePage, edition Edition, locale, lang string) (nav, search []byte, err error) {
	shown := map[string]SourcePage{}
	for _, p := range pages {
		if p.Locale == locale || (p.Locale == DefaultLocale && shown[p.Path].Locale != locale) {
			shown[p.Path] = p
		}
	}
	paths := slices.Sorted(maps.Keys(shown))

	readme, ok := shown[""]
	var menu []Group
	if ok {
		menu = Nav(readme.Body, Location{Edition: edition.Name, Ref: edition.Ref, Locale: locale, Lang: lang, File: readme.File})
	}
	index := make([]SearchPage, 0, len(paths))
	for _, path := range paths {
		p := shown[path]
		out, err := Render(p.Body, Location{Edition: edition.Name, Ref: edition.Ref, Locale: locale, Lang: lang, File: p.File})
		if err != nil {
			return nil, nil, fmt.Errorf("docs: %s: %w", p.File, err)
		}
		index = append(index, SearchPage{Path: path, Title: p.Title, Sections: out.Sections})
	}
	if nav, err = json.Marshal(menu); err != nil {
		return nil, nil, err
	}
	search, err = json.Marshal(index)
	return nav, search, err
}

func cmpOr(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

// FrontMatter splits the "---" block at the top of a page from its text, and
// reads its "key: value" lines.
func FrontMatter(body string) (map[string]string, string) {
	meta := map[string]string{}
	rest, ok := strings.CutPrefix(body, "---\n")
	if !ok {
		return meta, body
	}
	head, text, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return meta, body
	}
	for _, line := range strings.Split(head, "\n") {
		if key, value, ok := strings.Cut(line, ":"); ok {
			meta[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	return meta, strings.TrimLeft(text, "\n")
}

func firstHeading(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if h, ok := strings.CutPrefix(line, "# "); ok {
			return strings.TrimSpace(h)
		}
	}
	return ""
}
