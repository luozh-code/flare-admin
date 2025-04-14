package dto

import "encoding/json"

type PatternDTO struct {
	Name      string          `json:"name"`
	GraphData json.RawMessage `json:"graph_data"`
	Desc      string          `json:"desc"`
}
