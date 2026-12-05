package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/plugins"
)

func Show(r *web.Request) *web.Response {
	cards, err := plugins.Listed(r, 4)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Home", inertia.Props{"plugins": cards})
}
