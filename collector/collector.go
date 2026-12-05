package collector

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "embed"

	"go.laravel.com/date"

	"app/models"
)

//go:embed collect.sh
var script string

// Script returns the read-only remote collector, run over SSH as `bash -s`.
func Script() string {
	return script
}

type Disk struct {
	Mount string `json:"mount"`
	Total int64  `json:"total"`
	Used  int64  `json:"used"`
	Avail int64  `json:"avail"`
}

type Unit struct {
	Name    string `json:"name"`
	Active  string `json:"active"`
	Sub     string `json:"sub"`
	Enabled string `json:"enabled"`
}

type Super struct {
	Name  string `json:"name"`
	State string `json:"state"`
	PID   *int64 `json:"pid"`
}

type Snapshot struct {
	TS     int64             `json:"ts"`
	Meta   map[string]string `json:"meta"`
	Disks  []Disk            `json:"disks"`
	Units  []Unit            `json:"units"`
	Supers []Super           `json:"supers"`
}

type unitState struct {
	active string
	sub    string
}

// ParseSnapshot parses the tab-separated lines collect.sh emits. fallbackTS
// supplies the timestamp when the remote output carries no meta ts line.
func ParseSnapshot(raw string, fallbackTS int64) Snapshot {
	snap := Snapshot{
		Meta:   map[string]string{},
		Disks:  []Disk{},
		Units:  []Unit{},
		Supers: []Super{},
	}
	active := map[string]unitState{}
	enabled := map[string]string{}

	for _, line := range strings.Split(raw, "\n") {
		if line == "" {
			continue
		}
		parts := strings.Split(strings.TrimSuffix(line, "\r"), "\t")
		switch parts[0] {
		case "meta":
			if len(parts) > 1 && parts[1] != "" {
				snap.Meta[parts[1]] = valueAt(parts, 2)
			}
		case "disk":
			total := parseInt(valueAt(parts, 2))
			if total > 0 {
				snap.Disks = append(snap.Disks, Disk{
					Mount: valueAt(parts, 1),
					Total: total,
					Used:  parseInt(valueAt(parts, 3)),
					Avail: parseInt(valueAt(parts, 4)),
				})
			}
		case "unitfile":
			if len(parts) > 1 && parts[1] != "" {
				enabled[parts[1]] = valueOr(parts, 2, "unknown")
			}
		case "unit":
			if len(parts) > 1 && parts[1] != "" {
				active[parts[1]] = unitState{
					active: valueOr(parts, 2, "unknown"),
					sub:    valueAt(parts, 3),
				}
			}
		case "super":
			if len(parts) > 1 && parts[1] != "" {
				snap.Supers = append(snap.Supers, Super{
					Name:  parts[1],
					State: valueOr(parts, 2, "UNKNOWN"),
					PID:   parsePID(valueAt(parts, 3)),
				})
			}
		}
	}

	names := make([]string, 0, len(active))
	for name := range active {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		st := active[name]
		unitEnabled, ok := enabled[name]
		if !ok {
			unitEnabled = "unknown"
		}
		snap.Units = append(snap.Units, Unit{
			Name:    name,
			Active:  st.active,
			Sub:     st.sub,
			Enabled: unitEnabled,
		})
	}

	if ts, err := strconv.ParseInt(snap.Meta["ts"], 10, 64); err == nil {
		snap.TS = ts
	} else {
		snap.TS = fallbackTS
	}

	return snap
}

// PrimaryDisk returns the root filesystem when present, else the largest.
func PrimaryDisk(snap Snapshot) Disk {
	for _, disk := range snap.Disks {
		if disk.Mount == "/" {
			return disk
		}
	}

	var biggest Disk
	for _, disk := range snap.Disks {
		if disk.Total > biggest.Total {
			biggest = disk
		}
	}

	return biggest
}

// Collect runs the collector script on the host and parses its output.
func Collect(ctx context.Context, pool *Pool, host models.Host) (Snapshot, error) {
	result, err := pool.Exec(ctx, EndpointFor(&host), "bash -s", ExecOptions{
		Timeout: 20 * time.Second,
		Input:   Script(),
	})
	if err != nil {
		return Snapshot{}, err
	}
	if result.ExitCode != 0 {
		message := strings.TrimSpace(result.Stderr)
		if message == "" {
			message = "collector failed"
		}

		return Snapshot{}, errors.New(truncate(message, 400))
	}

	return ParseSnapshot(result.Stdout, date.Now(ctx).Unix()), nil
}

func valueAt(parts []string, i int) string {
	if i >= len(parts) {
		return ""
	}

	return parts[i]
}

func valueOr(parts []string, i int, fallback string) string {
	if i >= len(parts) {
		return fallback
	}

	return parts[i]
}

func parseInt(s string) int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}

	return n
}

func parsePID(s string) *int64 {
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return nil
	}

	return &n
}

func truncate(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}

	return string(runes[:maxRunes])
}
