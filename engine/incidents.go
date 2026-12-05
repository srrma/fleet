package engine

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/alerts"
	"app/models"
)

type incidentInput struct {
	checkID   *int64
	serviceID *int64
	kind      string
	cause     string
}

func (e *Engine) openIncident(ctx context.Context, input incidentInput) (int64, error) {
	query := model.Query[models.Incident]().WhereEq("state", "open").WhereEq("kind", input.kind)
	if input.checkID != nil {
		query = query.WhereEq("check_id", *input.checkID)
	} else if input.serviceID != nil {
		query = query.WhereEq("service_id", *input.serviceID)
	}

	existing, err := query.First(ctx)
	if err == nil {
		return existing.ID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}

	incident := models.Incident{
		CheckID:   input.checkID,
		ServiceID: input.serviceID,
		Kind:      input.kind,
		Cause:     input.cause,
		StartedAt: date.Now(ctx),
		State:     "open",
	}
	if err := model.Create(ctx, &incident); err != nil {
		return 0, err
	}

	e.hub.Broadcast("incident", incident)
	e.alertIncidentOpen(ctx, &incident)

	return incident.ID, nil
}

func (e *Engine) resolveIncidents(ctx context.Context, checkID, serviceID *int64) ([]int64, error) {
	query := model.Query[models.Incident]().WhereEq("state", "open")
	if checkID != nil {
		query = query.WhereEq("check_id", *checkID)
	} else if serviceID != nil {
		query = query.WhereEq("service_id", *serviceID)
	}

	rows, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, 0, len(rows))
	for i := range rows {
		now := date.Now(ctx)
		rows[i].State = "resolved"
		rows[i].ResolvedAt = &now
		if err := model.Save(ctx, &rows[i]); err != nil {
			return ids, err
		}

		e.hub.Broadcast("incident", rows[i])
		e.alertIncidentResolved(ctx, &rows[i])
		ids = append(ids, rows[i].ID)
	}

	return ids, nil
}

const alertCooldownS = 30 * 60

func (e *Engine) dispatchAlert(ctx context.Context, title, message string, ruleID *int64) {
	count, err := alerts.Dispatch(ctx, title, message, ruleID)
	if err != nil {
		slog.ErrorContext(ctx, "dispatching alert", "title", title, "error", err)
		return
	}
	if count > 0 {
		e.hub.Broadcast("alert", map[string]any{
			"title":    title,
			"message":  message,
			"channels": count,
		})
	}
}

func (e *Engine) alertIncidentOpen(ctx context.Context, incident *models.Incident) {
	name := e.incidentName(ctx, incident)
	check := e.incidentCheck(ctx, incident)

	detail := incident.Cause
	if check != nil {
		detail = stripPrefix(detail, name+": ")
	}

	var lines []string
	if check != nil && check.Target != "" {
		lines = append(lines, "Target: "+check.Target)
	}
	lines = append(lines,
		"Cause: "+detail,
		"Since: "+fmtClock(date.Now(ctx)),
	)
	if e.dashboardURL != "" {
		lines = append(lines, "Dashboard: "+e.dashboardURL)
	}
	lines = append(lines, "Action: "+actionFor(check, incident.Kind))

	now := date.Now(ctx).Unix()
	key := alertKey(incident)
	e.mu.Lock()
	if now-e.lastDownAlert[key] < alertCooldownS {
		e.suppressedAlert[key] = true
		e.mu.Unlock()
		return
	}
	e.lastDownAlert[key] = now
	e.mu.Unlock()

	e.dispatchAlert(ctx, "🔴 "+name+" is down", strings.Join(lines, "\n"), nil)
}

func (e *Engine) alertIncidentResolved(ctx context.Context, incident *models.Incident) {
	key := alertKey(incident)

	e.mu.Lock()
	if e.suppressedAlert[key] {
		delete(e.suppressedAlert, key)
		e.mu.Unlock()
		return
	}
	e.mu.Unlock()

	name := e.incidentName(ctx, incident)
	now := date.Now(ctx)
	lines := []string{
		fmt.Sprintf("Down for: %s (since %s)", fmtDuration(maxInt64(0, now.Unix()-incident.StartedAt.Unix())), fmtClock(incident.StartedAt)),
		"Was: " + stripPrefix(incident.Cause, name+": "),
		"No action needed.",
	}

	e.dispatchAlert(ctx, "✅ "+name+" recovered", strings.Join(lines, "\n"), nil)
}

func alertKey(incident *models.Incident) string {
	id := incident.ID
	if incident.CheckID != nil {
		id = *incident.CheckID
	} else if incident.ServiceID != nil {
		id = *incident.ServiceID
	}

	return fmt.Sprintf("%s:%d", incident.Kind, id)
}

func (e *Engine) incidentName(ctx context.Context, incident *models.Incident) string {
	if incident.CheckID != nil {
		if check, err := model.Find[models.Check](ctx, *incident.CheckID); err == nil {
			return check.Name
		}
		return incident.Cause
	}
	if incident.ServiceID != nil {
		service, err := model.Find[models.Service](ctx, *incident.ServiceID)
		if err != nil {
			return incident.Cause
		}
		if host, err := model.Find[models.Host](ctx, service.HostID); err == nil {
			return host.Name + " · " + service.Name
		}
		return service.Name
	}

	return incident.Cause
}

func (e *Engine) incidentCheck(ctx context.Context, incident *models.Incident) *models.Check {
	if incident.CheckID == nil {
		return nil
	}
	check, err := model.Find[models.Check](ctx, *incident.CheckID)
	if err != nil {
		return nil
	}

	return &check
}

func actionFor(check *models.Check, kind string) string {
	if kind == "service" {
		return "SSH in and restart the service, or check its logs."
	}
	if check != nil && strings.Contains(check.Type, "http") {
		return "Open the dashboard, then SSH in and check the service (systemctl status / docker ps)."
	}
	if check != nil && strings.Contains(check.Type, "tcp") {
		return "Host unreachable over the tailnet — check tailnet status and the provider panel. If the host is retired, disable this check."
	}

	return "Open the dashboard for details."
}

func stripPrefix(s, prefix string) string {
	return strings.TrimPrefix(s, prefix)
}

func fmtClock(t time.Time) string {
	return t.UTC().Format("15:04") + " UTC"
}

func fmtDuration(secs int64) string {
	if secs < 60 {
		return fmt.Sprintf("%ds", secs)
	}
	m := secs / 60
	if m < 60 {
		return fmt.Sprintf("%dm", m)
	}

	return fmt.Sprintf("%dh %dm", m/60, m%60)
}
