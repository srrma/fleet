package models

import "time"

type App struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description" db:",default"`
	Icon        string    `json:"icon" db:",default"`
	URL         string    `json:"url" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
