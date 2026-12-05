package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	alertshandlers "app/handlers/alerts"
	appshandlers "app/handlers/apps"
	authhandlers "app/handlers/auth"
	checkshandlers "app/handlers/checks"
	"app/handlers/health"
	hostshandlers "app/handlers/hosts"
	incidentshandlers "app/handlers/incidents"
	"app/handlers/misc"
	serviceshandlers "app/handlers/services"
	"app/middleware"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Get("/auth/me", authhandlers.Me)
	route.Post("/auth/setup", authhandlers.Setup)
	route.Post("/auth/login", authhandlers.Login)
	route.Post("/auth/logout", authhandlers.Logout)

	protected := route.Middleware(auth.Authenticate{}, middleware.SameOrigin{})

	protected.Post("/auth/password", authhandlers.UpdatePassword)
	protected.Get("/health", health.Show)

	protected.Get("/overview", hostshandlers.Overview)
	protected.Get("/events", misc.Events)
	protected.Get("/settings", misc.Settings)
	protected.Patch("/settings", misc.UpdateSettings)
	protected.Get("/audit", misc.Audit)

	protected.Get("/hosts", hostshandlers.Index)
	protected.Post("/hosts", hostshandlers.Create)
	protected.Get("/hosts/{id}", hostshandlers.Show)
	protected.Patch("/hosts/{id}", hostshandlers.Update)
	protected.Delete("/hosts/{id}", hostshandlers.Destroy)
	protected.Post("/hosts/{id}/collect", hostshandlers.Collect)
	protected.Post("/hosts/{id}/test", hostshandlers.Test)
	protected.Get("/hosts/{id}/samples", hostshandlers.Samples)
	protected.Get("/hosts/{id}/logs", hostshandlers.Logs)

	protected.Get("/services", serviceshandlers.Index)
	protected.Patch("/services/{id}", serviceshandlers.Update)
	protected.Post("/services/{id}/action", serviceshandlers.RunAction)

	protected.Get("/apps", appshandlers.Index)
	protected.Post("/apps", appshandlers.Create)
	protected.Patch("/apps/{id}", appshandlers.Update)
	protected.Delete("/apps/{id}", appshandlers.Destroy)
	protected.Post("/apps/{id}/action", appshandlers.RunAction)

	protected.Get("/checks", checkshandlers.Index)
	protected.Post("/checks", checkshandlers.Create)
	protected.Patch("/checks/{id}", checkshandlers.Update)
	protected.Delete("/checks/{id}", checkshandlers.Destroy)
	protected.Post("/checks/{id}/run", checkshandlers.RunNow)
	protected.Get("/checks/{id}/samples", checkshandlers.Samples)

	protected.Get("/incidents", incidentshandlers.Index)
	protected.Post("/incidents/{id}/resolve", incidentshandlers.Resolve)

	protected.Get("/alerts/channels", alertshandlers.Channels)
	protected.Post("/alerts/channels", alertshandlers.CreateChannel)
	protected.Patch("/alerts/channels/{id}", alertshandlers.UpdateChannel)
	protected.Delete("/alerts/channels/{id}", alertshandlers.DeleteChannel)
	protected.Post("/alerts/channels/{id}/test", alertshandlers.TestChannel)
	protected.Get("/alerts/rules", alertshandlers.Rules)
	protected.Post("/alerts/rules", alertshandlers.CreateRule)
	protected.Patch("/alerts/rules/{id}", alertshandlers.UpdateRule)
	protected.Delete("/alerts/rules/{id}", alertshandlers.DeleteRule)
	protected.Get("/alerts/events", alertshandlers.Events)
	protected.Post("/alerts/test", alertshandlers.TestAll)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]any{"laravel": laravel.Version})
}
