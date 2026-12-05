package hosts

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/collector"
	"app/handlers/format"
	"app/models"
	"app/services"
)

func findHost(ctx context.Context, id int64) (models.Host, bool, error) {
	host, err := model.Find[models.Host](ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Host{}, false, nil
	}

	return host, err == nil, err
}

func pathID(r *web.Request) (int64, bool) {
	id, err := r.PathInt("id")
	return id, err == nil
}

func collectInBackground(r *web.Request, host models.Host) {
	r.Background(func(ctx context.Context) error {
		services.From(ctx).Engine.CollectHost(ctx, host)
		return nil
	})
}

func Index(r *web.Request) *web.Response {
	views, err := format.Hosts(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"hosts": views})
}

func Overview(r *web.Request) *web.Response {
	view, err := format.Overview(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(view)
}

func Show(r *web.Request) *web.Response {
	id, ok := pathID(r)
	if !ok {
		return web.Abortf(http.StatusNotFound, "host not found")
	}
	host, found, err := findHost(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "host not found")
	}

	hostView, err := format.Host(r, host)
	if err != nil {
		return web.Fail(err)
	}

	all, err := format.Services(r, host.ID)
	if err != nil {
		return web.Fail(err)
	}
	visible := make([]format.ServiceView, 0, len(all))
	for _, s := range all {
		if !s.Hidden {
			visible = append(visible, s)
		}
	}

	return web.JSON(map[string]any{"host": hostView, "services": visible})
}

type hostForm struct {
	Name     string  `json:"name"`
	Address  string  `json:"address"`
	Port     *int64  `json:"port"`
	Username string  `json:"username"`
	KeyPath  *string `json:"key_path"`
	Tags     string  `json:"tags"`
	Notes    string  `json:"notes"`
	Enabled  *bool   `json:"enabled"`
}

func (f *hostForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(64), rule.Regex(`(?i)^[a-z0-9][a-z0-9-]*$`)),
		rule.Field(&f.Address, rule.Required, rule.Max(255)),
		rule.Field(&f.Port, rule.Integer, rule.Min(1), rule.Max(65535)),
		rule.Field(&f.Username, rule.Required, rule.Max(64)),
		rule.Field(&f.KeyPath, rule.Max(512)),
		rule.Field(&f.Tags, rule.Max(200)),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

func enabledOrTrue(v *bool) bool {
	return v == nil || *v
}

func Create(r *web.Request) *web.Response {
	form, err := r.Validate[hostForm]()
	if err != nil {
		return web.Fail(err)
	}

	existing, err := model.Query[models.Host]().WhereEq("name", form.Name).First(r)
	if err == nil {
		_ = existing
		return web.Abortf(http.StatusConflict, "host name already taken")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return web.Fail(err)
	}

	port := int64(22)
	if form.Port != nil {
		port = *form.Port
	}
	host := models.Host{
		Name:     form.Name,
		Address:  form.Address,
		Port:     port,
		Username: form.Username,
		KeyPath:  form.KeyPath,
		Tags:     form.Tags,
		Notes:    form.Notes,
		Enabled:  enabledOrTrue(form.Enabled),
		Manager:  "systemd",
	}
	if err := model.Create(r, &host); err != nil {
		return web.Fail(err)
	}

	actions.Log(r, models.CurrentUsername(r), "host.add", host.Name, host.Address, r.IP())
	collectInBackground(r, host)

	return web.JSON(map[string]any{"id": host.ID})
}

type hostPatchForm struct {
	Name     *string `json:"name"`
	Address  *string `json:"address"`
	Port     *int64  `json:"port"`
	Username *string `json:"username"`
	KeyPath  *string `json:"key_path"`
	Tags     *string `json:"tags"`
	Notes    *string `json:"notes"`
	Enabled  *bool   `json:"enabled"`
}

func (f *hostPatchForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(64), rule.Regex(`(?i)^[a-z0-9][a-z0-9-]*$`)),
		rule.Field(&f.Address, rule.Max(255)),
		rule.Field(&f.Port, rule.Integer, rule.Min(1), rule.Max(65535)),
		rule.Field(&f.Username, rule.Max(64)),
		rule.Field(&f.KeyPath, rule.Max(512)),
		rule.Field(&f.Tags, rule.Max(200)),
		rule.Field(&f.Notes, rule.Max(2000)),
	)
}

func Update(r *web.Request) *web.Response {
	id, ok := pathID(r)
	if !ok {
		return web.Abortf(http.StatusNotFound, "host not found")
	}
	host, found, err := findHost(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "host not found")
	}

	form, err := r.Validate[hostPatchForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Name != nil {
		host.Name = *form.Name
	}
	if form.Address != nil {
		host.Address = *form.Address
	}
	if form.Port != nil {
		host.Port = *form.Port
	}
	if form.Username != nil {
		host.Username = *form.Username
	}
	if form.KeyPath != nil {
		host.KeyPath = form.KeyPath
	}
	if form.Tags != nil {
		host.Tags = *form.Tags
	}
	if form.Notes != nil {
		host.Notes = *form.Notes
	}
	if form.Enabled != nil {
		host.Enabled = *form.Enabled
	}

	if err := model.Save(r, &host); err != nil {
		return web.Fail(err)
	}

	actions.Log(r, models.CurrentUsername(r), "host.update", host.Name, "host settings changed", r.IP())
	collectInBackground(r, host)

	return web.JSON(map[string]any{"ok": true})
}

func Destroy(r *web.Request) *web.Response {
	id, ok := pathID(r)
	if !ok {
		return web.Abortf(http.StatusNotFound, "host not found")
	}
	host, found, err := findHost(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "host not found")
	}

	if err := model.Delete(r, &host); err != nil {
		return web.Fail(err)
	}

	services.From(r).SSH.Invalidate(host.ID)
	actions.Log(r, models.CurrentUsername(r), "host.delete", host.Name, "", r.IP())

	return web.JSON(map[string]any{"ok": true})
}

func Collect(r *web.Request) *web.Response {
	id, ok := pathID(r)
	if !ok {
		return web.JSON(map[string]any{"host": nil})
	}
	host, found, err := findHost(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.JSON(map[string]any{"host": nil})
	}

	services.From(r).Engine.CollectHost(r, host)

	updated, found, err := findHost(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.JSON(map[string]any{"host": nil})
	}

	view, err := format.Host(r, updated)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"host": view})
}

type testResponse struct {
	OK     bool   `json:"ok"`
	Output string `json:"output"`
}

func Test(r *web.Request) *web.Response {
	id, ok := pathID(r)
	if !ok {
		return web.Abortf(http.StatusNotFound, "host not found")
	}
	host, found, err := findHost(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "host not found")
	}

	result, err := services.From(r).SSH.Exec(r, collector.EndpointFor(&host), "uname -srm; whoami; hostname", collector.ExecOptions{Timeout: 10 * time.Second})
	if err != nil {
		return web.Abortf(http.StatusBadGateway, "%v", err)
	}

	return web.JSON(testResponse{
		OK:     result.ExitCode == 0,
		Output: strings.TrimSpace(result.Stdout + result.Stderr),
	})
}

type samplesQuery struct {
	Hours  int64 `json:"hours"`
	Points int64 `json:"points"`
}

type sampleBucket struct {
	Bucket    int64   `json:"bucket"`
	CPUPct    float64 `json:"cpu_pct"`
	CPUMax    float64 `json:"cpu_max"`
	Load1     float64 `json:"load1"`
	MemUsed   float64 `json:"mem_used"`
	MemTotal  int64   `json:"mem_total"`
	DiskUsed  float64 `json:"disk_used"`
	DiskTotal int64   `json:"disk_total"`
	NetRx     int64   `json:"net_rx"`
	NetTx     int64   `json:"net_tx"`
	TS        int64   `json:"ts"`
}

func Samples(r *web.Request) *web.Response {
	id, ok := pathID(r)
	if !ok {
		return web.Abortf(http.StatusNotFound, "host not found")
	}

	query, err := r.Query[samplesQuery]()
	if err != nil {
		return web.Fail(err)
	}
	hours := clampInt(query.Hours, 1, 720, 24)
	points := clampInt(query.Points, 30, 720, 180)
	bucket := int64(math.Max(60, math.Round(float64(hours*3600)/float64(points))))
	since := date.Now(r).Unix() - hours*3600

	rows, err := model.Query[models.HostSample]().
		WhereEq("host_id", id).
		Where("ts", ">=", since).
		OrderBy("ts").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	type accumulator struct {
		view  sampleBucket
		count int64
	}
	byBucket := map[int64]*accumulator{}
	order := []int64{}
	for _, row := range rows {
		b := (row.TS / bucket) * bucket
		acc, exists := byBucket[b]
		if !exists {
			acc = &accumulator{view: sampleBucket{Bucket: b, TS: row.TS}}
			byBucket[b] = acc
			order = append(order, b)
		}
		acc.count++
		acc.view.CPUPct += row.CPUPct
		if row.CPUPct > acc.view.CPUMax {
			acc.view.CPUMax = row.CPUPct
		}
		acc.view.Load1 += row.Load1
		acc.view.MemUsed += float64(row.MemUsed)
		if row.MemTotal > acc.view.MemTotal {
			acc.view.MemTotal = row.MemTotal
		}
		acc.view.DiskUsed += float64(row.DiskUsed)
		if row.DiskTotal > acc.view.DiskTotal {
			acc.view.DiskTotal = row.DiskTotal
		}
		if row.NetRx > acc.view.NetRx {
			acc.view.NetRx = row.NetRx
		}
		if row.NetTx > acc.view.NetTx {
			acc.view.NetTx = row.NetTx
		}
		if row.TS < acc.view.TS {
			acc.view.TS = row.TS
		}
	}

	buckets := make([]sampleBucket, 0, len(order))
	for _, b := range order {
		acc := byBucket[b]
		acc.view.CPUPct /= float64(acc.count)
		acc.view.Load1 /= float64(acc.count)
		acc.view.MemUsed /= float64(acc.count)
		acc.view.DiskUsed /= float64(acc.count)
		buckets = append(buckets, acc.view)
	}
	sort.Slice(buckets, func(i, j int) bool { return buckets[i].Bucket < buckets[j].Bucket })

	return web.JSON(map[string]any{"samples": buckets, "bucket": bucket})
}

type logsQuery struct {
	Unit  string `json:"unit"`
	Lines int64  `json:"lines"`
}

type logsResponse struct {
	Lines  []string `json:"lines"`
	Stderr string   `json:"stderr"`
	Code   int      `json:"code"`
}

func Logs(r *web.Request) *web.Response {
	id, ok := pathID(r)
	if !ok {
		return web.Abortf(http.StatusNotFound, "host not found")
	}

	query, err := r.Query[logsQuery]()
	if err != nil {
		return web.Fail(err)
	}
	if query.Unit == "" {
		return web.Abortf(http.StatusBadRequest, "unit required")
	}

	service, err := model.Query[models.Service]().
		WhereEq("host_id", id).
		WhereEq("name", query.Unit).
		First(r)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return web.Abortf(http.StatusNotFound, "service not found")
		}
		return web.Fail(err)
	}

	host, found, err := findHost(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if !found {
		return web.Abortf(http.StatusNotFound, "host not found")
	}

	count := clampInt(query.Lines, 20, 2000, 200)
	var command string
	if service.Manager == "systemd" {
		quoted := collector.ShellQuote(service.Name)
		command = "sudo -n journalctl -u " + quoted + " -n " + strconv.FormatInt(count, 10) + " --no-pager -o short-iso 2>&1 || journalctl -u " + quoted + " -n " + strconv.FormatInt(count, 10) + " --no-pager -o short-iso 2>&1"
	} else {
		command = "supervisorctl tail -" + strconv.FormatInt(count, 10) + " " + collector.ShellQuote(service.Name) + " 2>&1 || supervisorctl tail " + collector.ShellQuote(service.Name) + " 2>&1"
	}

	result, err := services.From(r).SSH.Exec(r, collector.EndpointFor(&host), command, collector.ExecOptions{Timeout: 15 * time.Second})
	if err != nil {
		return web.Abortf(http.StatusBadGateway, "%v", err)
	}

	parts := strings.Split(result.Stdout, "\n")
	lines := make([]string, 0, len(parts))
	for i, line := range parts {
		if line == "" && i == len(parts)-1 {
			continue
		}
		lines = append(lines, line)
	}

	return web.JSON(logsResponse{Lines: lines, Stderr: result.Stderr, Code: result.ExitCode})
}

func clampInt(v, lo, hi, fallback int64) int64 {
	if v == 0 {
		v = fallback
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}

	return v
}
