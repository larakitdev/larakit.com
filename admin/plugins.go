package admin

import (
	"context"

	larakit "github.com/larakitdev/larakit-go"
	"github.com/larakitdev/larakit-go/action"
	"go.laravel.com/model"

	"app/models"
)

var pluginStatuses = []larakit.Choice{
	{Value: "pending", Label: "Waiting"},
	{Value: "approved", Label: "Listed"},
	{Value: "rejected", Label: "Rejected"},
}

var pluginColors = map[string]string{"pending": "warning", "approved": "success", "rejected": "danger"}

// Plugins are the plugin directory, at /admin/catalog ("plugins" is Larakit's own). A plugin shows on the site once it is listed.
func Plugins() *larakit.Resource[models.Plugin] {
	setStatus := func(status, done string) func(ctx context.Context, p *models.Plugin) (string, error) {
		return func(ctx context.Context, p *models.Plugin) (string, error) {
			p.Status = status
			return done, model.Save(ctx, p)
		}
	}
	labels := map[string]string{}
	for _, c := range pluginStatuses {
		labels[c.Value.(string)] = c.Label
	}
	return larakit.For[models.Plugin]("catalog", "Plugins").Icon("package").Group("Plugins").
		NavigationBadge(func(ctx context.Context) (int, error) {
			n, err := model.Query[models.Plugin]().WhereEq("status", "pending").Count(ctx)
			return int(n), err
		}).
		Columns(
			larakit.Text("name", "Plugin").Sortable().Searchable().Description("summary").Limit(60),
			larakit.Image("user.avatar", "").Round().Size(28),
			larakit.Text("author", "Developer").Sortable().Searchable().Description("user.email"),
			larakit.Bool("ai_ready", "AI-ready"),
			larakit.Text("version", "Version").Placeholder("—"),
			larakit.Badge("status", "Status").Sortable().Colors(pluginColors).Labels(labels),
			larakit.Text("created_at", "Sent").Since().Sortable(),
		).
		DefaultSort("-created_at").
		Form(func(in models.PluginInput, p *models.Plugin) {
			p.Name, p.Slug, p.Summary, p.Description = in.Name, in.Slug, in.Summary, in.Description
			p.Author, p.Repository, p.GoModule, p.RustCrate = in.Author, in.Repository, in.GoModule, in.RustCrate
			p.Brings, p.Version, p.AIReady, p.Status = in.Brings, in.Version, in.AIReady, in.Status
			p.Note = nil
			if in.Note != "" {
				p.Note = &in.Note
			}
		},
			larakit.ToggleButtons("status", "Status").Choices(pluginStatuses...).Colors(pluginColors),
			larakit.TextInput("name", "Name").Required().Autofocus(),
			larakit.TextInput("slug", "Address").Required().Prefix("larakit.com/plugins/"),
			larakit.TextInput("summary", "Summary").Required().Helper("One sentence for the plugin list."),
			larakit.TextInput("author", "Author").Required(),
			larakit.TextInput("repository", "Repository").Required().URL(),
			larakit.TextInput("go_module", "Go module").Helper("Leave empty when there is no Go package."),
			larakit.TextInput("rust_crate", "Rust crate").Helper("Leave empty when there is no Rust package."),
			larakit.TextInput("brings", "What it brings").Helper("Such as: a column, a field, a widget, a page."),
			larakit.TextInput("version", "Version"),
			larakit.Toggle("ai_ready", "AI-ready").OnColor("success").Helper("The plugin ships a skill for AI assistants."),
			larakit.Textarea("note", "Team note").Rows(2).Helper("Only the team sees this."),
			larakit.Textarea("description", "README").Rows(12),
		).
		Filters(
			larakit.SelectFilter[models.Plugin]("status", "Status", pluginStatuses...),
			larakit.ToggleFilter("sent", "Sent by a developer", func(_ context.Context, q *model.Builder[models.Plugin]) *model.Builder[models.Plugin] {
				return q.WhereNotNull("user_id")
			}),
		).
		Actions(
			action.New("approve", "List", setStatus("approved", "The plugin is on the site.")).Icon("check").Color("success").
				Authorize(func(_ context.Context, p *models.Plugin) bool { return p.Status != "approved" }),
			action.New("reject", "Reject", setStatus("rejected", "The plugin is hidden.")).Icon("x").Danger().
				Authorize(func(_ context.Context, p *models.Plugin) bool { return p.Status != "rejected" }),
		).
		Deletable()
}
