package engine

import (
	"context"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/collector"
	"app/events"
	"app/models"
)

type cpuCounters struct {
	total int64
	idle  int64
}

// Engine runs the fleet-hub background loops: periodic host collection and
// due checks. A single Tick calls RunDue every second and the engine itself
// decides what is due from its settings.
type Engine struct {
	pool            *collector.Pool
	hub             *events.Hub
	sampleInterval  time.Duration
	checkTick       time.Duration
	retentionDays   int
	dashboardURL    string
	collecting      atomic.Bool
	checking        atomic.Bool
	mu              sync.Mutex
	prevCPU         map[int64]cpuCounters
	failStreak      map[int64]int
	lastDownAlert   map[string]int64
	suppressedAlert map[string]bool
	lastCollect     time.Time
	lastCheck       time.Time
	lastPrune       time.Time
}

func New(pool *collector.Pool, hub *events.Hub, sampleInterval, checkTick time.Duration, retentionDays int, dashboardURL string) *Engine {
	return &Engine{
		pool:            pool,
		hub:             hub,
		sampleInterval:  sampleInterval,
		checkTick:       checkTick,
		retentionDays:   retentionDays,
		dashboardURL:    dashboardURL,
		prevCPU:         map[int64]cpuCounters{},
		failStreak:      map[int64]int{},
		lastDownAlert:   map[string]int64{},
		suppressedAlert: map[string]bool{},
	}
}

func (e *Engine) Status() (collecting, checking bool) {
	return e.collecting.Load(), e.checking.Load()
}

// RunDue runs whichever loops are due at the context's current time.
func (e *Engine) RunDue(ctx context.Context) error {
	now := date.Now(ctx)

	e.mu.Lock()
	collectDue := e.lastCollect.IsZero() || !now.Before(e.lastCollect.Add(e.sampleInterval))
	if collectDue {
		e.lastCollect = now
	}
	checkDue := e.lastCheck.IsZero() || !now.Before(e.lastCheck.Add(e.checkTick))
	if checkDue {
		e.lastCheck = now
	}
	pruneDue := e.lastPrune.IsZero() || now.Sub(e.lastPrune) >= time.Hour
	if pruneDue {
		e.lastPrune = now
	}
	e.mu.Unlock()

	if collectDue {
		if err := e.CollectAll(ctx); err != nil {
			return err
		}
	}
	if checkDue {
		if err := e.RunDueChecks(ctx); err != nil {
			return err
		}
	}
	if pruneDue {
		if err := e.Prune(ctx); err != nil {
			return err
		}
	}

	return nil
}

func (e *Engine) CollectAll(ctx context.Context) error {
	if !e.collecting.CompareAndSwap(false, true) {
		return nil
	}
	defer e.collecting.Store(false)

	hosts, err := model.Query[models.Host]().WhereEq("enabled", true).Get(ctx)
	if err != nil {
		return err
	}

	// Sequential, like fleet-hub: SSH collection is quick on a small fleet
	// and one writer at a time keeps SQLite lock-free...
	for _, host := range hosts {
		e.CollectHost(ctx, host)
	}

	return nil
}

// CollectHost collects one host, recording the outcome on its row either way.
func (e *Engine) CollectHost(ctx context.Context, host models.Host) {
	snap, err := collector.Collect(ctx, e.pool, host)
	if err != nil {
		e.recordError(ctx, host, err)
		return
	}

	sample := e.computeSample(host.ID, snap)
	if err := model.Create(ctx, &sample); err != nil {
		e.recordError(ctx, host, err)
		return
	}

	host.OS = metaString(snap.Meta, "os")
	host.Kernel = metaString(snap.Meta, "kernel")
	host.Virt = metaString(snap.Meta, "virt")
	host.CPUModel = metaString(snap.Meta, "cpu_model")
	host.Cores = metaIntPositive(snap.Meta, "cores")
	host.MemTotal = metaIntPositive(snap.Meta, "mem_total")
	host.UptimeS = metaIntPositive(snap.Meta, "uptime")
	if sample.DiskTotal > 0 {
		v := sample.DiskTotal
		host.DiskTotal = &v
	}
	if snap.Meta["manager"] == "systemd" {
		host.Manager = "systemd"
	} else {
		host.Manager = "supervisor"
	}
	okAt := time.Unix(snap.TS, 0).UTC()
	host.LastOkAt = &okAt
	host.LastError = nil

	if err := model.Save(ctx, &host); err != nil {
		e.recordError(ctx, host, err)
		return
	}

	if err := e.syncServices(ctx, &host, snap); err != nil {
		e.recordError(ctx, host, err)
		return
	}

	e.hub.Broadcast("host", map[string]any{
		"hostId": host.ID,
		"sample": sample,
		"ts":     snap.TS,
	})

	e.evaluateThresholds(ctx, &host, sample)
}

func (e *Engine) recordError(ctx context.Context, host models.Host, err error) {
	message := truncateRunes(err.Error(), 400)
	host.LastError = &message
	if saveErr := model.Save(ctx, &host); saveErr != nil {
		slog.ErrorContext(ctx, "recording host collection error", "host", host.Name, "error", saveErr)
	}

	e.hub.Broadcast("host", map[string]any{
		"hostId": host.ID,
		"error":  message,
		"ts":     date.Now(ctx).Unix(),
	})
}

func (e *Engine) computeSample(hostID int64, snap collector.Snapshot) models.HostSample {
	total := parseInt(snap.Meta["cpu_total"])
	idle := parseInt(snap.Meta["cpu_idle"])

	e.mu.Lock()
	prev, seen := e.prevCPU[hostID]
	e.prevCPU[hostID] = cpuCounters{total: total, idle: idle}
	e.mu.Unlock()

	cpuPct := 0.0
	if seen && total > prev.total {
		dt := float64(total - prev.total)
		di := float64(maxInt64(0, idle-prev.idle))
		cpuPct = math.Max(0, math.Min(100, (dt-di)/dt*100))
		cpuPct = math.Round(cpuPct*10) / 10
	}

	memTotal := parseInt(snap.Meta["mem_total"])
	memAvail := parseInt(snap.Meta["mem_avail"])
	swapTotal := parseInt(snap.Meta["swap_total"])
	swapFree := parseInt(snap.Meta["swap_free"])
	disk := collector.PrimaryDisk(snap)

	return models.HostSample{
		HostID:    hostID,
		TS:        snap.TS,
		CPUPct:    cpuPct,
		Load1:     parseFloat(snap.Meta["load1"]),
		Load5:     parseFloat(snap.Meta["load5"]),
		Load15:    parseFloat(snap.Meta["load15"]),
		MemUsed:   maxInt64(0, memTotal-memAvail),
		MemTotal:  memTotal,
		SwapUsed:  maxInt64(0, swapTotal-swapFree),
		SwapTotal: swapTotal,
		DiskUsed:  disk.Used,
		DiskTotal: disk.Total,
		NetRx:     parseInt(snap.Meta["net_rx"]),
		NetTx:     parseInt(snap.Meta["net_tx"]),
		UptimeS:   parseInt(snap.Meta["uptime"]),
	}
}

// Prune deletes samples older than the configured retention.
func (e *Engine) Prune(ctx context.Context) error {
	days := e.retentionDays
	if days < 1 {
		days = 14
	}
	cutoff := date.Now(ctx).AddDate(0, 0, -days).Unix()

	for _, table := range []string{"host_samples", "service_samples", "check_samples", "alert_events"} {
		if _, err := db.Table(table).WhereLt("ts", cutoff).Delete(ctx); err != nil {
			return err
		}
	}

	return nil
}

func metaString(meta map[string]string, key string) *string {
	v, ok := meta[key]
	if !ok {
		return nil
	}

	return &v
}

func metaIntPositive(meta map[string]string, key string) *int64 {
	n := parseInt(meta[key])
	if n <= 0 {
		return nil
	}

	return &n
}

func parseInt(s string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}

	return n
}

func parseFloat(s string) float64 {
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0
	}

	return f
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}

	return b
}

func truncateRunes(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}

	return string(runes[:maxRunes])
}
