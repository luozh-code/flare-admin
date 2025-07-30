package ztrust

import "time"

type ZtrustScoreDTO struct {
	CybertwinID  uint    `json:"cybertwin_id"`
	BasicScore   float64 `json:"basic_score"`
	DynamicScore float64 `json:"dynamic_score"`
}

type ZtrustEventDTO struct {
	ID          int       `json:"id"`
	CybertwinID uint      `json:"cybertwin_id"`
	Event       string    `json:"event"`
	ScoreDesc   string    `json:"score_desc"`
	EventDesc   string    `json:"event_desc"`
	TriggerAt   time.Time `json:"trigger_at"`
}
