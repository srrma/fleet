package alerts

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	appalerts "app/alerts"
	"app/models"
)

func findChannel(ctx context.Context, id int64) (models.AlertChannel, bool, error) {
	channel, err := model.Find[models.AlertChannel](ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.AlertChannel{}, false, nil
	}

	return channel, err == nil, err
}

func Channels(r *web.Request) *web.Response {
	rows, err := model.Query[models.AlertChannel]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"channels": rows})
}

type channelForm struct {
	Name    string         `json:"name"`
	Kind    string         `json:"kind"`
	Config  map[string]any `json:"config"`
	Enabled *bool          `json:"enabled"`
}

func (f *channelForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.Kind, rule.Required, rule.In("webhook", "discord", "ntfy", "slack", "telegram")),
	)
}

func marshalConfig(cfg map[string]any) string {
	if cfg == nil {
		cfg = map[string]any{}
	}
	data, _ := json.Marshal(cfg)

	return string(data)
}

func CreateChannel(r *web.Request) *web.Response {
	form, err := r.Validate[channelForm]()
	if err != nil {
		return web.Fail(err)
	}

	enabled := true
	if form.Enabled != nil {
		enabled = *form.Enabled
	}
	channel := models.AlertChannel{
		Name:    form.Name,
		Kind:    form.Kind,
		Config:  marshalConfig(form.Config),
		Enabled: enabled,
	}
	if err := model.Create(r, &channel); err != nil {
		return web.Fail(err)
	}

	actions.Log(r, models.CurrentUsername(r), "channel.create", channel.Name, channel.Kind, r.IP())

	return web.JSON(map[string]any{"id": channel.ID})
}

type channelPatchForm struct {
	Name    *string        `json:"name"`
	Kind    *string        `json:"kind"`
	Config  map[string]any `json:"config"`
	Enabled *bool          `json:"enabled"`
}

func (f *channelPatchForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(80)),
		rule.Field(&f.Kind, rule.In("webhook", "discord", "ntfy", "slack", "telegram")),
	)
}

func UpdateChannel(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abortf(http.StatusNotFound, "channel not found")
	}
	channel, found, err := findChannel(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "channel not found")
	}

	form, err := r.Validate[channelPatchForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Name != nil {
		channel.Name = *form.Name
	}
	if form.Kind != nil {
		channel.Kind = *form.Kind
	}
	if form.Config != nil {
		channel.Config = marshalConfig(form.Config)
	}
	if form.Enabled != nil {
		channel.Enabled = *form.Enabled
	}

	if err := model.Save(r, &channel); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"ok": true})
}

func DeleteChannel(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.JSON(map[string]any{"ok": true})
	}

	_, _ = model.Query[models.AlertChannel]().WhereEq("id", id).Delete(r)

	return web.JSON(map[string]any{"ok": true})
}

func TestChannel(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abortf(http.StatusNotFound, "channel not found")
	}
	channel, found, err := findChannel(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "channel not found")
	}

	result := appalerts.Send(r, channel, "Fleet test", "This is a test notification from Fleet.")
	event := models.AlertEvent{
		Subject: channel.Name,
		Message: "test notification",
		TS:      date.Now(r).Unix(),
		OK:      result.OK,
	}
	if result.Error != "" {
		event.Error = &result.Error
	}
	if err := model.Create(r, &event); err != nil {
		return web.Fail(err)
	}

	return web.JSON(result)
}

func Rules(r *web.Request) *web.Response {
	rows, err := model.Query[models.AlertRule]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"rules": rows})
}

type ruleForm struct {
	Name       string   `json:"name"`
	Metric     string   `json:"metric"`
	Op         string   `json:"op"`
	Threshold  *float64 `json:"threshold"`
	ChannelIDs string   `json:"channel_ids"`
	CooldownS  *int64   `json:"cooldown_s"`
	Enabled    *bool    `json:"enabled"`
}

func (f *ruleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Metric, rule.Required, rule.In("cpu_pct", "mem_pct", "disk_pct")),
		rule.Field(&f.Op, rule.In(">", "<", "==")),
		rule.Field(&f.Threshold, rule.Required, rule.Numeric, rule.Min(0), rule.Max(100)),
		rule.Field(&f.CooldownS, rule.Integer, rule.Min(60), rule.Max(86400)),
	)
}

func CreateRule(r *web.Request) *web.Response {
	form, err := r.Validate[ruleForm]()
	if err != nil {
		return web.Fail(err)
	}

	op := form.Op
	if op == "" {
		op = ">"
	}
	enabled := true
	if form.Enabled != nil {
		enabled = *form.Enabled
	}
	cooldown := int64(300)
	if form.CooldownS != nil {
		cooldown = *form.CooldownS
	}
	rule := models.AlertRule{
		Name:       form.Name,
		Metric:     form.Metric,
		Op:         op,
		Threshold:  *form.Threshold,
		ChannelIDs: form.ChannelIDs,
		CooldownS:  cooldown,
		Enabled:    enabled,
	}
	if err := model.Create(r, &rule); err != nil {
		return web.Fail(err)
	}

	actions.Log(r, models.CurrentUsername(r), "rule.create", rule.Name, rule.Metric, r.IP())

	return web.JSON(map[string]any{"id": rule.ID})
}

type rulePatchForm struct {
	Name       *string  `json:"name"`
	Metric     *string  `json:"metric"`
	Op         *string  `json:"op"`
	Threshold  *float64 `json:"threshold"`
	ChannelIDs *string  `json:"channel_ids"`
	CooldownS  *int64   `json:"cooldown_s"`
	Enabled    *bool    `json:"enabled"`
}

func (f *rulePatchForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(120)),
		rule.Field(&f.Metric, rule.In("cpu_pct", "mem_pct", "disk_pct")),
		rule.Field(&f.Op, rule.In(">", "<", "==")),
		rule.Field(&f.Threshold, rule.Numeric, rule.Min(0), rule.Max(100)),
		rule.Field(&f.CooldownS, rule.Integer, rule.Min(60), rule.Max(86400)),
	)
}

func findRule(ctx context.Context, id int64) (models.AlertRule, bool, error) {
	rule, err := model.Find[models.AlertRule](ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.AlertRule{}, false, nil
	}

	return rule, err == nil, err
}

func UpdateRule(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abortf(http.StatusNotFound, "rule not found")
	}
	rule, found, err := findRule(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "rule not found")
	}

	form, err := r.Validate[rulePatchForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Name != nil {
		rule.Name = *form.Name
	}
	if form.Metric != nil {
		rule.Metric = *form.Metric
	}
	if form.Op != nil {
		rule.Op = *form.Op
	}
	if form.Threshold != nil {
		rule.Threshold = *form.Threshold
	}
	if form.ChannelIDs != nil {
		rule.ChannelIDs = *form.ChannelIDs
	}
	if form.CooldownS != nil {
		rule.CooldownS = *form.CooldownS
	}
	if form.Enabled != nil {
		rule.Enabled = *form.Enabled
	}

	if err := model.Save(r, &rule); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"ok": true})
}

func DeleteRule(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.JSON(map[string]any{"ok": true})
	}

	_, _ = model.Query[models.AlertRule]().WhereEq("id", id).Delete(r)

	return web.JSON(map[string]any{"ok": true})
}

type eventsQuery struct {
	Limit int64 `json:"limit"`
}

func Events(r *web.Request) *web.Response {
	query, err := r.Query[eventsQuery]()
	if err != nil {
		return web.Fail(err)
	}

	limit := query.Limit
	if limit == 0 {
		limit = 50
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 200 {
		limit = 200
	}

	rows, err := model.Query[models.AlertEvent]().Latest("ts").Limit(int(limit)).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"events": rows})
}

type testAllResult struct {
	Channel string `json:"channel"`
	OK      bool   `json:"ok"`
	Error   string `json:"error,omitempty"`
}

func TestAll(r *web.Request) *web.Response {
	channels, err := model.Query[models.AlertChannel]().WhereEq("enabled", true).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	results := make([]testAllResult, 0, len(channels))
	for _, channel := range channels {
		result := appalerts.Send(r, channel, "Fleet test", "If you can read this, alert delivery works.")
		results = append(results, testAllResult{Channel: channel.Name, OK: result.OK, Error: result.Error})
	}

	return web.JSON(map[string]any{"results": results})
}
