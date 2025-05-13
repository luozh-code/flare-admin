package http

import (
	"flare-admin/ecode"
	"flare-admin/http/model"
	"flare-admin/http/request"
	"flare-admin/service/dto"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"net/netip"
	"time"
)

func HelloWorld(ctx *gin.Context) (any, error) {
	return "Hello World", nil
}

func GetAllPattern(ctx *gin.Context) (any, error) {
	return Svc.GetAllPattern(ctx)
}

func GetAllPatternMatchResult(ctx *gin.Context) (any, error) {
	resultDao, err := Svc.GetAllPatternMatchResult(ctx)
	if err != nil {
		return []model.PatternResultModel{}, err
	}
	result := make([]model.PatternResultModel, 0)
	for _, each := range resultDao {
		result = append(result, model.PatternResultModel{
			PatternName:    each.PatternName.String,
			CybertwinLabel: each.CybertwinLabel,
			PatternGraph:   string(each.GraphData),
			InvokeTime:     each.InvokeTime.Time.Format(time.DateTime),
			AnalyseTime:    each.AnalyseTime.Time.Format(time.DateTime),
		})
	}
	return result, nil
}

// AddPatternResult 添加匹配结果
//
//	pattern_id: int
//	cybertwin_id: int
//	cybertwin_label: string
func AddPatternResult(ctx *gin.Context) (any, error) {
	req := request.PatternMatchResultRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("[AddPatternResult] - [ShouldBindJSON] - failed to bind json: %v", err)
		return nil, ecode.ErrRequestParam
	}
	return Svc.AddPatternMatchResult(ctx, dto.PatternMatchResultRequest2DTO(&req))
}

func GetAllReverseShConfig(ctx *gin.Context) (any, error) {
	return Svc.GetAllReverseSgConfig(ctx)
}

func AddReverseConfig(ctx *gin.Context) (any, error) {
	req := struct {
		NodeIP string `json:"node_ip"`
	}{}
	resp := struct {
		Message string `json:"message"`
	}{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("[AddReverseConfig] - [ShouldBindJSON] - failed to bind json: %v", err)
		return nil, ecode.ErrRequestParam
	}
	// 校验ip地址合法性
	if _, err := netip.ParseAddr(req.NodeIP); err != nil {
		logrus.Errorf("[AddReverseConfig] - [ParseAddr] - failed to parse ip: %v", err)
		resp.Message = "ip地址不合法"
		return &resp, ecode.ErrRequestParam
	}

	res, err := Svc.AddReverseShConfig(ctx, req.NodeIP)
	if err != nil {
		resp.Message = "内部错误"
	} else if !res {
		resp.Message = "ip地址已存在"
	} else {
		resp.Message = "添加成功"
	}

	return &resp, nil
}

func DeleteReverseConfig(ctx *gin.Context) (any, error) {
	// TODO: 删除代码暂不开发
	return nil, nil
}

func EnableReverseSh(ctx *gin.Context) (any, error) {
	req := struct {
		NodeIP string `json:"node_ip"`
		Enable bool   `json:"enable"`
	}{}
	resp := struct {
		Message string `json:"message"`
	}{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("[EnableReverseSh] - [ShouldBindJSON] - failed to bind json: %v", err)
		return nil, ecode.ErrRequestParam
	}
	// 校验ip地址合法性
	if _, err := netip.ParseAddr(req.NodeIP); err != nil {
		logrus.Errorf("[EnableReverseSh] - [ParseAddr] - failed to parse ip: %v", err)
		resp.Message = "ip地址不合法"
		return &resp, ecode.ErrRequestParam
	}

	if err := Svc.EnableReverseShPluginInNode(ctx, req.NodeIP, req.Enable); err != nil {
		logrus.Errorf("[EnableReverseSh] - [EnableReverseShPluginInNode] - failed to enable(%v) plugin in node: %v", req.Enable, err)
		return nil, err
	}
	if req.Enable {

		resp.Message = "开启插件成功"
	} else {
		resp.Message = "关闭插件成功"
	}

	return &resp, nil

}
