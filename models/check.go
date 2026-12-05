package models

import "time"

type Check struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	HostID        *int64     `json:"host_id"`
	Type          string     `json:"type"`
	Target        string     `json:"target"`
	Method        string     `json:"method" db:",default"`
	ExpectStatus  string     `json:"expect_status" db:",default"`
	ExpectBody    string     `json:"expect_body" db:",default"`
	IntervalS     int64      `json:"interval_s" db:",default"`
	TimeoutS      int64      `json:"timeout_s" db:",default"`
	Enabled       bool       `json:"enabled" db:",default"`
	Grp           string     `json:"grp" db:",default"`
	LastRunAt     *time.Time `json:"last_run_at"`
	LastOK        *bool      `json:"last_ok"`
	LastLatencyMS *float64   `json:"last_latency_ms"`
	LastDetail    *string    `json:"last_detail"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
