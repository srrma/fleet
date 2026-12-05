package models

type HostSample struct {
	ID        int64   `json:"id"`
	HostID    int64   `json:"host_id"`
	TS        int64   `json:"ts"`
	CPUPct    float64 `json:"cpu_pct" db:",default"`
	Load1     float64 `json:"load1" db:",default"`
	Load5     float64 `json:"load5" db:",default"`
	Load15    float64 `json:"load15" db:",default"`
	MemUsed   int64   `json:"mem_used" db:",default"`
	MemTotal  int64   `json:"mem_total" db:",default"`
	SwapUsed  int64   `json:"swap_used" db:",default"`
	SwapTotal int64   `json:"swap_total" db:",default"`
	DiskUsed  int64   `json:"disk_used" db:",default"`
	DiskTotal int64   `json:"disk_total" db:",default"`
	NetRx     int64   `json:"net_rx" db:",default"`
	NetTx     int64   `json:"net_tx" db:",default"`
	UptimeS   int64   `json:"uptime_s" db:",default"`
}
