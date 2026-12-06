package feature_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestGitHubSignInMakesADeveloper(t *testing.T) {
	client := tests.New(t)
	profile := &social.Profile{Provider: social.GitHub, ID: "42", Nickname: "octo", Name: "Octo Cat", Avatar: "https://avatars.example/42"}

	client.FakeSocial(social.GitHub, profile).Get("/auth/github/callback").AssertRedirect("/account")
	client.AssertDatabaseHas("users", db.Values{"github_login": "octo", "provider_id": "42", "is_admin": false})
	client.Get("/account").AssertOK().AssertInertia("Account").AssertProp("user.login", "octo")

	// A renamed account is still the same developer.
	profile.Nickname = "octocat"
	client.NewBrowser().FakeSocial(social.GitHub, profile).Get("/auth/github/callback").AssertRedirect("/account")
	client.AssertDatabaseCount("users", 1).AssertDatabaseHas("users", db.Values{"github_login": "octocat"})
}

func TestDevelopersCannotOpenThePanel(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	dev := models.User{Name: "Dev", Email: "dev@example.com"}
	admin := models.User{Name: "Admin", Email: "admin@example.com", IsAdmin: true}
	for _, u := range []*models.User{&dev, &admin} {
		if err := model.Create(ctx, u); err != nil {
			t.Fatal(err)
		}
	}

	client.NewBrowser().Get("/admin").AssertRedirect("/login")
	client.NewBrowser().ActingAs(&dev).Get("/admin").AssertForbidden()
	client.NewBrowser().ActingAs(&admin).Get("/admin").AssertOK()
}

func TestBannedDevelopersCannotSignIn(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	provider, id, now := social.GitHub, "7", time.Now()
	banned := models.User{Name: "Spam", Email: "spam@example.com", Provider: &provider, ProviderID: &id, BannedAt: &now}
	if err := model.Create(ctx, &banned); err != nil {
		t.Fatal(err)
	}

	client.FakeSocial(social.GitHub, &social.Profile{Provider: social.GitHub, ID: "7", Nickname: "spam"}).
		Get("/auth/github/callback").AssertRedirect("/plugins")
	client.Get("/account").AssertPropMissing("user.login")
}

func TestADeveloperSendsAPlugin(t *testing.T) {
	raw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/octo/larakit-stars/HEAD/larakit.json":
			w.Write([]byte(`{"id":"stars","name":"Stars","version":"1.0.0","columns":["stars"],"fields":["stars"],"widgets":["average"],"ai":{"skill":"ai/SKILL.md"}}`))
		case "/octo/larakit-stars/HEAD/README.md":
			w.Write([]byte("# Stars\n\nRatings."))
		default:
			http.NotFound(w, r)
		}
	}))
	defer raw.Close()
	t.Setenv("PLUGINS_RAW_BASE", raw.URL)

	client := tests.New(t)
	ctx := client.Context()
	login := "octo"
	dev := models.User{Name: "Octo", Email: "octo@example.com", GitHubLogin: &login}
	if err := model.Create(ctx, &dev); err != nil {
		t.Fatal(err)
	}
	browser := client.ActingAs(&dev).From("/account")

	browser.Post("/account/plugins", url.Values{"repository": {"https://github.com/octo/nothing"}, "summary": {"Ratings."}}).
		AssertInvalidMessage("repository", "There is no larakit.json in octo/nothing. A plugin needs one.")
	browser.Post("/account/plugins", url.Values{"repository": {"https://gitlab.com/octo/x"}, "summary": {"Ratings."}}).
		AssertInvalid("repository")

	form := url.Values{"repository": {"https://github.com/octo/larakit-stars"}, "summary": {"Ratings."}, "go_module": {"github.com/octo/larakit-stars"}}
	browser.Post("/account/plugins", form).AssertRedirect("/account")
	client.AssertDatabaseHas("plugins", db.Values{
		"slug": "stars", "name": "Stars", "status": "pending", "user_id": dev.ID, "author": "octo",
		"version": "1.0.0", "ai_ready": true, "brings": "a column, a field, a widget",
	})
	p, err := model.Query[models.Plugin]().WhereEq("slug", "stars").First(ctx)
	if err != nil || p.Note != nil || !strings.Contains(p.Description, "Ratings.") {
		t.Fatalf("plugin = %+v, %v", p, err)
	}
	browser.Get("/account").AssertProp("plugins.0.status", "pending")

	// Someone else cannot take the id.
	other := "other"
	thief := models.User{Name: "Other", Email: "other@example.com", GitHubLogin: &other}
	if err := model.Create(ctx, &thief); err != nil {
		t.Fatal(err)
	}
	client.NewBrowser().ActingAs(&thief).From("/account").Post("/account/plugins", form).AssertInvalid("repository")
	client.AssertDatabaseCount("plugins", 1)
}
