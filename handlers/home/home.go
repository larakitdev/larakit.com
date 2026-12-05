package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/plugins"
	"app/site"
)

func Show(r *web.Request) *web.Response {
	cards, err := plugins.Listed(r, 4)
	if err != nil {
		return web.Fail(err)
	}
	settings, err := site.Settings(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Home", inertia.Props{
		"plugins":   cards,
		"heroTitle": settings.HeroTitle,
		"heroText":  settings.HeroText,
	})
}
