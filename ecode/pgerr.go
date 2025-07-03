package ecode

// PgErrCode Pg数据库error常量魔法值记录，详见https://www.postgresql.org/docs/11/errcodes-appendix.html
type PgErrCode string

const (
	ErrPgUniqueKey PgErrCode = "23505"
)

func (c PgErrCode) String() string {
	return string(c)
}
