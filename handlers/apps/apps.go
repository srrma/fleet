package apps

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/format"
	"app/models"
	"app/services"
)

func findApp(ctx context.Context, id int64) (models.App, bool, error) {
	app, err := model.Find[models.App](ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.App{}, false, nil
	}

	return app, err == nil, err
}

func Index(r *web.Request) *web.Response {
	views, err := format.Apps(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"apps": views})
}

type appForm struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Icon        string  `json:"icon"`
	URL         string  `json:"url"`
	ServiceIDs  []int64 `json:"service_ids"`
}

func (f *appForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.Icon, rule.Max(40)),
		rule.Field(&f.URL, rule.Max(300), rule.When(f.URL != "", rule.URL)),
	)
}

func replaceLinks(ctx context.Context, appID int64, serviceIDs []int64) error {
	existing, err := model.Query[models.AppService]().WhereEq("app_id", appID).Get(ctx)
	if err != nil {
		return err
	}
	for i := range existing {
		if err := model.Delete(ctx, &existing[i]); err != nil {
			return err
		}
	}

	for position, serviceID := range serviceIDs {
		if _, err := model.Find[models.Service](ctx, serviceID); err != nil {
			continue
		}
		link := models.AppService{AppID: appID, ServiceID: serviceID, Position: int64(position)}
		if err := model.Create(ctx, &link); err != nil {
			return err
		}
	}

	return nil
}

func Create(r *web.Request) *web.Response {
	form, err := r.Validate[appForm]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := model.Query[models.App]().WhereEq("name", form.Name).First(r); err == nil {
		return web.Abortf(http.StatusConflict, "app name already taken")
	} else if !errors.Is(err, sql.ErrNoRows) {
		return web.Fail(err)
	}

	icon := form.Icon
	if icon == "" {
		icon = "box"
	}
	app := models.App{
		Name:        form.Name,
		Description: form.Description,
		Icon:        icon,
		URL:         form.URL,
	}
	if err := model.Create(r, &app); err != nil {
		return web.Fail(err)
	}

	if err := replaceLinks(r, app.ID, form.ServiceIDs); err != nil {
		return web.Fail(err)
	}

	actions.Log(r, models.CurrentUsername(r), "app.create", app.Name, strconv.Itoa(len(form.ServiceIDs))+" services", r.IP())

	return web.JSON(map[string]any{"id": app.ID})
}

type appPatchForm struct {
	Name        *string  `json:"name"`
	Description *string  `json:"description"`
	Icon        *string  `json:"icon"`
	URL         *string  `json:"url"`
	ServiceIDs  *[]int64 `json:"service_ids"`
}

func (f *appPatchForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(80)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.Icon, rule.Max(40)),
		rule.Field(&f.URL, rule.Max(300), rule.When(f.URL != nil && *f.URL != "", rule.URL)),
	)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abortf(http.StatusNotFound, "app not found")
	}
	app, found, err := findApp(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "app not found")
	}

	form, err := r.Validate[appPatchForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Name != nil {
		app.Name = *form.Name
	}
	if form.Description != nil {
		app.Description = *form.Description
	}
	if form.Icon != nil {
		app.Icon = *form.Icon
	}
	if form.URL != nil {
		app.URL = *form.URL
	}

	if err := model.Save(r, &app); err != nil {
		return web.Fail(err)
	}

	if form.ServiceIDs != nil {
		if err := replaceLinks(r, app.ID, *form.ServiceIDs); err != nil {
			return web.Fail(err)
		}
	}

	actions.Log(r, models.CurrentUsername(r), "app.update", app.Name, "", r.IP())

	return web.JSON(map[string]any{"ok": true})
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abortf(http.StatusNotFound, "app not found")
	}
	app, found, err := findApp(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "app not found")
	}

	if err := model.Delete(r, &app); err != nil {
		return web.Fail(err)
	}

	actions.Log(r, models.CurrentUsername(r), "app.delete", app.Name, "", r.IP())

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

type actionResult struct {
	Service string `json:"service"`
	OK      bool   `json:"ok"`
	Output  string `json:"output"`
}

func RunAction(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abortf(http.StatusNotFound, "app not found")
	}

	form, err := r.Validate[actionForm]()
	if err != nil {
		return web.Fail(err)
	}

	app, found, err := findApp(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "app not found")
	}

	links, err := model.Query[models.AppService]().WhereEq("app_id", app.ID).OrderBy("position").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var ordered []models.Service
	for _, link := range links {
		if service, err := model.Find[models.Service](r, link.ServiceID); err == nil {
			ordered = append(ordered, service)
		}
	}
	if form.Action == "stop" {
		for i, j := 0, len(ordered)-1; i < j; i, j = i+1, j-1 {
			ordered[i], ordered[j] = ordered[j], ordered[i]
		}
	}

	results := make([]actionResult, 0, len(ordered))
	hostSeen := map[int64]bool{}
	var hostIDs []int64
	for _, service := range ordered {
		result, err := actions.ActOnService(r, services.From(r).SSH, service, form.Action)
		if err != nil {
			results = append(results, actionResult{Service: service.Name, OK: false, Output: err.Error()})
		} else {
			results = append(results, actionResult{
				Service: service.Name,
				OK:      result.OK,
				Output:  truncate(result.Output, 400),
			})
		}
		if !hostSeen[service.HostID] {
			hostSeen[service.HostID] = true
			hostIDs = append(hostIDs, service.HostID)
		}
	}

	parts := make([]string, 0, len(results))
	allOK := true
	for _, result := range results {
		status := "ok"
		if !result.OK {
			status = "fail"
			allOK = false
		}
		parts = append(parts, result.Service+":"+status)
	}
	actions.Log(r, models.CurrentUsername(r), "app."+form.Action, app.Name, strings.Join(parts, ", "), r.IP())

	r.Background(func(ctx context.Context) error {
		for _, hostID := range hostIDs {
			if host, err := model.Find[models.Host](ctx, hostID); err == nil {
				services.From(ctx).Engine.CollectHost(ctx, host)
			}
		}
		return nil
	})

	return web.JSON(map[string]any{"ok": allOK, "results": results})
}

func truncate(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}

	return string(runes[:maxRunes])
}
