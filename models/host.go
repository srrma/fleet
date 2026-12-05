package models

import "time"

type Host struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Address   string     `json:"address"`
	Port      int64      `json:"port" db:",default"`
	Username  string     `json:"username"`
	KeyPath   *string    `json:"key_path"`
	Tags      string     `json:"tags" db:",default"`
	Notes     string     `json:"notes" db:",default"`
	Enabled   bool       `json:"enabled" db:",default"`
	OS        *string    `json:"os"`
	Kernel    *string    `json:"kernel"`
	Virt      *string    `json:"virt"`
	CPUModel  *string    `json:"cpu_model"`
	Cores     *int64     `json:"cores"`
	MemTotal  *int64     `json:"mem_total"`
	DiskTotal *int64     `json:"disk_total"`
	UptimeS   *int64     `json:"uptime_s"`
	Manager   string     `json:"manager" db:",default"`
	LastOkAt  *time.Time `json:"last_ok_at"`
	LastError *string    `json:"last_error"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
