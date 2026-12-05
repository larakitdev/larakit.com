package models

import (
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// A Post is a news item of the blog.
type Post struct {
	ID          int64      `json:"id"`
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Excerpt     string     `json:"excerpt"`
	Body        string     `json:"body"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type PostInput struct {
	Title       string     `json:"title"`
	Slug        string     `json:"slug" transform:"lowercase"`
	Excerpt     string     `json:"excerpt"`
	Body        string     `json:"body"`
	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
}

func (f *PostInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(120)),
		rule.Field(&f.Slug, rule.Required, rule.Max(80), rule.AlphaDash),
		rule.Field(&f.Excerpt, rule.Max(240)),
		rule.Field(&f.Body, rule.Max(100000)),
		rule.Field(&f.Status, rule.Required, rule.In("draft", "published")),
	)
}

// A Page is a page of its own on the site, such as /brand or /sponsors.
type Page struct {
	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	InFooter  bool      `json:"in_footer"`
	Published bool      `json:"published"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PageInput struct {
	Title     string `json:"title"`
	Slug      string `json:"slug" transform:"lowercase"`
	Body      string `json:"body"`
	InFooter  bool   `json:"in_footer"`
	Published bool   `json:"published"`
}

func (f *PageInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(120)),
		rule.Field(&f.Slug, rule.Required, rule.Max(80), rule.AlphaDash),
		rule.Field(&f.Body, rule.Max(100000)),
	)
}

// SiteSettings are the words of the home page and the notice on top of every
// page. There is one row.
type SiteSettings struct {
	ID              int64     `json:"id"`
	HeroTitle       string    `json:"hero_title"`
	HeroText        string    `json:"hero_text"`
	Notice          string    `json:"notice"`
	NoticeURL       string    `json:"notice_url" db:"notice_url"`
	SubmissionsOpen bool      `json:"submissions_open"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// DefaultSettings are the words the site starts with.
var DefaultSettings = SiteSettings{
	HeroTitle: "Admin panels for Laravel.",
	HeroText: "Describe tables, forms, actions and dashboards in Go or Rust. Larakit ships the UI inside the " +
		"package, so there is no Node and no build step in your project.",
	SubmissionsOpen: true,
}

type SiteSettingsInput struct {
	HeroTitle       string `json:"hero_title"`
	HeroText        string `json:"hero_text"`
	Notice          string `json:"notice"`
	NoticeURL       string `json:"notice_url"`
	SubmissionsOpen bool   `json:"submissions_open"`
}

func (f *SiteSettingsInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.HeroTitle, rule.Required, rule.Max(80)),
		rule.Field(&f.HeroText, rule.Required, rule.Max(400)),
		rule.Field(&f.Notice, rule.Max(140)),
		rule.Field(&f.NoticeURL, rule.Max(200)),
	)
}
