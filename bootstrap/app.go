package bootstrap

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/admin"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/docs"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/site"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Dokploy's Traefik is the only proxy in front of the app.
			m.Proxies = []string{"*"}

			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Packages: []laravel.Package{admin.Panel()},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Ticks: []laravel.Tick{{
			// The docs come from the Larakit repository: a new tag shows up within ten minutes.
			Name:        "docs-sync",
			Every:       10 * time.Minute,
			Immediately: true,
			When:        func(host laravel.Host) bool { return host.IsServer() },
			Run:         syncDocs,
		}},

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	settings, err := site.Settings(r)
	if err != nil {
		return nil, err
	}
	footer, err := site.FooterLinks(r)
	if err != nil {
		return nil, err
	}
	version, err := site.Version(r)
	if err != nil {
		return nil, err
	}
	var user any
	if u := models.CurrentUser(r); u != nil {
		user = inertia.Props{"name": u.Name, "login": u.Login(), "avatar": u.Avatar, "isAdmin": u.IsAdmin}
	}
	return inertia.Props{
		"name":    config.From(r).App.Name,
		"version": version,
		"status":  r.Session().Get("status"),
		"notice":  inertia.Props{"text": settings.Notice, "url": settings.NoticeURL},
		"footer":  footer,
		"user":    user,
	}, nil
}

func syncDocs(ctx context.Context) error {
	_, err := docs.Sync(ctx, docs.NewGitHub())
	return err
}
