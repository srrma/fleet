package health

import (
	"time"

	"go.laravel.com/web"

	"app/services"
)

var startedAt = time.Now()

type engineStatus struct {
	Collecting bool `json:"collecting"`
	Checking   bool `json:"checking"`
}

type response struct {
	OK      bool         `json:"ok"`
	Version string       `json:"version"`
	Uptime  int64        `json:"uptime"`
	Engine  engineStatus `json:"engine"`
}

func Show(r *web.Request) *web.Response {
	return web.JSON(response{
		OK:      true,
		Version: services.Version,
		Uptime:  int64(time.Since(startedAt).Seconds()),
		Engine:  engineStatus{},
	})
}
