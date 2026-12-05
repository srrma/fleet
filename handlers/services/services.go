package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/format"
	"app/models"
	"app/services"
)

func findService(ctx context.Context, id int64) (models.Service, bool, error) {
	service, err := model.Find[models.Service](ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Service{}, false, nil
	}

	return service, err == nil, err
}

type listQuery struct {
	HostID int64 `json:"host_id"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[listQuery]()
	if err != nil {
		return web.Fail(err)
	}

	views, err := format.Services(r, query.HostID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"services": views})
}

type patchForm struct {
	DisplayName *string `json:"display_name,omitempty"`
	Grp         *string `json:"grp,omitempty"`
	Hidden      *bool   `json:"hidden,omitempty"`
	Pinned      *bool   `json:"pinned,omitempty"`
	Notes       *string `json:"notes,omitempty"`
}

func (f *patchForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DisplayName, rule.Max(120)),
		rule.Field(&f.Grp, rule.Max(40)),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abortf(http.StatusNotFound, "service not found")
	}
	service, found, err := findService(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "service not found")
	}

	form, err := r.Validate[patchForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.DisplayName != nil {
		service.DisplayName = form.DisplayName
	}
	if form.Grp != nil {
		service.Grp = *form.Grp
	}
	if form.Hidden != nil {
		service.Hidden = *form.Hidden
	}
	if form.Pinned != nil {
		service.Pinned = *form.Pinned
	}
	if form.Notes != nil {
		service.Notes = *form.Notes
	}

	if err := model.Save(r, &service); err != nil {
		return web.Fail(err)
	}

	detail, _ := json.Marshal(form)
	actions.Log(r, models.CurrentUsername(r), "service.update", service.Name, string(detail), r.IP())

	return web.JSON(map[string]any{"ok": true})
}

type actionForm struct {
	Action string `json:"action"`
}

func (f *actionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Action, rule.Required, rule.In("start", "stop", "restart")),
	)
}

func RunAction(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abortf(http.StatusNotFound, "service not found")
	}

	form, err := r.Validate[actionForm]()
	if err != nil {
		return web.Fail(err)
	}

	service, found, err := findService(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "service not found")
	}

	result, err := actions.ActOnService(r, services.From(r).SSH, service, form.Action)
	if err != nil {
		return web.Abortf(http.StatusBadGateway, "%v", err)
	}

	actions.Log(r, models.CurrentUsername(r), "service."+form.Action, service.Name, truncate(result.Output, 500), r.IP())

	hostID := service.HostID
	r.Background(func(ctx context.Context) error {
		if host, err := model.Find[models.Host](ctx, hostID); err == nil {
			services.From(ctx).Engine.CollectHost(ctx, host)
		}
		return nil
	})

	return web.JSON(result)
}

func truncate(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}

	return string(runes[:maxRunes])
}
