package dto

import "encoding/json"

type PatternDTO struct {
	Name      string          `json:"name"`
	GraphData json.RawMessage `json:"graph_data"`
	Desc      string          `json:"desc"`
}

type ReverseShConfigDTO struct {
	NodeIP        string `json:"node_ip"`
	PluginEnabled bool   `json:"plugin_enabled"`
}
