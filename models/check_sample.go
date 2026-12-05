package models

type CheckSample struct {
	ID        int64    `json:"id"`
	CheckID   int64    `json:"check_id"`
	TS        int64    `json:"ts"`
	OK        bool     `json:"ok"`
	LatencyMS *float64 `json:"latency_ms"`
	Detail    *string  `json:"detail"`
}
