package models

type AppService struct {
	ID        int64 `json:"id"`
	AppID     int64 `json:"app_id"`
	ServiceID int64 `json:"service_id"`
	Position  int64 `json:"position" db:",default"`
}
