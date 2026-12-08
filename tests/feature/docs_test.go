package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/tests"
)

func TestADocsPageShowsOneLanguage(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	now := time.Now()
	err := db.Table("doc_editions").Insert(ctx,
		db.Values{"name": "0.2", "ref": "v0.2.0", "position": 0, "created_at": now, "updated_at": now},
		db.Values{"name": "main", "ref": "main", "position": 1, "created_at": now, "updated_at": now},
	)
	if err != nil {
		t.Fatal(err)
	}
	err = db.Table("doc_pages").Insert(ctx,
		db.Values{
			"edition": "0.2", "locale": "en", "path": "install", "title": "Install", "description": "",
			"body":       "# Install\n\n## Go or Rust\n\n```go\ngoCode()\n```\n\n```rust\nrust_code()\n```\n",
			"created_at": now, "updated_at": now,
		},
		db.Values{
			"edition": "0.2", "locale": "tr", "path": "install", "title": "Kurulum", "description": "",
			"body": "# Kurulum\n\n## Go mu Rust mı\n", "created_at": now, "updated_at": now,
		},
		db.Values{
			"edition": "0.2", "locale": "en", "path": "tables", "title": "Tables", "description": "",
			"body": "# Tables\n", "created_at": now, "updated_at": now,
		},
		db.Values{
			"edition": "0.2", "locale": "en", "path": "cli/overview", "title": "Command line", "description": "",
			"body": "# Command line\n", "created_at": now, "updated_at": now,
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	err = db.Table("doc_indexes").Insert(ctx,
		db.Values{"edition": "0.2", "locale": "en", "lang": "go", "nav": `[{"name":"Start","items":[{"title":"Install","page":"install"}]}]`, "search": `[{"p":"install","t":"Install","s":[]}]`, "created_at": now, "updated_at": now},
		db.Values{"edition": "0.2", "locale": "tr", "lang": "go", "nav": `[{"name":"Başla","items":[{"title":"Kurulum","page":"install"}]}]`, "search": `[{"p":"install","t":"Kurulum","s":[]}]`, "created_at": now, "updated_at": now},
	)
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/docs/rust").AssertRedirect("/docs/0.2/rust")
	client.Get("/tr/docs/rust").AssertRedirect("/tr/docs/0.2/rust")
	client.Get("/docs/latest/go/install").AssertRedirect("/docs/0.2/go/install")
	client.Get("/tr/docs/latest/go/install").AssertRedirect("/tr/docs/0.2/go/install")
	client.Get("/docs/0.2/go/install").AssertOK().AssertInertia("Docs/Show").
		AssertProp("title", "Install").AssertProp("locale", "en")
	client.Get("/docs/0.2/go/missing").AssertRedirect("/docs/0.2/go")
	// A page that moved goes to its new address, for good, in every locale and from latest too.
	client.WithoutRedirects().Get("/docs/0.2/go/cli").AssertStatus(301).AssertRedirect("/docs/0.2/go/cli/overview")
	client.WithoutRedirects().Get("/tr/docs/0.2/rust/cli").AssertStatus(301).AssertRedirect("/tr/docs/0.2/rust/cli/overview")
	client.Get("/docs/latest/go/cli").AssertRedirect("/docs/0.2/go/cli")
	client.Get("/docs/0.2/go/cli/overview").AssertOK().AssertProp("title", "Command line")
	client.Get("/docs/0.2/php/install").AssertNotFound()
	client.Get("/docs/9.9/go/install").AssertNotFound()

	page := client.Get("/tr/docs/0.2/go/install").AssertOK().AssertInertia("Docs/Show").
		AssertProp("title", "Kurulum").AssertProp("locale", "tr").AssertProp("file", "docs/tr/install.md")
	page.AssertSeeHTML(`<html lang="tr">`).
		AssertSeeHTML(`hreflang="tr"`).AssertSeeHTML(`hreflang="x-default"`).
		AssertLink("alternate", "http://example.com/docs/0.2/go/install")
	client.Get("/tr/docs/0.2/go/tables").AssertOK().
		AssertProp("title", "Tables").AssertProp("locale", "tr").AssertProp("file", "docs/tables.md").
		AssertLink("canonical", "http://example.com/docs/0.2/go/tables")
	client.Get("/fr/docs/0.2/go/install").AssertNotFound()

	client.Get("/tr/docs/0.2/go/search.json").AssertOK().AssertJSONPath("0.t", "Kurulum")
	client.Get("/docs/0.2/go/search.json").AssertOK().AssertJSONPath("0.t", "Install")
	client.Get("/docs/0.2/rust/search.json").AssertNotFound()
}
