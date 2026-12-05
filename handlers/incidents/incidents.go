package incidents

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/format"
	"app/models"
)

type listQuery struct {
	State string `json:"state"`
	Limit int64  `json:"limit"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[listQuery]()
	if err != nil {
		return web.Fail(err)
	}

	state := query.State
	if state != "all" && state != "resolved" {
		state = "open"
	}
	limit := query.Limit
	if limit == 0 {
		limit = 50
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 500 {
		limit = 500
	}

	views, err := format.Incidents(r, state, int(limit))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"incidents": views})
}

func findIncident(ctx context.Context, id int64) (models.Incident, bool, error) {
	incident, err := model.Find[models.Incident](ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Incident{}, false, nil
	}

	return incident, err == nil, err
}

// Resolve marks an incident resolved manually. Unlike engine resolution it
// fires no recovery alert, matching fleet-hub.
func Resolve(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abortf(http.StatusNotFound, "incident not found")
	}
	incident, found, err := findIncident(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "incident not found")
	}

	now := date.Now(r)
	incident.State = "resolved"
	incident.ResolvedAt = &now
	if err := model.Save(r, &incident); err != nil {
		return web.Fail(err)
	}

	actions.Log(r, models.CurrentUsername(r), "incident.resolve", incident.Cause, "", r.IP())

	return web.JSON(map[string]any{"ok": true})
}
