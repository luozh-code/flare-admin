package http

import (
	"github.com/gin-gonic/gin"
)

func HelloWorld(ctx *gin.Context) (any, error) {
	return "Hello World", nil
}

func GetAllPattern(ctx *gin.Context) (any, error) {
	return Svc.GetAllPattern(ctx)
}

func GetAllReverseShConfig(ctx *gin.Context) (any, error) {
	return Svc.GetAllPattern(ctx)
}
