package models

import "time"

type Service struct {
	ID          int64     `json:"id"`
	HostID      int64     `json:"host_id"`
	Manager     string    `json:"manager"`
	Name        string    `json:"name"`
	DisplayName *string   `json:"display_name"`
	Grp         string    `json:"grp" db:",default"`
	Hidden      bool      `json:"hidden" db:",default"`
	Pinned      bool      `json:"pinned" db:",default"`
	Notes       string    `json:"notes" db:",default"`
	State       string    `json:"state" db:",default"`
	SubState    string    `json:"sub_state" db:",default"`
	Enabled     *bool     `json:"enabled"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
