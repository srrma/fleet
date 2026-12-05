package actions

import (
	"context"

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
