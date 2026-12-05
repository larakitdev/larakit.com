package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPluginsTable(ctx context.Context) error {
	return schema.Create(ctx, "plugins", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("name")
		table.String("summary")
		table.Text("description")
		table.String("author")
		table.String("repository")
		table.String("go_module")
		table.String("rust_crate")
		table.String("brings")
		table.String("version")
		table.Boolean("ai_ready").Default(false)
		table.String("status").Default("pending").Index()
		table.Timestamps()
	})
}
