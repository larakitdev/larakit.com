package models

import "time"

// A DocEdition is one version of the docs, read from a tag of the Larakit
// repository (such as v0.2.0 for "0.2"), or from main.
type DocEdition struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Ref       string    `json:"ref"`
	Nav       string    `json:"nav"`
	Position  int64     `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// A DocPage is one Markdown file of an edition's docs/ folder.
type DocPage struct {
	ID          int64     `json:"id"`
	Edition     string    `json:"edition"`
	Path        string    `json:"path"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Body        string    `json:"body"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
