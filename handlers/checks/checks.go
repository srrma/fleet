package checks

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/format"
	"app/models"
	"app/services"
)

func findCheck(ctx context.Context, id int64) (models.Check, bool, error) {
	check, err := model.Find[models.Check](ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Check{}, false, nil
	}

	return check, err == nil, err
}

func Index(r *web.Request) *web.Response {
	views, err := format.Checks(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"checks": views})
}

type checkForm struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Target       string `json:"target"`
	HostID       *int64 `json:"host_id"`
	Method       string `json:"method"`
	ExpectStatus string `json:"expect_status"`
	ExpectBody   string `json:"expect_body"`
	IntervalS    *int64 `json:"interval_s"`
	TimeoutS     *int64 `json:"timeout_s"`
	Grp          string `json:"grp"`
	Enabled      *bool  `json:"enabled"`
}

func (f *checkForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Type, rule.Required, rule.In("http", "tcp", "dns", "cert", "ping")),
		rule.Field(&f.Target, rule.Required, rule.Max(500)),
		rule.Field(&f.Method, rule.In("GET", "HEAD")),
		rule.Field(&f.ExpectStatus, rule.Max(100)),
		rule.Field(&f.ExpectBody, rule.Max(200)),
		rule.Field(&f.IntervalS, rule.Integer, rule.Min(10), rule.Max(3600)),
		rule.Field(&f.TimeoutS, rule.Integer, rule.Min(2), rule.Max(60)),
		rule.Field(&f.Grp, rule.Max(40)),
	)
}

func intOr(v *int64, fallback int64) int64 {
	if v == nil {
		return fallback
	}

	return *v
}

func boolOrTrue(v *bool) bool {
	return v == nil || *v
}

func hostExists(ctx context.Context, hostID *int64) (bool, error) {
	if hostID == nil {
		return true, nil
	}
	_, err := model.Find[models.Host](ctx, *hostID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	return err == nil, err
}

func Create(r *web.Request) *web.Response {
	form, err := r.Validate[checkForm]()
	if err != nil {
		return web.Fail(err)
	}

	exists, err := hostExists(r, form.HostID)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return web.Abortf(http.StatusBadRequest, "host not found")
	}

	method := form.Method
	if method == "" {
		method = "GET"
	}
	grp := form.Grp
	if grp == "" {
		grp = "services"
	}
	check := models.Check{
		Name:         form.Name,
		HostID:       form.HostID,
		Type:         form.Type,
		Target:       form.Target,
		Method:       method,
		ExpectStatus: form.ExpectStatus,
		ExpectBody:   form.ExpectBody,
		IntervalS:    intOr(form.IntervalS, 60),
		TimeoutS:     intOr(form.TimeoutS, 8),
		Enabled:      boolOrTrue(form.Enabled),
		Grp:          grp,
	}
	if err := model.Create(r, &check); err != nil {
		return web.Fail(err)
	}

	actions.Log(r, models.CurrentUsername(r), "check.create", check.Name, check.Type+" "+check.Target, r.IP())

	return web.JSON(map[string]any{"id": check.ID})
}

type checkPatchForm struct {
	Name         *string `json:"name"`
	Type         *string `json:"type"`
	Target       *string `json:"target"`
	HostID       *int64  `json:"host_id"`
	Method       *string `json:"method"`
	ExpectStatus *string `json:"expect_status"`
	ExpectBody   *string `json:"expect_body"`
	IntervalS    *int64  `json:"interval_s"`
	TimeoutS     *int64  `json:"timeout_s"`
	Grp          *string `json:"grp"`
	Enabled      *bool   `json:"enabled"`
}

func (f *checkPatchForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(100)),
		rule.Field(&f.Type, rule.In("http", "tcp", "dns", "cert", "ping")),
		rule.Field(&f.Target, rule.Max(500)),
		rule.Field(&f.Method, rule.In("GET", "HEAD")),
		rule.Field(&f.ExpectStatus, rule.Max(100)),
		rule.Field(&f.ExpectBody, rule.Max(200)),
		rule.Field(&f.IntervalS, rule.Integer, rule.Min(10), rule.Max(3600)),
		rule.Field(&f.TimeoutS, rule.Integer, rule.Min(2), rule.Max(60)),
		rule.Field(&f.Grp, rule.Max(40)),
	)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abortf(http.StatusNotFound, "check not found")
	}
	check, found, err := findCheck(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "check not found")
	}

	form, err := r.Validate[checkPatchForm]()
	if err != nil {
		return web.Fail(err)
	}

	exists, err := hostExists(r, form.HostID)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return web.Abortf(http.StatusBadRequest, "host not found")
	}

	if form.Name != nil {
		check.Name = *form.Name
	}
	if form.Type != nil {
		check.Type = *form.Type
	}
	if form.Target != nil {
		check.Target = *form.Target
	}
	if form.HostID != nil {
		check.HostID = form.HostID
	}
	if form.Method != nil {
		check.Method = *form.Method
	}
	if form.ExpectStatus != nil {
		check.ExpectStatus = *form.ExpectStatus
	}
	if form.ExpectBody != nil {
		check.ExpectBody = *form.ExpectBody
	}
	if form.IntervalS != nil {
		check.IntervalS = *form.IntervalS
	}
	if form.TimeoutS != nil {
		check.TimeoutS = *form.TimeoutS
	}
	if form.Grp != nil {
		check.Grp = *form.Grp
	}
	if form.Enabled != nil {
		check.Enabled = *form.Enabled
	}

	if err := model.Save(r, &check); err != nil {
		return web.Fail(err)
	}

	actions.Log(r, models.CurrentUsername(r), "check.update", check.Name, "", r.IP())

	return web.JSON(map[string]any{"ok": true})
}

func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abortf(http.StatusNotFound, "check not found")
	}
	check, found, err := findCheck(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "check not found")
	}

	if err := model.Delete(r, &check); err != nil {
		return web.Fail(err)
	}

	actions.Log(r, models.CurrentUsername(r), "check.delete", check.Name, "", r.IP())

	return web.JSON(map[string]any{"ok": true})
}

func RunNow(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abortf(http.StatusNotFound, "check not found")
	}

	result, found, err := services.From(r).Engine.RunCheckNow(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "check not found")
	}

	return web.JSON(map[string]any{
		"ok":        result.OK,
		"latencyMs": result.LatencyMS,
		"detail":    result.Detail,
	})
}

type samplesQuery struct {
	Hours int64 `json:"hours"`
}

type sampleView struct {
	TS        int64    `json:"ts"`
	OK        int      `json:"ok"`
	LatencyMS *float64 `json:"latency_ms"`
	Detail    *string  `json:"detail"`
}

func Samples(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abortf(http.StatusNotFound, "check not found")
	}

	query, err := r.Query[samplesQuery]()
	if err != nil {
		return web.Fail(err)
	}
	hours := query.Hours
	if hours == 0 {
		hours = 24
	}
	if hours < 1 {
		hours = 1
	}
	if hours > 720 {
		hours = 720
	}

	since := date.Now(r).Unix() - hours*3600
	rows, err := model.Query[models.CheckSample]().
		WhereEq("check_id", id).
		Where("ts", ">=", since).
		OrderBy("ts").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	samples := make([]sampleView, 0, len(rows))
	for _, row := range rows {
		okInt := 0
		if row.OK {
			okInt = 1
		}
		samples = append(samples, sampleView{TS: row.TS, OK: okInt, LatencyMS: row.LatencyMS, Detail: row.Detail})
	}

	return web.JSON(map[string]any{"samples": samples})
}
