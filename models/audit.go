package models

import "time"

type Audit struct {
	ID        int64     `json:"id"`
	User      string    `json:"user"`
	Action    string    `json:"action"`
	Target    string    `json:"target" db:",default"`
	Detail    string    `json:"detail" db:",default"`
	IP        string    `json:"ip" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
