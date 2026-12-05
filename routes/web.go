package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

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
	route.Get("/docs", docs.Index)
	route.Get("/docs/{name}", docs.Short)
	route.Get("/docs/{edition}/{lang}", docs.Show)
	route.Get("/docs/{edition}/{lang}/{page...}", docs.Show)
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

	// Pages written in the panel, such as /brand. Every other path is a 404.
	route.Get("/{page}", content.Page)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
