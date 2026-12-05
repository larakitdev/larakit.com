package docs

import (
	"context"
	"encoding/json"
	"fmt"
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
		if err := store(ctx, edition, position, files); err != nil {
			return done, err
		}
		done = append(done, fmt.Sprintf("%s (%s): %d pages", edition.Name, edition.Ref, len(files)))
	}
	names := make([]string, len(editions))
	for i, e := range editions {
		names[i] = e.Name
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("doc_pages").WhereNotIn("edition", names).Delete(ctx); err != nil {
			return err
		}
		_, err := db.Table("doc_editions").WhereNotIn("name", names).Delete(ctx)
		return err
	})
	return done, err
}

func store(ctx context.Context, edition Edition, position int, files map[string][]byte) error {
	now := time.Now()
	nav, err := json.Marshal(Nav(string(files["README.md"]), edition.Ref))
	if err != nil {
		return err
	}
	rows := make([]db.Values, 0, len(files))
	for name, body := range files {
		meta, text := FrontMatter(string(body))
		rows = append(rows, db.Values{
			"edition": edition.Name, "path": strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(name, ".md"), "README"), "/"),
			"title": cmpOr(meta["title"], firstHeading(text), name), "description": meta["description"],
			"body": text, "created_at": now, "updated_at": now,
		})
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table("doc_pages").WhereEq("edition", edition.Name).Delete(ctx); err != nil {
			return err
		}
		if len(rows) > 0 {
			if err := db.Table("doc_pages").Insert(ctx, rows...); err != nil {
				return err
			}
		}
		_, err := db.Table("doc_editions").Upsert(ctx,
			[]db.Values{{"name": edition.Name, "ref": edition.Ref, "nav": string(nav), "position": position, "created_at": now, "updated_at": now}},
			[]string{"name"},
			[]string{"ref", "nav", "position", "updated_at"},
		)
		return err
	})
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
