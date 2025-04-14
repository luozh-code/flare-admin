package ecode

import "errors"

var (
	m               = make(map[int]*BizError)
	ErrUnknownError = RegisterError(90001, "未知错误")
)

func init() {
	m = make(map[int]*BizError)
}

type BizError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *BizError) Error() string {
	return e.Message
}

func RegisterError(code int, msg string) *BizError {
	b := &BizError{
		Code:    code,
		Message: msg,
	}
	m[code] = b
	return b
}

func IsBizError(err error) bool {
	if err == nil {
		return false
	}
	var bizError *BizError
	if errors.As(err, &bizError) {
		return true
	}
	return false
}
