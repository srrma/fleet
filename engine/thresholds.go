package engine

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strings"

	"app/alerts"
	"app/models"
)

func (e *Engine) evaluateThresholds(ctx context.Context, host *models.Host, sample models.HostSample) {
	rules, err := alerts.ThresholdRules(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "loading threshold rules", "error", err)
		return
	}
	if len(rules) == 0 {
		return
	}

	values := map[string]float64{
		"cpu_pct":  sample.CPUPct,
		"mem_pct":  pct(sample.MemUsed, sample.MemTotal),
		"disk_pct": pct(sample.DiskUsed, sample.DiskTotal),
	}
	metricNames := map[string]string{"cpu_pct": "CPU", "mem_pct": "Memory", "disk_pct": "Disk"}

	for _, rule := range rules {
		value, ok := values[rule.Metric]
		if !ok {
			continue
		}

		breached := (rule.Op == ">" && value > rule.Threshold) ||
			(rule.Op == "<" && value < rule.Threshold) ||
			(rule.Op == "==" && math.Round(value) == rule.Threshold)
		if !breached {
			continue
		}

		fire, err := alerts.ShouldFire(ctx, rule, host.ID)
		if err != nil {
			slog.ErrorContext(ctx, "checking threshold cooldown", "rule", rule.ID, "error", err)
			continue
		}
		if !fire {
			continue
		}

		metricName := metricNames[rule.Metric]
		if metricName == "" {
			metricName = rule.Metric
		}
		title := fmt.Sprintf("\U0001F7E0 %s %s %.1f%%", host.Name, metricName, value)
		lines := []string{fmt.Sprintf("Value: %.1f%% (threshold %s %s%%)", value, rule.Op, formatThreshold(rule.Threshold))}
		if e.dashboardURL != "" {
			lines = append(lines, "Dashboard: "+e.dashboardURL)
		}
		lines = append(lines, "Action: SSH in and investigate (free space / top processes).")
		message := strings.Join(lines, "\n")

		e.dispatchAlert(ctx, title, message, &rule.ID)

		if err := alerts.RecordThreshold(ctx, rule, host.ID, title+"\n"+message, true, ""); err != nil {
			slog.ErrorContext(ctx, "recording threshold alert", "rule", rule.ID, "error", err)
		}
	}
}

func pct(used, total int64) float64 {
	if total <= 0 {
		return 0
	}

	return float64(used) / float64(total) * 100
}

func formatThreshold(v float64) string {
	if v == math.Trunc(v) {
		return fmt.Sprintf("%d", int64(v))
	}

	return fmt.Sprintf("%v", v)
}
