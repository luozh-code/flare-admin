package service

import (
	"flare-admin/db/sqlc/micro"
	"flare-admin/service/dto"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (s *Service) GetAllPattern(ctx *gin.Context) ([]dto.PatternDTO, error) {
	patterns, err := s.dao.Micro.SelectAllPattern(ctx)
	if err != nil {
		logrus.Errorf("[service] - [GetAllPattern] - failed to get all pattern: %v", err)
	}
	return dto.PatternDao2DTOs(patterns), nil
}

func (s *Service) AddPatternMatchResult(ctx *gin.Context, resultDTO *dto.PatternMatchResultDTO) (any, error) {
	return s.dao.Micro.InsertPatternMatchResult(ctx, micro.InsertPatternMatchResultParams{
		PatternID:      int32(resultDTO.PatternID),
		CybertwinID:    int32(resultDTO.CybertwinID),
		CybertwinLabel: resultDTO.CybertwinLabel,
	})

}
