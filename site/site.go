// Package site reads what the panel says about the site as a whole.
package site

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Settings returns the site settings, or the defaults before anyone saved them.
func Settings(ctx context.Context) (models.SiteSettings, error) {
	s, err := model.Query[models.SiteSettings]().OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return models.DefaultSettings, nil
	}
	return s, err
}

// SaveSettings writes the one row of settings.
func SaveSettings(ctx context.Context, in models.SiteSettingsInput) error {
	s, err := Settings(ctx)
	if err != nil {
		return err
	}
	s.HeroTitle, s.HeroText, s.Notice, s.NoticeURL, s.SubmissionsOpen = in.HeroTitle, in.HeroText, in.Notice, in.NoticeURL, in.SubmissionsOpen
	if s.ID == 0 {
		return model.Create(ctx, &s)
	}
	return model.Save(ctx, &s)
}

// A FooterLink is a published page listed in the footer.
type FooterLink struct {
	Title string `json:"title"`
	Href  string `json:"href"`
}

func FooterLinks(ctx context.Context) ([]FooterLink, error) {
	pages, err := model.Query[models.Page]().WhereEq("published", true).WhereEq("in_footer", true).OrderBy("title").Get(ctx)
	if err != nil {
		return nil, err
	}
	links := make([]FooterLink, len(pages))
	for i, p := range pages {
		links[i] = FooterLink{Title: p.Title, Href: "/" + p.Slug}
	}
	return links, nil
}

// Version is the newest released version of Larakit, such as "0.2.0". It
// comes from the tags the docs are read from, so a new release shows up with
// its docs. It is "" before the first sync.
func Version(ctx context.Context) (string, error) {
	e, err := model.Query[models.DocEdition]().Where("ref", "<>", "main").OrderBy("position").First(ctx)
	if db.IsNotFound(err) {
		return "", nil
	}
	return strings.TrimPrefix(e.Ref, "v"), err
}
