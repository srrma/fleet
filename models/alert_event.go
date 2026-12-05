package models

type AlertEvent struct {
	ID      int64   `json:"id"`
	RuleID  *int64  `json:"rule_id"`
	Subject string  `json:"subject"`
	Message string  `json:"message" db:",default"`
	TS      int64   `json:"ts"`
	OK      bool    `json:"ok"`
	Error   *string `json:"error"`
}
