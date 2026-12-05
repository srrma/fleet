package engine

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/checks"
	"app/models"
)

// failThreshold is fleet-hub's flap damping: only consecutive failures at
// or past this count open an incident.
const failThreshold = 3

func (e *Engine) RunDueChecks(ctx context.Context) error {
	if !e.checking.CompareAndSwap(false, true) {
		return nil
	}
	defer e.checking.Store(false)

	now := date.Now(ctx)
	all, err := model.Query[models.Check]().WhereEq("enabled", true).Get(ctx)
	if err != nil {
		return err
	}

	for i := range all {
		check := &all[i]
		if check.LastRunAt != nil && now.Before(check.LastRunAt.Add(time.Duration(check.IntervalS)*time.Second)) {
			continue
		}

		result := checks.Run(ctx, *check, e.pool)
		if err := e.recordCheckResult(ctx, check, result); err != nil {
			return err
		}
	}

	return nil
}

// RunCheckNow runs one check immediately, for the manual-run endpoint.
func (e *Engine) RunCheckNow(ctx context.Context, id int64) (checks.Result, bool, error) {
	check, err := model.Query[models.Check]().WhereEq("id", id).First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return checks.Result{}, false, nil
		}
		return checks.Result{}, false, err
	}

	result := checks.Run(ctx, check, e.pool)
	if err := e.recordCheckResult(ctx, &check, result); err != nil {
		return result, true, err
	}

	return result, true, nil
}

func (e *Engine) recordCheckResult(ctx context.Context, check *models.Check, result checks.Result) error {
	now := date.Now(ctx)
	detail := result.Detail
	sample := models.CheckSample{
		CheckID:   check.ID,
		TS:        now.Unix(),
		OK:        result.OK,
		LatencyMS: result.LatencyMS,
		Detail:    &detail,
	}
	if err := model.Create(ctx, &sample); err != nil {
		return err
	}

	check.LastRunAt = &now
	ok := result.OK
	check.LastOK = &ok
	check.LastLatencyMS = result.LatencyMS
	detailCopy := result.Detail
	check.LastDetail = &detailCopy
	if err := model.Save(ctx, check); err != nil {
		return err
	}

	if result.OK {
		e.mu.Lock()
		delete(e.failStreak, check.ID)
		e.mu.Unlock()

		if _, err := e.resolveIncidents(ctx, &check.ID, nil); err != nil {
			return err
		}
	} else {
		e.mu.Lock()
		e.failStreak[check.ID]++
		streak := e.failStreak[check.ID]
		e.mu.Unlock()

		if streak >= failThreshold {
			if _, err := e.openIncident(ctx, incidentInput{
				checkID: &check.ID,
				kind:    "check",
				cause:   fmt.Sprintf("%s: %s", check.Name, result.Detail),
			}); err != nil {
				return err
			}
		}
	}

	e.hub.Broadcast("check", map[string]any{
		"id":        check.ID,
		"name":      check.Name,
		"ok":        result.OK,
		"latencyMs": result.LatencyMS,
		"detail":    result.Detail,
		"ts":        now.Unix(),
	})

	return nil
}
