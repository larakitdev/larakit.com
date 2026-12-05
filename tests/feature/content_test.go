package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestTheBlogShowsPublishedPosts(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	past, future := time.Now().Add(-time.Hour), time.Now().Add(24*time.Hour)
	for _, p := range []models.Post{
		{Slug: "hello", Title: "Hello", Body: "**Hi**", Status: "published", PublishedAt: &past},
		{Slug: "draft", Title: "Draft", Status: "draft", PublishedAt: &past},
		{Slug: "soon", Title: "Soon", Status: "published", PublishedAt: &future},
	} {
		if err := model.Create(ctx, &p); err != nil {
			t.Fatal(err)
		}
	}

	client.Get("/blog").AssertOK().AssertInertia("Blog/Index").AssertProp("posts.0.slug", "hello").AssertPropMissing("posts.1")
	client.Get("/blog/hello").AssertOK().AssertProp("html", "<p><strong>Hi</strong></p>\n")
	client.Get("/blog/draft").AssertNotFound()
	client.Get("/blog/soon").AssertNotFound()
}

func TestPagesAndSettingsShowOnTheSite(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	for _, p := range []models.Page{
		{Slug: "brand", Title: "Brand", Body: "Logo <script>x</script>", Published: true, InFooter: true},
		{Slug: "secret", Title: "Secret", Body: "No."},
	} {
		if err := model.Create(ctx, &p); err != nil {
			t.Fatal(err)
		}
	}
	settings := models.DefaultSettings
	settings.HeroTitle, settings.Notice = "Panels.", "0.2 is out"
	if err := model.Create(ctx, &settings); err != nil {
		t.Fatal(err)
	}

	client.Get("/brand").AssertOK().AssertInertia("Page").AssertProp("html", "<p>Logo <!-- raw HTML omitted -->x<!-- raw HTML omitted --></p>\n")
	client.Get("/secret").AssertNotFound()
	client.Get("/").AssertProp("heroTitle", "Panels.").AssertProp("notice.text", "0.2 is out").AssertProp("footer.0.href", "/brand")
}
