package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/docs"
	"app/handlers/home"
	"app/handlers/login"
	"app/handlers/plugins"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show)
	route.Get("/docs", docs.Index)
	route.Get("/docs/{name}", docs.Short)
	route.Get("/docs/{edition}/{lang}", docs.Show)
	route.Get("/docs/{edition}/{lang}/{page...}", docs.Show)
	route.Get("/plugins", plugins.Index)
	route.Get("/plugins/{plugin}", plugins.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", login.Show).Name("login")
		route.Post("/login", login.Store)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
