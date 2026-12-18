package admin

import (
	"context"
	"time"

	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/model"

	"app/models"
	"app/site"
)

var postStatuses = []larakit.Choice{
	{Value: "draft", Label: "Draft"},
	{Value: "published", Label: "Published"},
}

var postColors = map[string]string{"draft": "gray", "published": "success"}

// Posts are the blog at /blog. A published post with a date in the future
// shows from that date on.
func Posts() *larakit.Resource[models.Post] {
	type posts = *model.Builder[models.Post]
	return larakit.For[models.Post]("posts", "Blog").Icon("file").Group("Content").
		GloballySearchable().
		Tabs(
			larakit.NewTab[models.Post]("all", "All").Icon("list").Default(),
			larakit.NewTab[models.Post]("published", "Published").Icon("globe").Color("success").
				Query(func(_ context.Context, q posts) posts { return q.WhereEq("status", "published") }),
			larakit.NewTab[models.Post]("draft", "Drafts").Icon("edit").Color("gray").
				Query(func(_ context.Context, q posts) posts { return q.WhereEq("status", "draft") }),
		).
		Empty("No posts yet", "Write the first one with New.").
		Columns(
			larakit.TextColumn("title").Sortable().Searchable().Description("excerpt").Limit(70),
			larakit.TextColumn("status").Badge().Colors(postColors).Labels(map[string]string{"draft": "Draft", "published": "Published"}),
			larakit.TextColumn("published_at").Label("Date").Date().Sortable().Placeholder("—"),
			larakit.TextColumn("updated_at").Label("Changed").Since().Sortable(),
		).
		DefaultSort("-updated_at").
		Form(func(in models.PostInput, p *models.Post) {
			p.Title, p.Slug, p.Excerpt, p.Body, p.Status, p.PublishedAt = in.Title, in.Slug, in.Excerpt, in.Body, in.Status, in.PublishedAt
			if p.Status == "published" && p.PublishedAt == nil {
				now := time.Now()
				p.PublishedAt = &now
			}
		},
			larakit.Section("Post",
				larakit.TextInput("title").Required().Autofocus(),
				larakit.TextInput("slug").Label("Address").Required().Prefix("larakit.com/blog/"),
				larakit.Textarea("excerpt").Label("Summary").Rows(2).Helper("One or two sentences for the blog list and for search engines."),
			).Icon("file").Span(2),
			larakit.Section("Publishing",
				larakit.ToggleButtons("status").Choices(postStatuses...).Colors(postColors).Soft(),
				larakit.DateTimePicker("published_at").Label("Date").Helper("Empty: the moment you publish. A later date waits until then."),
			).Icon("calendar").Span(1),
			larakit.Section("Text",
				larakit.MarkdownEditor("body").Label(""),
			).Icon("edit").SpanFull(),
		).
		FormColumns(3).
		Deletable()
}

// Pages are pages of their own, such as larakit.com/brand.
func Pages() *larakit.Resource[models.Page] {
	return larakit.For[models.Page]("pages", "Pages").Icon("book").Group("Content").
		Empty("No pages yet", "Pages such as /brand or /sponsors are written here.").
		Columns(
			larakit.TextColumn("title").Sortable().Searchable(),
			larakit.TextColumn("slug").Label("Address").Prefix("/"),
			larakit.IconColumn("published"),
			larakit.IconColumn("in_footer"),
			larakit.TextColumn("updated_at").Label("Changed").Since().Sortable(),
		).
		DefaultSort("title").
		Form(func(in models.PageInput, p *models.Page) {
			p.Title, p.Slug, p.Body, p.InFooter, p.Published = in.Title, in.Slug, in.Body, in.InFooter, in.Published
		},
			larakit.Section("Page",
				larakit.TextInput("title").Required().Autofocus(),
				larakit.TextInput("slug").Label("Address").Required().Prefix("larakit.com/").
					Helper("Not one of the site's own addresses, such as docs, plugins or blog."),
			).Icon("book").Span(2),
			larakit.Section("Publishing",
				larakit.Toggle("published").OnColor("success"),
				larakit.Toggle("in_footer").Label("Link in the footer"),
			).Icon("globe").Span(1),
			larakit.Section("Text",
				larakit.MarkdownEditor("body").Label(""),
			).Icon("edit").SpanFull(),
		).
		FormColumns(3).
		Deletable()
}

// Settings are the words of the home page, the notice on top of every page
// and whether the plugin directory takes new plugins.
func Settings() *larakit.Page {
	load := func(ctx context.Context) (models.SiteSettingsInput, error) {
		s, err := site.Settings(ctx)
		return models.SiteSettingsInput{
			HeroTitle: s.HeroTitle, HeroText: s.HeroText, Notice: s.Notice, NoticeURL: s.NoticeURL,
			SubmissionsOpen: s.SubmissionsOpen,
		}, err
	}
	save := func(ctx context.Context, in models.SiteSettingsInput) (string, error) {
		return "The site shows the new settings.", site.SaveSettings(ctx, in)
	}
	return larakit.NewPage("site", "Site").Icon("globe").Group("Settings").
		Description("What the home page says, and the notice on top of every page.").
		Form(larakit.NewPageForm(load, save,
			larakit.Section("Home page",
				larakit.TextInput("hero_title").Label("Title").Required(),
				larakit.Textarea("hero_text").Label("Text").Rows(3).Required(),
			).Icon("home").Description("The big title and the sentence under it."),
			larakit.Section("Notice",
				larakit.TextInput("notice").Label("Text").Helper("Shown on top of every page. Leave empty for none."),
				larakit.TextInput("notice_url").Label("Link").Placeholder("https://… or /blog/…"),
			).Icon("bell").Description("A green bar on top of every page, such as for a release."),
			larakit.Section("Plugin directory",
				larakit.Toggle("submissions_open").Label("Developers can send plugins").OnColor("success"),
			).Icon("package"),
		))
}
