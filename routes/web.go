package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	appdocs "app/docs"

	"app/handlers/account"
	"app/handlers/content"
	"app/handlers/docs"
	"app/handlers/home"
	"app/handlers/login"
	"app/handlers/plugins"
	"app/handlers/sociallogin"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show)
	// The docs in English at /docs/..., and in every other locale under its
	// own prefix, such as /tr/docs/....
	for _, prefix := range docsPrefixes() {
		route.Get(prefix+"/docs", docs.Index)
		route.Get(prefix+"/docs/{name}", docs.Short)
		route.Get(prefix+"/docs/{edition}/{lang}", docs.Show)
		route.Get(prefix+"/docs/{edition}/{lang}/search.json", docs.Search)
		route.Get(prefix+"/docs/{edition}/{lang}/{page...}", docs.Show)
	}
	route.Get("/plugins", plugins.Index)
	route.Get("/plugins/{plugin}", plugins.Show)
	route.Get("/blog", content.Blog)
	route.Get("/blog/{post}", content.Post)
	route.Get("/account", account.Show)
	route.Post("/account/plugins", account.Store)
	route.Post("/logout", account.Logout)
	route.Get("/auth/github/redirect", sociallogin.Redirect)
	route.Get("/auth/github/callback", sociallogin.Callback)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", login.Show).Name("login")
		route.Post("/login", login.Store)
	})

	// Pages written in the panel, such as /brand, after the files in public/.
	// Every other path is a 404.
	route.Fallback(content.Page)
}

func docsPrefixes() []string {
	prefixes := []string{""}
	for _, locale := range appdocs.Locales[1:] {
		prefixes = append(prefixes, "/"+locale)
	}
	return prefixes
}
