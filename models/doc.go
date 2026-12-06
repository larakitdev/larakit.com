package models

import "time"

// A DocEdition is one version of the docs, read from a tag of the Larakit
// repository (such as v0.2.0 for "0.2"), or from main.
type DocEdition struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Ref       string    `json:"ref"`
	Position  int64     `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// A DocPage is one Markdown file of an edition's docs/ folder, in English or
// in a translation such as docs/tr/.
type DocPage struct {
	ID          int64     `json:"id"`
	Edition     string    `json:"edition"`
	Locale      string    `json:"locale"`
	Path        string    `json:"path"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Body        string    `json:"body"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// A DocIndex is what an edition shows around its pages in one locale and
// language: the menu, and the search index, both as JSON.
type DocIndex struct {
	ID        int64     `json:"id"`
	Edition   string    `json:"edition"`
	Locale    string    `json:"locale"`
	Lang      string    `json:"lang"`
	Nav       string    `json:"nav"`
	Search    string    `json:"search"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
