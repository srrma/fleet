package format

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

func unix(t time.Time) int64 {
	return t.Unix()
}

func unixPtr(t *time.Time) *int64 {
	if t == nil {
		return nil
	}

	v := t.Unix()
	return &v
}

func pct(used, total int64) float64 {
	if total <= 0 {
		return 0
	}
	v := float64(used) / float64(total) * 100
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}

	return v
}

// --- hosts ---

type SampleView struct {
	TS        int64   `json:"ts"`
	CPUPct    float64 `json:"cpu_pct"`
	Load1     float64 `json:"load1"`
	Load5     float64 `json:"load5"`
	Load15    float64 `json:"load15"`
	MemPct    float64 `json:"mem_pct"`
	MemUsed   int64   `json:"mem_used"`
	MemTotal  int64   `json:"mem_total"`
	SwapUsed  int64   `json:"swap_used"`
	SwapTotal int64   `json:"swap_total"`
	DiskPct   float64 `json:"disk_pct"`
	DiskUsed  int64   `json:"disk_used"`
	DiskTotal int64   `json:"disk_total"`
	NetRx     int64   `json:"net_rx"`
	NetTx     int64   `json:"net_tx"`
	UptimeS   int64   `json:"uptime_s"`
}

func sampleView(s models.HostSample) SampleView {
	return SampleView{
		TS: s.TS, CPUPct: s.CPUPct, Load1: s.Load1, Load5: s.Load5, Load15: s.Load15,
		MemPct: pct(s.MemUsed, s.MemTotal), MemUsed: s.MemUsed, MemTotal: s.MemTotal,
		SwapUsed: s.SwapUsed, SwapTotal: s.SwapTotal,
		DiskPct: pct(s.DiskUsed, s.DiskTotal), DiskUsed: s.DiskUsed, DiskTotal: s.DiskTotal,
		NetRx: s.NetRx, NetTx: s.NetTx, UptimeS: s.UptimeS,
	}
}

type HostView struct {
	ID        int64       `json:"id"`
	Name      string      `json:"name"`
	Address   string      `json:"address"`
	Port      int64       `json:"port"`
	Username  string      `json:"username"`
	Tags      []string    `json:"tags"`
	Notes     string      `json:"notes"`
	Enabled   bool        `json:"enabled"`
	Manager   string      `json:"manager"`
	OS        *string     `json:"os"`
	Kernel    *string     `json:"kernel"`
	Virt      *string     `json:"virt"`
	CPUModel  *string     `json:"cpu_model"`
	Cores     *int64      `json:"cores"`
	MemTotal  *int64      `json:"mem_total"`
	DiskTotal *int64      `json:"disk_total"`
	UptimeS   *int64      `json:"uptime_s"`
	LastOkAt  *int64      `json:"last_ok_at"`
	LastError *string     `json:"last_error"`
	Status    string      `json:"status"`
	Spark     []float64   `json:"spark"`
	Sample    *SampleView `json:"sample"`
}

func hostStatus(ctx context.Context, host models.Host) string {
	if host.LastOkAt == nil {
		if host.LastError != nil && *host.LastError != "" {
			return "down"
		}
		return "unknown"
	}

	threshold := int64(45)
	if svc := services.From(ctx); svc != nil {
		if seconds := int64((svc.Fleet.SampleInterval * 3) / time.Second); seconds > threshold {
			threshold = seconds
		}
	}
	if date.Now(ctx).Unix()-host.LastOkAt.Unix() <= threshold {
		return "up"
	}

	return "down"
}

func Host(ctx context.Context, host models.Host) (HostView, error) {
	latest, err := model.Query[models.HostSample]().
		WhereEq("host_id", host.ID).
		Latest("ts").
		First(ctx)
	var sample *SampleView
	if err == nil {
		v := sampleView(latest)
		sample = &v
	} else if !errors.Is(err, sql.ErrNoRows) {
		return HostView{}, err
	}

	recent, err := model.Query[models.HostSample]().
		WhereEq("host_id", host.ID).
		Latest("ts").
		Limit(36).
		Get(ctx)
	if err != nil {
		return HostView{}, err
	}
	spark := make([]float64, 0, len(recent))
	for i := len(recent) - 1; i >= 0; i-- {
		spark = append(spark, recent[i].CPUPct)
	}

	tags := []string{}
	if host.Tags != "" {
		for _, tag := range strings.Split(host.Tags, ",") {
			if trimmed := strings.TrimSpace(tag); trimmed != "" {
				tags = append(tags, trimmed)
			}
		}
	}

	return HostView{
		ID: host.ID, Name: host.Name, Address: host.Address, Port: host.Port,
		Username: host.Username, Tags: tags, Notes: host.Notes, Enabled: host.Enabled,
		Manager: host.Manager, OS: host.OS, Kernel: host.Kernel, Virt: host.Virt,
		CPUModel: host.CPUModel, Cores: host.Cores, MemTotal: host.MemTotal,
		DiskTotal: host.DiskTotal, UptimeS: host.UptimeS,
		LastOkAt: unixPtr(host.LastOkAt), LastError: host.LastError,
		Status: hostStatus(ctx, host), Spark: spark, Sample: sample,
	}, nil
}

func Hosts(ctx context.Context) ([]HostView, error) {
	rows, err := model.Query[models.Host]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	views := make([]HostView, 0, len(rows))
	for _, row := range rows {
		view, err := Host(ctx, row)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}

	return views, nil
}

// --- services ---

type ServiceView struct {
	ID          int64   `json:"id"`
	HostID      int64   `json:"host_id"`
	HostName    string  `json:"host_name"`
	Manager     string  `json:"manager"`
	Name        string  `json:"name"`
	DisplayName *string `json:"display_name"`
	Label       string  `json:"label"`
	Grp         string  `json:"grp"`
	Hidden      bool    `json:"hidden"`
	Pinned      bool    `json:"pinned"`
	Notes       string  `json:"notes"`
	State       string  `json:"state"`
	SubState    string  `json:"sub_state"`
	Enabled     *bool   `json:"enabled"`
	UpdatedAt   int64   `json:"updated_at"`
}

func serviceLabel(s models.Service) string {
	if s.DisplayName != nil && *s.DisplayName != "" {
		return *s.DisplayName
	}

	return strings.TrimSuffix(s.Name, ".service")
}

func Service(ctx context.Context, s models.Service) (ServiceView, error) {
	hostName := ""
	if host, err := model.Find[models.Host](ctx, s.HostID); err == nil {
		hostName = host.Name
	}

	return ServiceView{
		ID: s.ID, HostID: s.HostID, HostName: hostName, Manager: s.Manager,
		Name: s.Name, DisplayName: s.DisplayName, Label: serviceLabel(s),
		Grp: s.Grp, Hidden: s.Hidden, Pinned: s.Pinned, Notes: s.Notes,
		State: s.State, SubState: s.SubState, Enabled: s.Enabled,
		UpdatedAt: unix(s.UpdatedAt),
	}, nil
}

func Services(ctx context.Context, hostID int64) ([]ServiceView, error) {
	query := model.Query[models.Service]()
	if hostID != 0 {
		query = query.WhereEq("host_id", hostID)
	}
	rows, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}

	hosts, err := model.Query[models.Host]().Get(ctx)
	if err != nil {
		return nil, err
	}
	hostNames := map[int64]string{}
	for _, h := range hosts {
		hostNames[h.ID] = h.Name
	}

	sort.Slice(rows, func(i, j int) bool {
		if hostNames[rows[i].HostID] != hostNames[rows[j].HostID] {
			return hostNames[rows[i].HostID] < hostNames[rows[j].HostID]
		}
		if rows[i].Pinned != rows[j].Pinned {
			return rows[i].Pinned
		}
		return rows[i].Name < rows[j].Name
	})

	views := make([]ServiceView, 0, len(rows))
	for _, row := range rows {
		views = append(views, ServiceView{
			ID: row.ID, HostID: row.HostID, HostName: hostNames[row.HostID],
			Manager: row.Manager, Name: row.Name, DisplayName: row.DisplayName,
			Label: serviceLabel(row), Grp: row.Grp, Hidden: row.Hidden,
			Pinned: row.Pinned, Notes: row.Notes, State: row.State,
			SubState: row.SubState, Enabled: row.Enabled,
			UpdatedAt: unix(row.UpdatedAt),
		})
	}

	return views, nil
}

// --- apps ---

type AppServiceView struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Label    string `json:"label"`
	State    string `json:"state"`
	HostName string `json:"host_name"`
	Manager  string `json:"manager"`
	Position int64  `json:"position"`
}

type AppView struct {
	ID          int64            `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Icon        string           `json:"icon"`
	URL         string           `json:"url"`
	CreatedAt   int64            `json:"created_at"`
	Services    []AppServiceView `json:"services"`
	State       string           `json:"state"`
}

func App(ctx context.Context, app models.App) (AppView, error) {
	links, err := model.Query[models.AppService]().WhereEq("app_id", app.ID).OrderBy("position").Get(ctx)
	if err != nil {
		return AppView{}, err
	}

	services := make([]AppServiceView, 0, len(links))
	for _, link := range links {
		svc, err := model.Find[models.Service](ctx, link.ServiceID)
		if err != nil {
			continue
		}
		hostName := ""
		if host, err := model.Find[models.Host](ctx, svc.HostID); err == nil {
			hostName = host.Name
		}
		services = append(services, AppServiceView{
			ID: svc.ID, Name: svc.Name, Label: serviceLabel(svc),
			State: svc.State, HostName: hostName, Manager: svc.Manager,
			Position: link.Position,
		})
	}

	// Links arrive ordered by position; the sort must be stable for ties.
	sort.SliceStable(services, func(i, j int) bool {
		if services[i].Position != services[j].Position {
			return services[i].Position < services[j].Position
		}
		return services[i].Name < services[j].Name
	})

	state := "empty"
	if len(services) > 0 {
		state = "stopped"
		anyRunning, anyFailed, allRunning := false, false, true
		for _, s := range services {
			if s.State == "failed" {
				anyFailed = true
			}
			if s.State == "running" {
				anyRunning = true
			} else {
				allRunning = false
			}
		}
		switch {
		case anyFailed:
			state = "failed"
		case allRunning:
			state = "running"
		case anyRunning:
			state = "partial"
		}
	}

	return AppView{
		ID: app.ID, Name: app.Name, Description: app.Description,
		Icon: app.Icon, URL: app.URL, CreatedAt: unix(app.CreatedAt),
		Services: services, State: state,
	}, nil
}

func Apps(ctx context.Context) ([]AppView, error) {
	rows, err := model.Query[models.App]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	views := make([]AppView, 0, len(rows))
	for _, row := range rows {
		view, err := App(ctx, row)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}

	return views, nil
}

// --- checks ---

type Heartbeat struct {
	OK int   `json:"ok"`
	TS int64 `json:"ts"`
}

type CheckView struct {
	ID            int64       `json:"id"`
	Name          string      `json:"name"`
	HostID        *int64      `json:"host_id"`
	HostName      *string     `json:"host_name"`
	Type          string      `json:"type"`
	Target        string      `json:"target"`
	Method        string      `json:"method"`
	ExpectStatus  string      `json:"expect_status"`
	ExpectBody    string      `json:"expect_body"`
	IntervalS     int64       `json:"interval_s"`
	TimeoutS      int64       `json:"timeout_s"`
	Enabled       bool        `json:"enabled"`
	Grp           string      `json:"grp"`
	LastRunAt     *int64      `json:"last_run_at"`
	LastOK        *bool       `json:"last_ok"`
	LastLatencyMS *float64    `json:"last_latency_ms"`
	LastDetail    *string     `json:"last_detail"`
	Uptime        *float64    `json:"uptime"`
	Heartbeats    []Heartbeat `json:"heartbeats"`
}

func Check(ctx context.Context, check models.Check) (CheckView, error) {
	var hostName *string
	if check.HostID != nil {
		if host, err := model.Find[models.Host](ctx, *check.HostID); err == nil {
			hostName = &host.Name
		}
	}

	since := date.Now(ctx).Unix() - 86400
	recent, err := model.Query[models.CheckSample]().
		WhereEq("check_id", check.ID).
		WhereGt("ts", since).
		Get(ctx)
	if err != nil {
		return CheckView{}, err
	}
	var uptime *float64
	if len(recent) > 0 {
		okCount := 0
		for _, s := range recent {
			if s.OK {
				okCount++
			}
		}
		v := float64(okCount) / float64(len(recent)) * 100
		uptime = &v
	}

	latest, err := model.Query[models.CheckSample]().
		WhereEq("check_id", check.ID).
		Latest("ts").
		Limit(40).
		Get(ctx)
	if err != nil {
		return CheckView{}, err
	}
	heartbeats := make([]Heartbeat, 0, len(latest))
	for i := len(latest) - 1; i >= 0; i-- {
		okInt := 0
		if latest[i].OK {
			okInt = 1
		}
		heartbeats = append(heartbeats, Heartbeat{OK: okInt, TS: latest[i].TS})
	}

	return CheckView{
		ID: check.ID, Name: check.Name, HostID: check.HostID, HostName: hostName,
		Type: check.Type, Target: check.Target, Method: check.Method,
		ExpectStatus: check.ExpectStatus, ExpectBody: check.ExpectBody,
		IntervalS: check.IntervalS, TimeoutS: check.TimeoutS,
		Enabled: check.Enabled, Grp: check.Grp,
		LastRunAt: unixPtr(check.LastRunAt), LastOK: check.LastOK,
		LastLatencyMS: check.LastLatencyMS, LastDetail: check.LastDetail,
		Uptime: uptime, Heartbeats: heartbeats,
	}, nil
}

func Checks(ctx context.Context) ([]CheckView, error) {
	rows, err := model.Query[models.Check]().OrderBy("name").Get(ctx)
	if err != nil {
		return nil, err
	}

	views := make([]CheckView, 0, len(rows))
	for _, row := range rows {
		view, err := Check(ctx, row)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}

	return views, nil
}

// --- incidents ---

type IncidentView struct {
	ID          int64   `json:"id"`
	CheckID     *int64  `json:"check_id"`
	ServiceID   *int64  `json:"service_id"`
	Kind        string  `json:"kind"`
	Cause       string  `json:"cause"`
	StartedAt   int64   `json:"started_at"`
	ResolvedAt  *int64  `json:"resolved_at"`
	State       string  `json:"state"`
	CheckName   *string `json:"check_name"`
	ServiceName *string `json:"service_name"`
	HostName    *string `json:"host_name"`
}

func Incident(ctx context.Context, incident models.Incident) IncidentView {
	view := IncidentView{
		ID: incident.ID, CheckID: incident.CheckID, ServiceID: incident.ServiceID,
		Kind: incident.Kind, Cause: incident.Cause,
		StartedAt: unix(incident.StartedAt), ResolvedAt: unixPtr(incident.ResolvedAt),
		State: incident.State,
	}
	if incident.CheckID != nil {
		if check, err := model.Find[models.Check](ctx, *incident.CheckID); err == nil {
			view.CheckName = &check.Name
		}
	}
	if incident.ServiceID != nil {
		if service, err := model.Find[models.Service](ctx, *incident.ServiceID); err == nil {
			view.ServiceName = &service.Name
			if host, err := model.Find[models.Host](ctx, service.HostID); err == nil {
				view.HostName = &host.Name
			}
		}
	}

	return view
}

func Incidents(ctx context.Context, state string, limit int) ([]IncidentView, error) {
	query := model.Query[models.Incident]()
	if state != "all" {
		query = query.WhereEq("state", state)
	}
	rows, err := query.Latest("started_at").Limit(limit).Get(ctx)
	if err != nil {
		return nil, err
	}

	views := make([]IncidentView, 0, len(rows))
	for _, row := range rows {
		views = append(views, Incident(ctx, row))
	}

	return views, nil
}

// --- audit ---

type AuditView struct {
	ID     int64  `json:"id"`
	TS     int64  `json:"ts"`
	User   string `json:"user"`
	Action string `json:"action"`
	Target string `json:"target"`
	Detail string `json:"detail"`
	IP     string `json:"ip"`
}

func Audit(ctx context.Context, limit int) ([]AuditView, error) {
	rows, err := model.Query[models.Audit]().Latest("created_at").Limit(limit).Get(ctx)
	if err != nil {
		return nil, err
	}

	views := make([]AuditView, 0, len(rows))
	for _, row := range rows {
		views = append(views, AuditView{
			ID: row.ID, TS: unix(row.CreatedAt), User: row.User,
			Action: row.Action, Target: row.Target, Detail: row.Detail, IP: row.IP,
		})
	}

	return views, nil
}
