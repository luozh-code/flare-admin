package service

import (
	"context"
	"flare-admin/db/dao"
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
	// conn, err := dao.NewDBConn(context.Background(), connectSource)
	// if err != nil {
	// 	return nil, err
	// }
	// if err = conn.Ping(ctx); err != nil {
	// 	return nil, err
	// }

	// return &Service{
	// 	dao: dao.NewDBTXQuery(conn),
	// }, nil
	pool, err := dao.NewDBPool(ctx, connectSource)
	if err != nil {
		return nil, err
	}
	if err = pool.Ping(ctx); err != nil {
		return nil, err
	}

	return &Service{
		dao: dao.NewDBTXQueryWithConnPool(pool),
	}, nil
}
