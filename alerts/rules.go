package alerts

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

var thresholdMetrics = []string{"cpu_pct", "mem_pct", "disk_pct"}

func ThresholdRules(ctx context.Context) ([]models.AlertRule, error) {
	return model.Query[models.AlertRule]().
		WhereEq("enabled", true).
		WhereIn("metric", thresholdMetrics).
		Get(ctx)
}

func ShouldFire(ctx context.Context, rule models.AlertRule, hostID int64) (bool, error) {
	event, err := model.Query[models.AlertEvent]().
		WhereEq("rule_id", rule.ID).
		WhereEq("subject", fmt.Sprintf("host:%d", hostID)).
		Latest("ts").
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return true, nil
		}
		return false, err
	}

	return date.Now(ctx).Unix()-event.TS >= rule.CooldownS, nil
}

func RecordThreshold(ctx context.Context, rule models.AlertRule, hostID int64, message string, ok bool, errText string) error {
	event := models.AlertEvent{
		RuleID:  &rule.ID,
		Subject: fmt.Sprintf("host:%d", hostID),
		Message: message,
		TS:      date.Now(ctx).Unix(),
		OK:      ok,
	}
	if errText != "" {
		event.Error = &errText
	}

	return model.Create(ctx, &event)
}
