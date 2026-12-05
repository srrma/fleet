package models

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"go.laravel.com/model"
)

type Setting struct {
	ID        int64     `json:"id"`
	Key       string    `json:"key"`
	Value     string    `json:"value" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func SettingValue(ctx context.Context, key, fallback string) string {
	row, err := model.Query[Setting]().WhereEq("key", key).First(ctx)
	if err != nil {
		return fallback
	}

	return row.Value
}

func SetSetting(ctx context.Context, key, value string) error {
	row, err := model.Query[Setting]().WhereEq("key", key).First(ctx)
	if err == nil {
		row.Value = value
		return model.Save(ctx, &row)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	row = Setting{Key: key, Value: value}
	return model.Create(ctx, &row)
}

// RetentionDays resolves the stored retention override, if any.
func RetentionDays(ctx context.Context, fallback int) int {
	raw := SettingValue(ctx, "retention_days", "")
	days, err := strconv.Atoi(raw)
	if err != nil || days < 1 {
		return fallback
	}

	return days
}
