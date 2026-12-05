package engine

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/collector"
	"app/models"
)

type serviceEntry struct {
	manager string
	name    string
	state   string
	sub     string
	enabled *bool
}

func stateOfSystemd(active string) string {
	switch active {
	case "active":
		return "running"
	case "failed":
		return "failed"
	case "activating":
		return "starting"
	case "deactivating":
		return "stopping"
	case "inactive":
		return "stopped"
	default:
		return "unknown"
	}
}

func stateOfSupervisor(state string) string {
	switch strings.ToUpper(state) {
	case "RUNNING":
		return "running"
	case "STARTING":
		return "starting"
	case "STOPPING":
		return "stopping"
	case "STOPPED":
		return "stopped"
	case "FATAL", "BACKOFF", "EXITED":
		return "failed"
	default:
		return "unknown"
	}
}

func enabledOf(state string) *bool {
	switch state {
	case "enabled":
		v := true
		return &v
	case "disabled", "masked":
		v := false
		return &v
	default:
		return nil
	}
}

// Ported verbatim from fleet-hub's plumbing filter...
var plumbingPattern = regexp.MustCompile(`^(systemd-|dbus|getty@|serial-getty@|user@|cron\.service$|rsyslog\.service$|polkit|udisks2|upower|apparmor|unattended-upgrades|apt-daily|apt-news|man-db|e2scrub|snapd|multipathd|irqbalance|chrony|qemu-guest-agent|console-setup|keyboard-setup|dpkg-db-backup|motd-news|update-notifier|packagekit|fwupd|thermald|power-profiles-daemon|switcheroo|ModemManager|wpa_supplicant|bluetooth|avahi-daemon|colord|cups|gdm|lightdm|sddm|cloud-init|ua-timer|ua-reboot|networkd-dispatcher|open-vm-tools|oracle-cloud-agent|walinuxagent|google-guest-agent)`)

func isPlumbing(name string) bool {
	return plumbingPattern.MatchString(strings.TrimSuffix(name, ".service"))
}

func serviceKey(manager, name string) string {
	return manager + "\x00" + name
}

// syncServices upserts the units a snapshot observed, records a sample on
// every state change, and deletes services that vanished from the host.
func (e *Engine) syncServices(ctx context.Context, host *models.Host, snap collector.Snapshot) error {
	var entries []serviceEntry
	if snap.Meta["manager"] == "systemd" {
		for _, unit := range snap.Units {
			entries = append(entries, serviceEntry{
				manager: "systemd",
				name:    unit.Name,
				state:   stateOfSystemd(unit.Active),
				sub:     unit.Sub,
				enabled: enabledOf(unit.Enabled),
			})
		}
	}
	for _, sup := range snap.Supers {
		enabled := true
		entries = append(entries, serviceEntry{
			manager: "supervisor",
			name:    sup.Name,
			state:   stateOfSupervisor(sup.State),
			sub:     sup.State,
			enabled: &enabled,
		})
	}

	existing, err := model.Query[models.Service]().WhereEq("host_id", host.ID).Get(ctx)
	if err != nil {
		return err
	}
	byKey := make(map[string]*models.Service, len(existing))
	for i := range existing {
		byKey[serviceKey(existing[i].Manager, existing[i].Name)] = &existing[i]
	}

	seen := map[string]bool{}
	for _, entry := range entries {
		key := serviceKey(entry.manager, entry.name)
		seen[key] = true

		row, found := byKey[key]
		beforeState := ""
		if found {
			beforeState = row.State
			row.State = entry.state
			row.SubState = entry.sub
			if entry.enabled != nil {
				row.Enabled = entry.enabled
			}
			if err := model.Save(ctx, row); err != nil {
				return err
			}
		} else {
			row = &models.Service{
				HostID:   host.ID,
				Manager:  entry.manager,
				Name:     entry.name,
				State:    entry.state,
				SubState: entry.sub,
				Enabled:  entry.enabled,
				Hidden:   isPlumbing(entry.name),
			}
			if err := model.Create(ctx, row); err != nil {
				return err
			}
			byKey[key] = row
		}

		if beforeState != entry.state {
			sample := models.ServiceSample{
				ServiceID: row.ID,
				TS:        date.Now(ctx).Unix(),
				State:     entry.state,
			}
			if err := model.Create(ctx, &sample); err != nil {
				return err
			}

			e.hub.Broadcast("service", map[string]any{
				"hostId":  host.ID,
				"id":      row.ID,
				"name":    row.Name,
				"manager": row.Manager,
				"state":   row.State,
			})

			if entry.state == "failed" && beforeState != "failed" {
				cause := entry.sub
				if cause == "" {
					cause = "failed"
				}
				if _, err := e.openIncident(ctx, incidentInput{
					serviceID: &row.ID,
					kind:      "service",
					cause:     fmt.Sprintf("%s entered %s", entry.name, cause),
				}); err != nil {
					return err
				}
			} else if beforeState == "failed" && (entry.state == "running" || entry.state == "stopped") {
				if _, err := e.resolveIncidents(ctx, nil, &row.ID); err != nil {
					return err
				}
			}
		}
	}

	for i := range existing {
		row := &existing[i]
		if !seen[serviceKey(row.Manager, row.Name)] {
			if err := model.Delete(ctx, row); err != nil {
				return err
			}
		}
	}

	return nil
}
