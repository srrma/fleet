package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authhandlers "app/handlers/auth"
	"app/handlers/health"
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
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
