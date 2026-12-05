package models

import (
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// A Plugin is a package listed in the plugin directory. Only approved ones show.
type Plugin struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Summary     string    `json:"summary"`
	Description string    `json:"description"`
	Author      string    `json:"author"`
	Repository  string    `json:"repository"`
	GoModule    string    `json:"go_module"`
	RustCrate   string    `json:"rust_crate"`
	Brings      string    `json:"brings"`
	Version     string    `json:"version"`
	AIReady     bool      `json:"ai_ready" db:"ai_ready"`
	Status      string    `json:"status"`
	UserID      *int64    `json:"user_id"`
	Manifest    string    `json:"manifest"`
	Note        *string   `json:"note"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User *User `json:"user" model:"belongs_to"`
}

// Languages are the languages the plugin has a package for.
func (p *Plugin) Languages() []string {
	var list []string
	if p.GoModule != "" {
		list = append(list, "Go")
	}
	if p.RustCrate != "" {
		list = append(list, "Rust")
	}
	return list
}

type PluginInput struct {
	Name        string `json:"name"`
	Slug        string `json:"slug" transform:"lowercase"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
	Author      string `json:"author"`
	Repository  string `json:"repository"`
	GoModule    string `json:"go_module"`
	RustCrate   string `json:"rust_crate"`
	Brings      string `json:"brings"`
	Version     string `json:"version"`
	AIReady     bool   `json:"ai_ready"`
	Status      string `json:"status"`
	Note        string `json:"note"`
}

func (f *PluginInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
		rule.Field(&f.Slug, rule.Required, rule.Max(60), rule.AlphaDash),
		rule.Field(&f.Summary, rule.Required, rule.Max(160)),
		rule.Field(&f.Description, rule.Max(20000)),
		rule.Field(&f.Author, rule.Required, rule.Max(80)),
		rule.Field(&f.Repository, rule.Required, rule.Max(200)),
		rule.Field(&f.GoModule, rule.Max(200)),
		rule.Field(&f.RustCrate, rule.Max(80)),
		rule.Field(&f.Brings, rule.Max(200)),
		rule.Field(&f.Version, rule.Max(40)),
		rule.Field(&f.Status, rule.Required, rule.In("pending", "approved", "rejected")),
		rule.Field(&f.Note, rule.Max(2000)),
	)
}
