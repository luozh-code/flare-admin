// Package request 存放前端传给后端的请求体json格式
package request

type PatternMatchResultRequest struct {
	ID             int    `json:"id,omitempty"`
	PatternID      int    `json:"pattern_id"`
	CybertwinID    int    `json:"cybertwin_id"`
	CybertwinLabel string `json:"cybertwin_label"`
	InvokeTime     string `json:"invoke_time"`
	AnalyseTime    string `json:"analyse_time"`
}
