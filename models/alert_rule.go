package models

import "time"

type AlertRule struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Metric     string    `json:"metric"`
	Op         string    `json:"op" db:",default"`
	Threshold  float64   `json:"threshold"`
	ChannelIDs string    `json:"channel_ids" db:",default"`
	Enabled    bool      `json:"enabled" db:",default"`
	CooldownS  int64     `json:"cooldown_s" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
