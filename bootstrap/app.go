package bootstrap

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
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
			m.Web.Append(auth.Session[models.User]{Username: "username"})

			// The API group is stateless by default, so give it the web
			// group's session starter (which carries the configured
			// session store) so cookie login works on JSON routes...
			for _, mw := range m.Web {
				if start, ok := mw.(middleware.StartSession); ok {
					m.API.Append(
						middleware.EncryptCookies{},
						start,
						auth.Session[models.User]{Username: "username"},
					)
					break
				}
			}

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),

		// One engine tick per second; the engine decides from its settings
		// when collection (and later checks/prune) is actually due...
		Ticks: []laravel.Tick{
			{
				Name:          "engine",
				Every:         time.Second,
				Immediately:   true,
				When:          func(host laravel.Host) bool { return host.IsServer() },
				Run:           func(ctx context.Context) error { return services.From(ctx).Engine.RunDue(ctx) },
				RunOnShutdown: false,
			},
		},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}
