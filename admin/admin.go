// Package admin is the site's own admin panel, built with Larakit.
package admin

import (
	larakit "github.com/larakitdev/larakit-go"
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Panel is the admin panel at /admin: the plugin directory and the developers
// who send plugins, the blog, the pages and the settings of the site.
func Panel() *larakit.Panel {
	return &larakit.Panel{
		Name:   "Larakit",
		Path:   "/admin",
		// Only the team: developers who signed in with GitHub stay on the site.
		Access: func(r *web.Request) bool {
			user := models.CurrentUser(r)
			return user != nil && user.IsAdmin && user.BannedAt == nil
		},
		Login:  "/login",
		Logo:   "/images/logo.svg", LogoDark: "/images/logo-dark.svg", Favicon: "/images/icon.svg",
		Screens: []larakit.Screen{Plugins(), Developers(), Posts(), Pages(), Team()},
		Pages:   []*larakit.Page{Settings()},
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
