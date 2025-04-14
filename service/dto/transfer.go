package dto

import "flare-admin/db/sqlc"

func PatternDao2DTO(patterns []sqlc.SelectAllPatternRow) []PatternDTO {
	var patternDTOs []PatternDTO
	for _, pattern := range patterns {
		patternDTO := PatternDTO{
			Name:      pattern.Name,
			GraphData: pattern.GraphData,
			Desc:      pattern.Desc,
		}
		patternDTOs = append(patternDTOs, patternDTO)
	}
	return patternDTOs
}
