package admin

import (
	"context"
	"time"

	larakit "github.com/larakitdev/larakit-go"

	"app/models"
	"app/site"
)

var postStatuses = []larakit.Choice{
	{Value: "draft", Label: "Draft"},
	{Value: "published", Label: "Published"},
}

var postColors = map[string]string{"draft": "gray", "published": "success"}

const markdownHelp = "Markdown: # headings, **bold**, [links](https://…), lists and ``` code blocks."

// Posts are the blog at /blog. A published post with a date in the future
// shows from that date on.
func Posts() *larakit.Resource[models.Post] {
	return larakit.For[models.Post]("posts", "Blog").Icon("file").Group("Content").
		Columns(
			larakit.Text("title", "Title").Sortable().Searchable().Description("excerpt").Limit(70),
			larakit.Badge("status", "Status").Colors(postColors).Labels(map[string]string{"draft": "Draft", "published": "Published"}),
			larakit.Text("published_at", "Date").Date().Sortable().Placeholder("—"),
			larakit.Text("updated_at", "Changed").Since().Sortable(),
		).
		DefaultSort("-updated_at").
		Form(func(in models.PostInput, p *models.Post) {
			p.Title, p.Slug, p.Excerpt, p.Body, p.Status, p.PublishedAt = in.Title, in.Slug, in.Excerpt, in.Body, in.Status, in.PublishedAt
			if p.Status == "published" && p.PublishedAt == nil {
				now := time.Now()
				p.PublishedAt = &now
			}
		},
			larakit.TextInput("title", "Title").Required().Autofocus(),
			larakit.TextInput("slug", "Address").Required().Prefix("larakit.com/blog/"),
			larakit.TextInput("excerpt", "Summary").Helper("One or two sentences for the blog list."),
			larakit.ToggleButtons("status", "Status").Choices(postStatuses...).Colors(postColors),
			larakit.DateTimePicker("published_at", "Date").Helper("Left empty, it is the moment you publish."),
			larakit.Textarea("body", "Text").Rows(20).Helper(markdownHelp),
		).
		Filters(larakit.SelectFilter[models.Post]("status", "Status", postStatuses...)).
		Deletable()
}

// Pages are pages of their own, such as larakit.com/brand.
func Pages() *larakit.Resource[models.Page] {
	return larakit.For[models.Page]("pages", "Pages").Icon("book").Group("Content").
		Columns(
			larakit.Text("title", "Title").Sortable().Searchable(),
			larakit.Text("slug", "Address").Prefix("/"),
			larakit.Bool("published", "Published"),
			larakit.Bool("in_footer", "In footer"),
			larakit.Text("updated_at", "Changed").Since().Sortable(),
		).
		DefaultSort("title").
		Form(func(in models.PageInput, p *models.Page) {
			p.Title, p.Slug, p.Body, p.InFooter, p.Published = in.Title, in.Slug, in.Body, in.InFooter, in.Published
		},
			larakit.TextInput("title", "Title").Required().Autofocus(),
			larakit.TextInput("slug", "Address").Required().Prefix("larakit.com/").
				Helper("Not one of the site's own addresses, such as docs, plugins or blog."),
			larakit.Toggle("published", "Published").OnColor("success"),
			larakit.Toggle("in_footer", "Link in the footer"),
			larakit.Textarea("body", "Text").Rows(20).Helper(markdownHelp),
		).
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
				larakit.TextInput("hero_title", "Title").Required(),
				larakit.Textarea("hero_text", "Text").Rows(3).Required(),
			),
			larakit.Section("Notice",
				larakit.TextInput("notice", "Text").Helper("Shown on top of every page. Leave empty for none."),
				larakit.TextInput("notice_url", "Link").Placeholder("https://… or /blog/…"),
			),
			larakit.Section("Plugin directory",
				larakit.Toggle("submissions_open", "Developers can send plugins").OnColor("success"),
			),
		))
}
