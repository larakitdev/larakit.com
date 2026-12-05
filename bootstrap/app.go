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
			// The docs come from the Larakit repository: a new tag shows up within the hour.
			Name:        "docs-sync",
			Every:       time.Hour,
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
	return inertia.Props{
		"name":    config.From(r).App.Name,
		"version": "0.2.0",
		"status":  r.Session().Get("status"),
	}, nil
}

func syncDocs(ctx context.Context) error {
	_, err := docs.Sync(ctx, docs.NewGitHub())
	return err
}
