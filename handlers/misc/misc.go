package misc

import (
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/format"
	"app/models"
	"app/services"
)

func Events(r *web.Request) *web.Response {
	hub := services.From(r).Events
	id, ch := hub.Subscribe()

	return web.StreamEvents(func(send func(web.Event) error) error {
		defer hub.Unsubscribe(id)

		for {
			select {
			case <-r.Done():
				return nil
			case event, ok := <-ch:
				if !ok {
					return nil
				}
				if err := send(web.Event{Name: event.Type, Data: event.Data}); err != nil {
					return err
				}
			}
		}
	})
}

type settingsResponse struct {
	Version       string `json:"version"`
	SSHKey        string `json:"ssh_key"`
	SampleMS      int64  `json:"sample_ms"`
	RetentionDays int    `json:"retention_days"`
	SSEClients    int    `json:"sse_clients"`
	HostCount     int    `json:"host_count"`
	CheckCount    int    `json:"check_count"`
}

func Settings(r *web.Request) *web.Response {
	svc := services.From(r)

	hostCount, err := model.Query[models.Host]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	checkCount, err := model.Query[models.Check]().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(settingsResponse{
		Version:       services.Version,
		SSHKey:        svc.Fleet.SSHKey,
		SampleMS:      svc.Fleet.SampleInterval.Milliseconds(),
		RetentionDays: models.RetentionDays(r, svc.Fleet.RetentionDays),
		SSEClients:    svc.Events.Clients(),
		HostCount:     hostCount,
		CheckCount:    checkCount,
	})
}

type settingsForm struct {
	RetentionDays *int64 `json:"retention_days"`
}

func (f *settingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RetentionDays, rule.Integer, rule.Min(1), rule.Max(365)),
	)
}

func UpdateSettings(r *web.Request) *web.Response {
	form, err := r.Validate[settingsForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.RetentionDays != nil {
		if err := models.SetSetting(r, "retention_days", strconv.FormatInt(*form.RetentionDays, 10)); err != nil {
			return web.Fail(err)
		}
		actions.Log(r, models.CurrentUsername(r), "settings.update", "retention_days", "", r.IP())
	}

	return web.JSON(map[string]any{"ok": true})
}

type auditQuery struct {
	Limit int64 `json:"limit"`
}

func Audit(r *web.Request) *web.Response {
	query, err := r.Query[auditQuery]()
	if err != nil {
		return web.Fail(err)
	}

	limit := query.Limit
	if limit == 0 {
		limit = 100
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 500 {
		limit = 500
	}

	views, err := format.Audit(r, int(limit))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"entries": views})
}
