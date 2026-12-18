package admin

import (
	"context"

	larakit "github.com/larakitdev/larakit-go"
	"github.com/larakitdev/larakit-go/action"
	"go.laravel.com/model"

	"app/models"
)

var pluginStatuses = []larakit.Choice{
	{Value: "pending", Label: "Waiting", Icon: "clock"},
	{Value: "approved", Label: "Listed", Icon: "check"},
	{Value: "rejected", Label: "Rejected", Icon: "x"},
}

var (
	pluginColors = map[string]string{"pending": "warning", "approved": "success", "rejected": "danger"}
	pluginLabels = map[string]string{"pending": "Waiting", "approved": "Listed", "rejected": "Rejected"}
)

type pluginQuery = func(ctx context.Context, q *model.Builder[models.Plugin]) *model.Builder[models.Plugin]

func withStatus(status string) pluginQuery {
	return func(_ context.Context, q *model.Builder[models.Plugin]) *model.Builder[models.Plugin] {
		return q.WhereEq("status", status)
	}
}

// Plugins are the plugin directory, at /admin/catalog ("plugins" is Larakit's
// own name). A plugin shows on the site once it is listed.
func Plugins() *larakit.Resource[models.Plugin] {
	setStatus := func(status, done string) func(ctx context.Context, p *models.Plugin) (string, error) {
		return func(ctx context.Context, p *models.Plugin) (string, error) {
			p.Status = status
			return done, model.Save(ctx, p)
		}
	}
	return larakit.For[models.Plugin]("catalog", "Plugins").Icon("package").Group("Directory").
		GloballySearchable().
		NavigationBadge(func(ctx context.Context) (int, error) {
			n, err := model.Query[models.Plugin]().WhereEq("status", "pending").Count(ctx)
			return n, err
		}).
		Tabs(
			larakit.NewTab[models.Plugin]("pending", "Waiting").Icon("clock").Color("warning").Default().Query(withStatus("pending")),
			larakit.NewTab[models.Plugin]("approved", "Listed").Icon("check").Color("success").Query(withStatus("approved")),
			larakit.NewTab[models.Plugin]("rejected", "Rejected").Icon("x").Color("danger").Query(withStatus("rejected")),
			larakit.NewTab[models.Plugin]("all", "All").Icon("list"),
		).
		Columns(
			larakit.TextColumn("name").Label("Plugin").Sortable().Searchable().Description("summary").Limit(60),
			larakit.ImageColumn("user.avatar").Label("").Round().Size(28),
			larakit.TextColumn("author").Label("Developer").Sortable().Searchable().Description("user.email"),
			larakit.TextColumn("brings").Placeholder("—").Limit(40).Toggleable(),
			larakit.IconColumn("ai_ready").Label("AI-ready").Center(),
			larakit.TextColumn("version").Placeholder("—").Prefix("v"),
			larakit.TextColumn("status").Badge().Sortable().Colors(pluginColors).Labels(pluginLabels),
			larakit.TextColumn("created_at").Label("Sent").Since().Sortable(),
		).
		DefaultSort("-created_at").
		Empty("No plugins here", "Developers send plugins from larakit.com/account.").
		Infolist(
			larakit.Section("Listing",
				larakit.TextEntry("name", "Name"),
				larakit.BadgeEntry("status", "Status").Colors(pluginColors).Labels(pluginLabels),
				larakit.TextEntry("summary", "Summary").SpanFull(),
				larakit.TextEntry("brings", "Brings").Placeholder("—"),
				larakit.TextEntry("version", "Version").Placeholder("—"),
				larakit.BoolEntry("ai_ready", "AI-ready").TrueIcon("check").FalseIcon("x"),
				larakit.TextEntry("created_at", "Sent").DateTime(),
			).Icon("package").Columns(2).Span(2),
			larakit.Section("Developer",
				larakit.ImageEntry("user.avatar", "").Round().Size(48),
				larakit.TextEntry("author", "GitHub").Icon("user").Copyable(),
				larakit.TextEntry("user.name", "Name").Placeholder("—"),
				larakit.TextEntry("user.email", "Email").Icon("mail").Copyable().Placeholder("—"),
				larakit.TextEntry("note", "Team note").Icon("flag").IconColor("warning").Placeholder("—"),
			).Icon("user").Columns(1).Span(1),
			larakit.Section("Install",
				larakit.TextEntry("repository", "Repository").Icon("link").Copyable(),
				larakit.TextEntry("go_module", "Go module").Copyable().Placeholder("No Go package"),
				larakit.TextEntry("rust_crate", "Rust crate").Copyable().Placeholder("No Rust crate"),
			).Icon("download").Columns(1).SpanFull(),
			larakit.Section("README",
				larakit.MarkdownEntry("description", "").SpanFull(),
			).Icon("book").SpanFull().Collapsible(),
			larakit.Section("larakit.json",
				larakit.CodeEntry("manifest", "").SpanFull(),
			).Icon("code").SpanFull().Collapsed(),
		).
		InfolistColumns(3).
		Form(func(in models.PluginInput, p *models.Plugin) {
			p.Name, p.Slug, p.Summary, p.Description = in.Name, in.Slug, in.Summary, in.Description
			p.Author, p.Repository, p.GoModule, p.RustCrate = in.Author, in.Repository, in.GoModule, in.RustCrate
			p.Brings, p.Version, p.AIReady, p.Status = in.Brings, in.Version, in.AIReady, in.Status
			p.Note = nil
			if in.Note != "" {
				p.Note = &in.Note
			}
		},
			larakit.Section("Listing",
				larakit.TextInput("name", "Name").Required().Autofocus(),
				larakit.TextInput("slug", "Address").Required().Prefix("larakit.com/plugins/"),
				larakit.TextInput("summary", "Summary").Required().Helper("One sentence for the plugin list."),
				larakit.TextInput("brings", "What it brings").Helper("Such as: a column, a field, a widget."),
				larakit.TextInput("version", "Version"),
				larakit.Toggle("ai_ready", "AI-ready").OnColor("success").Helper("The plugin ships a skill for AI assistants."),
			).Icon("package").Columns(2).Span(2),
			larakit.Section("Review",
				larakit.ToggleButtons("status", "Status").Choices(pluginStatuses...).Colors(pluginColors).Soft(),
				larakit.TextInput("author", "Developer").Required(),
				larakit.Textarea("note", "Team note").Rows(3).Helper("Only the team sees this."),
			).Icon("shield").Span(1),
			larakit.Section("Packages",
				larakit.TextInput("repository", "Repository").Required().URL(),
				larakit.TextInput("go_module", "Go module").Helper("Empty when there is no Go package."),
				larakit.TextInput("rust_crate", "Rust crate").Helper("Empty when there is no Rust crate."),
			).Icon("download").Columns(3).SpanFull(),
			larakit.Section("README",
				larakit.MarkdownEditor("description", "").Helper("Read from the repository when the plugin was sent."),
			).Icon("book").SpanFull(),
		).
		FormColumns(3).
		Filters(
			larakit.ToggleFilter("ai", "AI-ready", func(_ context.Context, q *model.Builder[models.Plugin]) *model.Builder[models.Plugin] {
				return q.WhereEq("ai_ready", true)
			}),
			larakit.ToggleFilter("sent", "Sent by a developer", func(_ context.Context, q *model.Builder[models.Plugin]) *model.Builder[models.Plugin] {
				return q.WhereNotNull("user_id")
			}),
		).
		Actions(
			action.New("approve", "List", setStatus("approved", "The plugin is on the site.")).Icon("check").Color("success").Soft().
				Confirm("List this plugin on larakit.com/plugins?").
				Authorize(func(_ context.Context, p *models.Plugin) bool { return p.Status != "approved" }),
			action.New("reject", "Reject", setStatus("rejected", "The plugin is hidden.")).Icon("x").Danger().InMenu().
				Confirm("Hide this plugin from the site?").ModalDescription("The developer sees it as not listed on their account page.").
				Authorize(func(_ context.Context, p *models.Plugin) bool { return p.Status != "rejected" }),
		).
		BulkActions(
			action.NewBulk("approve", "List", func(ctx context.Context, items []*models.Plugin) (string, error) {
				for _, p := range items {
					p.Status = "approved"
					if err := model.Save(ctx, p); err != nil {
						return "", err
					}
				}
				return "The plugins are on the site.", nil
			}).Icon("check").Color("success").Confirm("List the chosen plugins?"),
		).
		Exportable().
		Deletable()
}

// developerPlugins is the list of plugins on a developer's page.
func developerPlugins() *larakit.Resource[models.Plugin] {
	return larakit.For[models.Plugin]("developer-plugins", "Plugins").
		Columns(
			larakit.TextColumn("name").Label("Plugin").Description("summary").Limit(60),
			larakit.TextColumn("version").Placeholder("—").Prefix("v"),
			larakit.TextColumn("status").Badge().Colors(pluginColors).Labels(pluginLabels),
			larakit.TextColumn("created_at").Label("Sent").Since().Sortable(),
		).
		DefaultSort("-created_at").
		Empty("No plugins yet", "They have not sent a plugin.")
}
