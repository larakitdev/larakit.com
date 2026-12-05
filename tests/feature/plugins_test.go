package feature_test

import (
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestOnlyListedPluginsShow(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	for _, p := range []models.Plugin{
		{Slug: "stars", Name: "Stars", Summary: "Ratings.", Author: "Larakit", Repository: "https://github.com/larakitdev/stars", GoModule: "github.com/larakitdev/stars", AIReady: true, Status: "approved"},
		{Slug: "waiting", Name: "Waiting", Summary: "Not yet.", Author: "Someone", Repository: "https://example.com", Status: "pending"},
	} {
		if err := model.Create(ctx, &p); err != nil {
			t.Fatal(err)
		}
	}

	client.Get("/plugins").AssertOK().AssertInertia("Plugins/Index").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("plugins", 1).First("plugins", func(p *webtest.JSON) {
			p.Equals("slug", "stars").Equals("aiReady", true).Etc()
		})
	})
	client.Get("/").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) { props.Count("plugins", 1) })
	client.Get("/plugins/stars").AssertOK().AssertInertia("Plugins/Show").AssertProp("goModule", "github.com/larakitdev/stars")
	client.Get("/plugins/waiting").AssertNotFound()
}
