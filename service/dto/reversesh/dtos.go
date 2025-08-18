package reversesh

import "time"

type AuditRecordDTO struct {
	ID          int64     `json:"id"`
	CybertwinID int64     `json:"cybertwin_id"`
	Syscall     string    `json:"syscall"`
	NodeName    string    `json:"node_name"`
	EventTime   time.Time `json:"event_time"`
}
