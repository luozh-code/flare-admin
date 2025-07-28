package security

import (
	"flare-admin/db/dao"
	"flare-admin/service/security/kerneltracing"
)

type Service struct {
	dao       *dao.DBTXQuery
	ReverseSh *kerneltracing.Service
}

func New(dao *dao.DBTXQuery) *Service {
	return &Service{
		dao:       dao,
		ReverseSh: kerneltracing.New(dao),
	}
}
