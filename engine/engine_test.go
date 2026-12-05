package engine

import (
	"testing"
	"time"

	"app/collector"
	"app/events"
)

func TestComputeSampleCPUFromCounterDelta(t *testing.T) {
	e := New(nil, events.NewHub(), time.Second, time.Second, 14, "")
	base := collector.Snapshot{
		TS: 100,
		Meta: map[string]string{
			"cpu_total": "1000", "cpu_idle": "900",
			"mem_total": "1000", "mem_avail": "400",
			"swap_total": "100", "swap_free": "25",
			"load1": "0.5", "net_rx": "111", "net_tx": "222", "uptime": "60",
		},
		Disks: []collector.Disk{{Mount: "/", Total: 1000, Used: 250, Avail: 750}},
	}

	first := e.computeSample(9, base)
	if first.CPUPct != 0 {
		t.Errorf("first CPUPct = %v, want 0 with no previous counters", first.CPUPct)
	}
	if first.MemUsed != 600 || first.SwapUsed != 75 || first.DiskUsed != 250 || first.NetRx != 111 {
		t.Errorf("first sample = %+v", first)
	}

	secondSnap := base
	secondSnap.TS = 110
	secondSnap.Meta = cloneMeta(base.Meta)
	secondSnap.Meta["cpu_total"] = "1200"
	secondSnap.Meta["cpu_idle"] = "1000"
	second := e.computeSample(9, secondSnap)
	if second.CPUPct != 50 {
		t.Errorf("second CPUPct = %v, want 50", second.CPUPct)
	}

	// Counter regression (host rebooted) reports 0, never negative.
	thirdSnap := secondSnap
	thirdSnap.Meta = cloneMeta(secondSnap.Meta)
	thirdSnap.Meta["cpu_total"] = "100"
	thirdSnap.Meta["cpu_idle"] = "50"
	if third := e.computeSample(9, thirdSnap); third.CPUPct != 0 {
		t.Errorf("third CPUPct = %v, want 0 after regression", third.CPUPct)
	}

	// Other hosts keep independent counters.
	if other := e.computeSample(10, base); other.CPUPct != 0 {
		t.Errorf("other host CPUPct = %v, want 0", other.CPUPct)
	}
}

func cloneMeta(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func TestStateMappings(t *testing.T) {
	systemd := map[string]string{
		"active": "running", "failed": "failed", "activating": "starting",
		"deactivating": "stopping", "inactive": "stopped", "whatever": "unknown",
	}
	for in, want := range systemd {
		if got := stateOfSystemd(in); got != want {
			t.Errorf("stateOfSystemd(%q) = %q, want %q", in, got, want)
		}
	}

	supervisor := map[string]string{
		"RUNNING": "running", "STARTING": "starting", "STOPPED": "stopped",
		"FATAL": "failed", "BACKOFF": "failed", "EXITED": "failed", "UNKNOWN": "unknown",
	}
	for in, want := range supervisor {
		if got := stateOfSupervisor(in); got != want {
			t.Errorf("stateOfSupervisor(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEnabledOf(t *testing.T) {
	if v := enabledOf("enabled"); v == nil || !*v {
		t.Errorf("enabledOf(enabled) = %v, want true", v)
	}
	if v := enabledOf("masked"); v == nil || *v {
		t.Errorf("enabledOf(masked) = %v, want false", v)
	}
	if v := enabledOf("static"); v != nil {
		t.Errorf("enabledOf(static) = %v, want nil", *v)
	}
}

func TestIsPlumbing(t *testing.T) {
	if !isPlumbing("systemd-journald.service") {
		t.Error("systemd-journald.service should be plumbing")
	}
	if !isPlumbing("dbus.service") {
		t.Error("dbus.service should be plumbing")
	}
	if isPlumbing("caddy.service") {
		t.Error("caddy.service should not be plumbing")
	}
	if isPlumbing("my-cron-thing.service") {
		t.Error("my-cron-thing.service should not be plumbing")
	}
}
