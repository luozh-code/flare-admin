package service

import (
	"context"
	"flare-admin/db/dao"
	"flare-admin/service/dto"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"sync"
)

var (
	Svc           *Service
	singletonOnce sync.Once
)

func InitService(connectSource string) error {
	var err error
	singletonOnce.Do(func() {
		Svc, err = New(connectSource)
	})
	return err
}

type Service struct {
	dao *dao.DBTXQuery
}

func New(connectSource string) (*Service, error) {
	ctx := context.Background()
	conn, err := dao.NewDBConn(context.Background(), connectSource)
	if err != nil {
		return nil, err
	}
	if err = conn.Ping(ctx); err != nil {
		return nil, err
	}

	return &Service{
		dao: dao.NewDBTXQuery(conn),
	}, nil
}

func (s *Service) GetAllPattern(ctx *gin.Context) ([]dto.PatternDTO, error) {
	patterns, err := s.dao.Micro.SelectAllPattern(ctx)
	if err != nil {
		logrus.Errorf("[service] - [GetAllPattern] - failed to get all pattern: %v", err)
	}
	return dto.PatternDao2DTOs(patterns), nil
}

func (s *Service) GetAllReverseSgConfig(ctx *gin.Context) ([]dto.ReverseShConfigDTO, error) {
	configs, err := s.dao.ReverseSh.SelectAllConfig(ctx)
	if err != nil {
		logrus.Errorf("[service] - [GetAllPattern] - failed to get all pattern: %v", err)
	}
	return dto.ReverseShConfigDao2DTOs(configs), nil
}
