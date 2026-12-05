package actions

import (
	"context"
	"log/slog"

	"go.laravel.com/model"

	"app/models"
)

// Record appends one entry to the audit log fleet-hub keeps for sign-in,
// settings, and destructive actions.
func Record(ctx context.Context, user, action, target, detail, ip string) error {
	entry := models.Audit{
		User:   user,
		Action: action,
		Target: target,
		Detail: detail,
		IP:     ip,
	}

	return model.Create(ctx, &entry)
}

// Log records an audit entry, logging instead of failing when the write
// itself fails: audit is secondary to the action it describes...
func Log(ctx context.Context, user, action, target, detail, ip string) {
	if err := Record(ctx, user, action, target, detail, ip); err != nil {
		slog.ErrorContext(ctx, "recording audit entry", "action", action, "error", err)
	}
}
