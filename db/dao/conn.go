package dao

import (
	"context"
	"flare-admin/db/sqlc/micro"
	"flare-admin/db/sqlc/reversesh"
	"github.com/jackc/pgx/v5"
)

type DBTXQuery struct {
	Micro     *micro.Queries
	ReverseSh *reversesh.Queries
	conn      *pgx.Conn
}

func NewDBConn(ctx context.Context, dbHost string) (*pgx.Conn, error) {
	config, err := pgx.ParseConfig(dbHost)
	if err != nil {
		return nil, err
	}
	return pgx.ConnectConfig(ctx, config)
}

func NewDBTXQuery(conn *pgx.Conn) *DBTXQuery {
	return &DBTXQuery{
		Micro:     micro.New(conn),
		ReverseSh: reversesh.New(conn),
		conn:      conn,
	}
}
