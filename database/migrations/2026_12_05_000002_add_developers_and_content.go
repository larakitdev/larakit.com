package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Developers sign in with GitHub and send plugins; the team signs in with a
// password and runs the panel. Posts, pages and the site settings are the
// content the panel manages.
func addDevelopersAndContent(ctx context.Context) error {
	err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("password").Nullable().Change()
		table.String("provider").Nullable()
		table.String("provider_id").Nullable()
		table.String("github_login").Nullable()
		table.String("avatar").Nullable()
		table.Boolean("is_admin").Default(false)
		table.Timestamp("banned_at").Nullable()
		table.Unique("provider", "provider_id")
	})
	if err != nil {
		return err
	}
	err = schema.Alter(ctx, "plugins", func(table *schema.Blueprint) {
		table.BigInteger("user_id").Nullable().Index()
		table.String("manifest").Default("")
		table.Text("note").Nullable()
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "posts", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("title")
		table.String("excerpt")
		table.Text("body")
		table.String("status").Default("draft").Index()
		table.Timestamp("published_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	err = schema.Create(ctx, "pages", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("title")
		table.Text("body")
		table.Boolean("in_footer").Default(false)
		table.Boolean("published").Default(false)
		table.Timestamps()
	})
	if err != nil {
		return err
	}
	return schema.Create(ctx, "site_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("hero_title")
		table.Text("hero_text")
		table.String("notice")
		table.String("notice_url")
		table.Boolean("submissions_open").Default(true)
		table.Timestamps()
	})
}
