package handler

import (
	"flare-admin/ecode"
	"flare-admin/http/model"
	"flare-admin/http/request"
	"flare-admin/service"
	"flare-admin/service/dto"
	"net/netip"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func HelloWorld(ctx *gin.Context) (any, error) {
	return "Hello World", nil
}

func GetAllPattern(ctx *gin.Context) (any, error) {
	return service.Svc.GetAllPattern(ctx)
}

func AddPattern(ctx *gin.Context) (any, error) {
	req := request.AddPatternRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("[AddPatternResult] - [ShouldBindJSON] - failed to bind json: %v", err)
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.AddPattern(ctx, dto.AddPatternRequest2DTO(&req))
}

func GetAllPatternMatchResult(ctx *gin.Context) (any, error) {
	resultDao, err := service.Svc.GetAllPatternMatchResult(ctx)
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
	return service.Svc.AddPatternMatchResult(ctx, dto.PatternMatchResultRequest2DTO(&req))
}

func GetAllReverseShConfig(ctx *gin.Context) (any, error) {
	return service.Svc.GetAllReverseSgConfig(ctx)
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

	res, err := service.Svc.AddReverseShConfig(ctx, req.NodeIP)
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

	if err := service.Svc.EnableReverseShPluginInNode(ctx, req.NodeIP, req.Enable); err != nil {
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

func GetAllCluster(ctx *gin.Context) (any, error) {
	req := struct {
		Type string `form:"type" json:"type"`
	}{}
	if err := ctx.ShouldBindQuery(&req); err != nil {
		logrus.Errorf("[GetAllCluster] - [ShouldBindQuery] - failed to bind query: %v", err)
		return nil, ecode.ErrRequestParam
	}
	//if err := ctx.ShouldBindJSON(&req); err != nil {
	//	logrus.Errorf("[GetAllCluster] - [ShouldBindJSON] - failed to bind json: %v", err)
	//	return nil, ecode.ErrRequestParam
	//}
	// type类型只能为"core"和"edge"
	if req.Type != "core" && req.Type != "edge" {
		logrus.Errorf("[GetAllCluster] - [Type] - invalid type: %s", req.Type)
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.GetAllClusterByType(ctx, req.Type)
}

func AddClusterConfig(ctx *gin.Context) (any, error) {
	req := struct {
		Name              string `json:"name"`
		KubeConfigContent string `json:"kube_config_content"` // k8s集群的kubeconfig内容
		ClusterType       string `json:"cluster_type"`        // 集群类型，core或edge
	}{}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("[AddClusterConfig] - [ShouldBindJSON] - failed to bind json: %v", err)
		return nil, ecode.ErrRequestParam
	}
	if req.Name == "" || req.KubeConfigContent == "" {
		logrus.Errorf("[AddClusterConfig] - [Name/KubeConfigContent] - name or kubeconfig content is empty")
		return nil, ecode.ErrRequestParam
	}
	if res, err := service.Svc.AddClusterConfig(ctx, req.Name, req.KubeConfigContent, req.ClusterType); err != nil {
		return nil, err
	} else {
		return res, nil
	}

}

func DeleteClusterConfig(ctx *gin.Context) (any, error) {
	req := struct {
		Name        string `json:"name"`
		ClusterType string `json:"cluster_type"` // 集群类型，core或edge
	}{}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("[DeleteClusterConfig] - [ShouldBindJSON] - failed to bind json: %v", err)
		return nil, ecode.ErrRequestParam
	}
	if req.Name == "" {
		logrus.Errorf("[DeleteClusterConfig] - [Name] - name is empty")
		return nil, ecode.ErrRequestParam
	}
	if resp, err := service.Svc.DeleteClusterConfig(ctx, req.ClusterType, req.Name); err != nil {
		logrus.Errorf("[DeleteClusterConfig] - [DeleteClusterConfig] - failed to delete cluster config: %v", err)
		return nil, err
	} else {
		return resp, nil
	}

}

func GetClusterMetaInfoByID(ctx *gin.Context) (any, error) {
	clusterIDStr := ctx.Param("cluster_id")
	if clusterIDStr == "" {
		return nil, ecode.ErrRequestParam
	}
	clusterID, err := strconv.ParseInt(clusterIDStr, 10, 32)
	if err != nil {
		logrus.Errorf("[GetClusterMetaInfoByID] - [ParseInt] - failed to parse cluster_id: %v", err)
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.GetClusterByID(ctx, int(clusterID))
}
