package request

type PatternMatchResult struct {
	ID             int    `json:"id,omitempty"`
	PatternID      int    `json:"pattern_id"`
	CybertwinID    int    `json:"cybertwin_id"`
	CybertwinLabel string `json:"cybertwin_label"`
}
