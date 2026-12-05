// Package admin is the site's own admin panel, built with Larakit.
package admin

import (
	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Panel is the admin panel at /admin. Plugins, docs editions and pages are
// managed here as the site grows.
func Panel() *larakit.Panel {
	return &larakit.Panel{
		Name:   "Larakit",
		Path:   "/admin",
		Access: func(r *web.Request) bool { return auth.Check(r) },
		Login:  "/login",
		Logo:   "/images/logo.svg", LogoDark: "/images/logo-dark.svg", Favicon: "/images/icon.svg",
		Screens: []larakit.Screen{Plugins()},
		User: func(r *web.Request) *larakit.Visitor {
			user := auth.User[models.User](r)
			if user == nil {
				return nil
			}
			return &larakit.Visitor{Name: user.Name, Detail: user.Email}
		},
		Logout: auth.Logout,
		// larakit:roles
		// larakit:roles end
	}
}
