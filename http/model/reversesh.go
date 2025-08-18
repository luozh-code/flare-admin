package model

type ReverseShAuditResult struct {
	ID          int64  `json:"id"`
	CybertwinID int64  `json:"cybertwin_id"`
	Syscall     string `json:"syscall"`
	NodeName    string `json:"node_name"`
	EventTime   string `json:"event_time"`
}
