package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// The docs tables only hold what docs:sync reads from the Larakit repository,
// so they are made again empty and the next sync fills them.
func readTheDocsInMoreLanguages(ctx context.Context) error {
	for _, table := range []string{"doc_pages", "doc_editions"} {
		if err := schema.DropIfExists(ctx, table); err != nil {
			return err
		}
	}
	err := schema.Create(ctx, "doc_editions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("ref")
		table.Integer("position")
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "doc_pages", func(table *schema.Blueprint) {
		table.ID()
		table.String("edition")
		table.String("locale")
		table.String("path")
		table.String("title")
		table.String("description")
		table.Text("body")
		table.Timestamps()
		table.Unique("edition", "locale", "path")
	})
	if err != nil {
		return err
	}
	return schema.Create(ctx, "doc_indexes", func(table *schema.Blueprint) {
		table.ID()
		table.String("edition")
		table.String("locale")
		table.String("lang")
		table.Text("nav")
		table.Text("search")
		table.Timestamps()
		table.Unique("edition", "locale", "lang")
	})
}
