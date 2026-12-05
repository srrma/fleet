package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/spa"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", spa.Show)

	route.Fallback(func(r *web.Request) *web.Response {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			return web.Abort(http.StatusNotFound)
		}

		return spa.Show(r)
	})
}
