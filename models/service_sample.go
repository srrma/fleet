package models

type ServiceSample struct {
	ID        int64  `json:"id"`
	ServiceID int64  `json:"service_id"`
	TS        int64  `json:"ts"`
	State     string `json:"state"`
}
