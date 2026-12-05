package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDocsTables(ctx context.Context) error {
	err := schema.Create(ctx, "doc_editions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.String("ref")
		table.Text("nav")
		table.Integer("position")
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	return schema.Create(ctx, "doc_pages", func(table *schema.Blueprint) {
		table.ID()
		table.String("edition")
		table.String("path")
		table.String("title")
		table.String("description")
		table.Text("body")
		table.Timestamps()
		table.Unique("edition", "path")
	})
}
