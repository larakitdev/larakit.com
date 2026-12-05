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
		db.Values{"name": "0.2", "ref": "v0.2.0", "nav": `[{"name":"Start","items":[{"title":"Install","page":"install"}]}]`, "position": 0, "created_at": now, "updated_at": now},
		db.Values{"name": "main", "ref": "main", "nav": "[]", "position": 1, "created_at": now, "updated_at": now},
	)
	if err != nil {
		t.Fatal(err)
	}
	err = db.Table("doc_pages").Insert(ctx, db.Values{
		"edition": "0.2", "path": "install", "title": "Install", "description": "",
		"body":       "# Install\n\n## Go or Rust\n\n```go\ngoCode()\n```\n\n```rust\nrust_code()\n```\n",
		"created_at": now, "updated_at": now,
	})
	if err != nil {
		t.Fatal(err)
	}

	client.Get("/docs/rust").AssertRedirect("/docs/0.2/rust")
	client.Get("/docs/latest/go/install").AssertRedirect("/docs/0.2/go/install")
	client.Get("/docs/0.2/go/install").AssertOK().AssertInertia("Docs/Show").AssertProp("title", "Install")
	client.Get("/docs/0.2/go/missing").AssertRedirect("/docs/0.2/go")
	client.Get("/docs/0.2/php/install").AssertNotFound()
	client.Get("/docs/9.9/go/install").AssertNotFound()
}
