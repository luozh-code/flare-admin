// Package model 存放后端传给前端的响应体json格式
package model

type PatternResultModel struct {
	PatternName    string `json:"pattern_name"`
	CybertwinLabel string `json:"cybertwin_label"`
	PatternGraph   string `json:"pattern_graph"`
	AnalyseTime    string `json:"analyse_time"`
	InvokeTime     string `json:"invoke_time"`
}
