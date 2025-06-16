package model

type PatternResultModel struct {
	PatternName    string `json:"pattern_name"`
	CybertwinLabel string `json:"cybertwin_label"`
	PatternGraph   string `json:"pattern_graph"`
	AnalyseTime    string `json:"analyse_time"`
	InvokeTime     string `json:"invoke_time"`
}
