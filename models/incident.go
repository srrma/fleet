package models

import "time"

type Incident struct {
	ID         int64      `json:"id"`
	CheckID    *int64     `json:"check_id"`
	ServiceID  *int64     `json:"service_id"`
	Kind       string     `json:"kind"`
	Cause      string     `json:"cause" db:",default"`
	StartedAt  time.Time  `json:"started_at"`
	ResolvedAt *time.Time `json:"resolved_at"`
	State      string     `json:"state" db:",default"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
