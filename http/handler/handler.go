package handler

import (
	"flare-admin/ecode"
	"flare-admin/http/model"
	"flare-admin/http/model/k8sresource"
	"flare-admin/http/request"
	"flare-admin/service"
	"flare-admin/service/dto/micro"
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
	return service.Svc.AddPattern(ctx, micro.AddPatternRequest2DTO(&req))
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
	return service.Svc.AddPatternMatchResult(ctx, micro.PatternMatchResultRequest2DTO(&req))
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

func UploadReverseShRecord(ctx *gin.Context) (any, error) {
	req := struct {
		Ctids           []uint64 `json:"ctids"`     // cybertwin的ID列表
		Message         string   `json:"message"`   // 反向shell的消息内容
		SyscallFuncName string   `json:"syscall"`   // 系统调用函数名
		NodeName        string   `json:"node_name"` // 节点名称
	}{}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("[UploadReverseShRecord] -绑定参数错误")
		return nil, ecode.ErrRequestParam
	}
	if len(req.Ctids) == 0 {
		logrus.Errorf("[UploadReverseShRecord] - [Ctids] - ctids is empty")
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.Security.ReverseSh.UploadReverseShRecord(ctx, req.Ctids, req.Message, req.SyscallFuncName, req.NodeName)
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
	return service.Svc.Cluster.GetAllClusterByType(ctx, req.Type)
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
	if res, err := service.Svc.Cluster.AddClusterConfig(ctx, req.Name, req.KubeConfigContent, req.ClusterType); err != nil {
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
	if resp, err := service.Svc.Cluster.DeleteClusterConfig(ctx, req.ClusterType, req.Name); err != nil {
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
	return service.Svc.Cluster.GetClusterByID(ctx, int(clusterID))
}

func GetClusterResourceByID(ctx *gin.Context) (any, error) {
	clusterIDStr := ctx.Param("cluster_id")
	if clusterIDStr == "" {
		return nil, ecode.ErrRequestParam
	}
	clusterID, err := strconv.ParseInt(clusterIDStr, 10, 32)
	if err != nil {
		logrus.Errorf("[GetClusterResourceByID] - [ParseInt] - failed to parse cluster_id: %v", err)
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.Cluster.GetClusterResourceByID(ctx, int(clusterID))
}

// GetClusterNodesByID 获取集群节点信息
func GetClusterNodesByID(ctx *gin.Context) (any, error) {
	clusterIDStr := ctx.Param("cluster_id")
	if clusterIDStr == "" {
		return nil, ecode.ErrRequestParam
	}
	clusterID, err := strconv.ParseInt(clusterIDStr, 10, 32)
	if err != nil {
		logrus.Errorf("[GetClusterNodesByID] - [ParseInt] - failed to parse cluster_id: %v", err)
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.Cluster.GetClusterNodesByID(ctx, int(clusterID))
}

// GetClusterNamespacesByID 获取集群命名空间信息
func GetClusterNamespacesByID(ctx *gin.Context) (any, error) {
	clusterIDStr := ctx.Param("cluster_id")
	if clusterIDStr == "" {
		return nil, ecode.ErrRequestParam
	}
	clusterID, err := strconv.ParseInt(clusterIDStr, 10, 32)
	if err != nil {
		logrus.Errorf("[GetClusterNamespacesByID] - [ParseInt] - failed to parse cluster_id: %v", err)
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.Cluster.GetClusterNamespacesByID(ctx, int(clusterID))
}

// handler/ddos.go
func GetAllDDoSFlows(ctx *gin.Context) (any, error) {
	flows := []model.DDoSFlow{
		{
			IP: "192.168.0.10", Protocol: 6, FlowDuration: 38994522, FwdPackets: 8, FlowType: "未知类型流量",
			Time: time.Date(2025, 6, 21, 8, 42, 15, 150*1e6, time.UTC),
			Features: model.Features{
				Protocol: 6, FlowDuration: 38994522, TotalFwdPackets: 8, TotalBackwardPackets: 0,
				FwdPacketsLengthTotal: 48.0, FwdPacketLengthMax: 6.0, FwdPacketLengthMin: 6.0, FwdPacketLengthStd: 0.0,
				BwdPacketLengthMax: 0.0, BwdPacketLengthMin: 0.0, FlowIATMean: 5570646.0, FlowIATMin: 1.0,
				BwdIATMean: 0.0, BwdIATMin: 0.0, FwdPSHFlags: 0, FwdHeaderLength: 160, BwdHeaderLength: 0,
				BwdPacketsPerSecond: 0.0, SYNFlagCount: 0, URGFlagCount: 0, CWEFlagCount: 0, DownUpRatio: 0.0,
				InitFwdWinBytes: 5840, InitBwdWinBytes: -1, ActiveMean: 1.0, ActiveStd: 0.0, IdleStd: 8197427.5,
			},
		},
		{
			IP: "192.168.0.11", Protocol: 6, FlowDuration: 546328, FwdPackets: 7, FlowType: "正常流量",
			Time: time.Date(2025, 6, 21, 8, 47, 3, 920*1e6, time.UTC),
			Features: model.Features{
				Protocol: 6, FlowDuration: 546328, TotalFwdPackets: 7, TotalBackwardPackets: 2,
				FwdPacketsLengthTotal: 756.0, FwdPacketLengthMax: 369.0, FwdPacketLengthMin: 0.0, FwdPacketLengthStd: 178.31714,
				BwdPacketLengthMax: 0.0, BwdPacketLengthMin: 0.0, FlowIATMean: 68291.0, FlowIATMin: 1.0,
				BwdIATMean: 2.0, BwdIATMin: 2.0, FwdPSHFlags: 0, FwdHeaderLength: 164, BwdHeaderLength: 64,
				BwdPacketsPerSecond: 3.6608045, SYNFlagCount: 0, URGFlagCount: 0, CWEFlagCount: 0, DownUpRatio: 0.0,
				InitFwdWinBytes: 8192, InitBwdWinBytes: 29200, ActiveMean: 0.0, ActiveStd: 0.0, IdleStd: 0.0,
			},
		},
		{
			IP: "192.168.0.12", Protocol: 6, FlowDuration: 3, FwdPackets: 3, FlowType: "正常流量",
			Time: time.Date(2025, 6, 21, 8, 52, 27, 10*1e6, time.UTC),
			Features: model.Features{
				Protocol: 6, FlowDuration: 3, TotalFwdPackets: 3, TotalBackwardPackets: 0,
				FwdPacketsLengthTotal: 0.0, FwdPacketLengthMax: 0.0, FwdPacketLengthMin: 0.0, FwdPacketLengthStd: 0.0,
				BwdPacketLengthMax: 0.0, BwdPacketLengthMin: 0.0, FlowIATMean: 1.5, FlowIATMin: 1.0,
				BwdIATMean: 0.0, BwdIATMin: 0.0, FwdPSHFlags: 0, FwdHeaderLength: 64, BwdHeaderLength: 0,
				BwdPacketsPerSecond: 0.0, SYNFlagCount: 2, URGFlagCount: 0, CWEFlagCount: 0, DownUpRatio: 0.0,
				InitFwdWinBytes: 512, InitBwdWinBytes: 0, ActiveMean: 0.0, ActiveStd: 0.0, IdleStd: 0.0,
			},
		},
		{
			IP: "192.168.0.20", Protocol: 17, FlowDuration: 216678, FwdPackets: 6, FlowType: "UDP攻击",
			Time: time.Date(2025, 6, 21, 9, 3, 46, 380*1e6, time.UTC),
			Features: model.Features{
				Protocol: 17, FlowDuration: 216678, TotalFwdPackets: 6, TotalBackwardPackets: 0,
				FwdPacketsLengthTotal: 2088.0, FwdPacketLengthMax: 393.0, FwdPacketLengthMin: 321.0, FwdPacketLengthStd: 35.08846,
				BwdPacketLengthMax: 0.0, BwdPacketLengthMin: 0.0, FlowIATMean: 43335.6, FlowIATMin: 0.0,
				BwdIATMean: 0.0, BwdIATMin: 0.0, FwdPSHFlags: 0, FwdHeaderLength: 132, BwdHeaderLength: 0,
				BwdPacketsPerSecond: 0.0, SYNFlagCount: 0, URGFlagCount: 0, CWEFlagCount: 0, DownUpRatio: 0.0,
				InitFwdWinBytes: -1, InitBwdWinBytes: -1, ActiveMean: 0.0, ActiveStd: 0.0, IdleStd: 0.0,
			},
		},
		{
			IP: "192.168.0.21", Protocol: 17, FlowDuration: 2, FwdPackets: 2, FlowType: "MSSQL攻击",
			Time: time.Date(2025, 6, 21, 9, 11, 8, 700*1e6, time.UTC),
			Features: model.Features{
				Protocol: 17, FlowDuration: 2, TotalFwdPackets: 2, TotalBackwardPackets: 0,
				FwdPacketsLengthTotal: 1456.0, FwdPacketLengthMax: 728.0, FwdPacketLengthMin: 728.0, FwdPacketLengthStd: 0.0,
				BwdPacketLengthMax: 0.0, BwdPacketLengthMin: 0.0, FlowIATMean: 2.0, FlowIATMin: 2.0,
				BwdIATMean: 0.0, BwdIATMin: 0.0, FwdPSHFlags: 0, FwdHeaderLength: 0, BwdHeaderLength: 0,
				BwdPacketsPerSecond: 0.0, SYNFlagCount: 0, URGFlagCount: 0, CWEFlagCount: 0, DownUpRatio: 0.0,
				InitFwdWinBytes: -1, InitBwdWinBytes: -1, ActiveMean: 0.0, ActiveStd: 0.0, IdleStd: 0.0,
			},
		},
		{
			IP: "192.168.0.31", Protocol: 6, FlowDuration: 46521122, FwdPackets: 8, FlowType: "UDPLag攻击",
			Time: time.Date(2025, 6, 21, 9, 18, 55, 500*1e6, time.UTC),
			Features: model.Features{
				Protocol: 6, FlowDuration: 46521122, TotalFwdPackets: 8, TotalBackwardPackets: 6,
				FwdPacketsLengthTotal: 48.0, FwdPacketLengthMax: 6.0, FwdPacketLengthMin: 6.0, FwdPacketLengthStd: 0.0,
				BwdPacketLengthMax: 6.0, BwdPacketLengthMin: 6.0, FlowIATMean: 3578547.8, FlowIATMin: 0.0,
				BwdIATMean: 9304214.0, BwdIATMin: 1.0, FwdPSHFlags: 0, FwdHeaderLength: 160, BwdHeaderLength: 120,
				BwdPacketsPerSecond: 0.12897368, SYNFlagCount: 0, URGFlagCount: 0, CWEFlagCount: 0, DownUpRatio: 0.0,
				InitFwdWinBytes: 5840, InitBwdWinBytes: 0, ActiveMean: 55.0, ActiveStd: 55.027267, IdleStd: 6868811.0,
			},
		},
		{
			IP: "192.168.0.32", Protocol: 6, FlowDuration: 39018861, FwdPackets: 8, FlowType: "未知类型流量",
			Time: time.Date(2025, 6, 21, 9, 26, 11, 330*1e6, time.UTC),
			Features: model.Features{
				Protocol: 6, FlowDuration: 39018861, TotalFwdPackets: 8, TotalBackwardPackets: 2,
				FwdPacketsLengthTotal: 48.0, FwdPacketLengthMax: 6.0, FwdPacketLengthMin: 6.0, FwdPacketLengthStd: 0.0,
				BwdPacketLengthMax: 6.0, BwdPacketLengthMin: 6.0, FlowIATMean: 4335429.0, FlowIATMin: 0.0,
				BwdIATMean: 48.0, BwdIATMin: 48.0, FwdPSHFlags: 0, FwdHeaderLength: 160, BwdHeaderLength: 40,
				BwdPacketsPerSecond: 0.051257264, SYNFlagCount: 0, URGFlagCount: 0, CWEFlagCount: 0, DownUpRatio: 0.0,
				InitFwdWinBytes: 5840, InitBwdWinBytes: 0, ActiveMean: 34.0, ActiveStd: 57.157677, IdleStd: 2773885.2,
			},
		},
		{
			IP: "192.168.0.33", Protocol: 17, FlowDuration: 45301, FwdPackets: 2, FlowType: "正常流量",
			Time: time.Date(2025, 6, 21, 9, 33, 42, 980*1e6, time.UTC),
			Features: model.Features{
				Protocol: 17, FlowDuration: 45301, TotalFwdPackets: 2, TotalBackwardPackets: 2,
				FwdPacketsLengthTotal: 62.0, FwdPacketLengthMax: 31.0, FwdPacketLengthMin: 31.0, FwdPacketLengthStd: 0.0,
				BwdPacketLengthMax: 159.0, BwdPacketLengthMin: 159.0, FlowIATMean: 15100.333, FlowIATMin: 1.0,
				BwdIATMean: 1.0, BwdIATMin: 1.0, FwdPSHFlags: 0, FwdHeaderLength: 40, BwdHeaderLength: 862,
				BwdPacketsPerSecond: 44.149136, SYNFlagCount: 0, URGFlagCount: 0, CWEFlagCount: 0, DownUpRatio: 1.0,
				InitFwdWinBytes: -1, InitBwdWinBytes: -1, ActiveMean: 0.0, ActiveStd: 0.0, IdleStd: 0.0,
			},
		},
		{
			IP: "192.168.0.40", Protocol: 6, FlowDuration: 19014054, FwdPackets: 4, FlowType: "UDPLag攻击",
			Time: time.Date(2025, 6, 21, 9, 10, 0, 150*1e6, time.UTC),
			Features: model.Features{
				Protocol: 6, FlowDuration: 19014054, TotalFwdPackets: 4, TotalBackwardPackets: 0,
				FwdPacketsLengthTotal: 0.0, FwdPacketLengthMax: 0.0, FwdPacketLengthMin: 0.0, FwdPacketLengthStd: 0.0,
				BwdPacketLengthMax: 0.0, BwdPacketLengthMin: 0.0, FlowIATMean: 6338018.0, FlowIATMin: 1.0,
				BwdIATMean: 0.0, BwdIATMin: 0.0, FwdPSHFlags: 0, FwdHeaderLength: 80, BwdHeaderLength: 0,
				BwdPacketsPerSecond: 0.0, SYNFlagCount: 0, URGFlagCount: 0, CWEFlagCount: 0, DownUpRatio: 0.0,
				InitFwdWinBytes: 5840, InitBwdWinBytes: -1, ActiveMean: 1.0, ActiveStd: 0.0, IdleStd: 0.0,
			},
		},
		{
			IP: "192.168.0.41", Protocol: 17, FlowDuration: 51, FwdPackets: 2, FlowType: "NetBIOS攻击",
			Time: time.Date(2025, 6, 21, 9, 12, 30, 680*1e6, time.UTC),
			Features: model.Features{
				Protocol: 17, FlowDuration: 51, TotalFwdPackets: 2, TotalBackwardPackets: 0,
				FwdPacketsLengthTotal: 458.0, FwdPacketLengthMax: 229.0, FwdPacketLengthMin: 229.0, FwdPacketLengthStd: 0.0,
				BwdPacketLengthMax: 0.0, BwdPacketLengthMin: 0.0, FlowIATMean: 51.0, FlowIATMin: 51.0,
				BwdIATMean: 0.0, BwdIATMin: 0.0, FwdPSHFlags: 0, FwdHeaderLength: 16, BwdHeaderLength: 0,
				BwdPacketsPerSecond: 0.0, SYNFlagCount: 0, URGFlagCount: 0, CWEFlagCount: 0, DownUpRatio: 0.0,
				InitFwdWinBytes: -1, InitBwdWinBytes: -1, ActiveMean: 0.0, ActiveStd: 0.0, IdleStd: 0.0,
			},
		},
		{
			IP: "192.168.0.42", Protocol: 17, FlowDuration: 4, FwdPackets: 2, FlowType: "LADP攻击",
			Time: time.Date(2025, 6, 21, 9, 15, 45, 230*1e6, time.UTC),
			Features: model.Features{
				Protocol: 17, FlowDuration: 4, TotalFwdPackets: 2, TotalBackwardPackets: 0,
				FwdPacketsLengthTotal: 2944.0, FwdPacketLengthMax: 1472.0, FwdPacketLengthMin: 1472.0, FwdPacketLengthStd: 0.0,
				BwdPacketLengthMax: 0.0, BwdPacketLengthMin: 0.0, FlowIATMean: 4.0, FlowIATMin: 4.0,
				BwdIATMean: 0.0, BwdIATMin: 0.0, FwdPSHFlags: 0, FwdHeaderLength: 2960, BwdHeaderLength: 0,
				BwdPacketsPerSecond: 0.0, SYNFlagCount: 0, URGFlagCount: 0, CWEFlagCount: 0, DownUpRatio: 0.0,
				InitFwdWinBytes: -1, InitBwdWinBytes: -1, ActiveMean: 0.0, ActiveStd: 0.0, IdleStd: 0.0,
			},
		},
		{
			IP: "192.168.0.43", Protocol: 17, FlowDuration: 32405, FwdPackets: 2, FlowType: "正常流量",
			Time: time.Date(2025, 6, 21, 9, 18, 12, 120*1e6, time.UTC),
			Features: model.Features{
				Protocol: 17, FlowDuration: 32405, TotalFwdPackets: 2, TotalBackwardPackets: 2,
				FwdPacketsLengthTotal: 82.0, FwdPacketLengthMax: 41.0, FwdPacketLengthMin: 41.0, FwdPacketLengthStd: 0.0,
				BwdPacketLengthMax: 57.0, BwdPacketLengthMin: 57.0, FlowIATMean: 10801.667, FlowIATMin: 1.0,
				BwdIATMean: 50.0, BwdIATMin: 50.0, FwdPSHFlags: 0, FwdHeaderLength: 0, BwdHeaderLength: 28,
				BwdPacketsPerSecond: 61.718872, SYNFlagCount: 0, URGFlagCount: 0, CWEFlagCount: 0, DownUpRatio: 1.0,
				InitFwdWinBytes: -1, InitBwdWinBytes: -1, ActiveMean: 0.0, ActiveStd: 0.0, IdleStd: 0.0,
			},
		},
		{
			IP: "192.168.0.44", Protocol: 6, FlowDuration: 65277863, FwdPackets: 10, FlowType: "未知流量",
			Time: time.Date(2025, 6, 21, 9, 20, 50, 510*1e6, time.UTC),
			Features: model.Features{
				Protocol: 6, FlowDuration: 65277863, TotalFwdPackets: 10, TotalBackwardPackets: 2,
				FwdPacketsLengthTotal: 60.0, FwdPacketLengthMax: 6.0, FwdPacketLengthMin: 6.0, FwdPacketLengthStd: 0.0,
				BwdPacketLengthMax: 6.0, BwdPacketLengthMin: 6.0, FlowIATMean: 5934351.0, FlowIATMin: 1.0,
				BwdIATMean: 1.0, BwdIATMin: 1.0, FwdPSHFlags: 0, FwdHeaderLength: 200, BwdHeaderLength: 40,
				BwdPacketsPerSecond: 0.030638257, SYNFlagCount: 0, URGFlagCount: 0, CWEFlagCount: 0, DownUpRatio: 0.0,
				InitFwdWinBytes: 5840, InitBwdWinBytes: 0, ActiveMean: 55.25, ActiveStd: 52.5, IdleStd: 3376605.5,
			},
		},
	}

	return flows, nil
}

func LoadClusterConfigFromDB(ctx *gin.Context) (any, error) {
	var (
		clusterIDStr string
	)
	clusterIDStr = ctx.Param("cluster_id")
	clusterID, err := strconv.ParseInt(clusterIDStr, 10, 32)
	if err != nil {
		logrus.Errorf("[LoadClusterConfigFromDB] - [ParseInt] - failed to parse cluster_id: %v", err)
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.Cluster.LoadClusterConfigFromDB(ctx, int32(clusterID))
}

func GetAllPodsInNamespace(ctx *gin.Context) (any, error) {
	var (
		namespace string
		clusterID string
	)
	namespace = ctx.Param("namespace")
	if namespace == "" {
		logrus.Errorf("[GetAllPodsInNamespace] - namespace is empty")
		return nil, ecode.ErrRequestParam
	}
	clusterID = ctx.Param("cluster_id")
	if clusterID == "" {
		logrus.Errorf("[GetAllPodsInNamespace] - cluster_id is empty")
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.Cluster.Pod.ListPodsByClusterID(ctx, clusterID, namespace)
}

func CreatePodInClusterID(ctx *gin.Context) (any, error) {
	var (
		clusterIDStr string
		podInfo      k8sresource.PodInfo
	)

	clusterIDStr = ctx.Param("cluster_id")
	clusterID, err := strconv.ParseInt(clusterIDStr, 10, 32)
	if err != nil {
		logrus.Errorf("[CreatePodInClusterID] - [ParseInt] - failed to parse cluster_id: %v", err)
		return nil, ecode.ErrRequestParam
	}

	if err = ctx.ShouldBindJSON(&podInfo); err != nil {
		logrus.Errorf("[CreatePodInClusterID] - [ShouldBindJSON] - failed to bind json: %v", err)
		return nil, ecode.ErrRequestParam
	}

	return service.Svc.Cluster.CreatePodInClusterID(ctx, int(clusterID), podInfo.MetaData.Namespace, podInfo)
}

func CreatePodByYaml(ctx *gin.Context) (any, error) {
	req := struct {
		ClusterID   int    `json:"clusterId"`
		YAMLContent string `json:"yaml"` // Pod的YAML内容
	}{}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("[CreatePodByYaml] - [ShouldBindJSON] - failed to bind json: %v", err)
		return nil, ecode.ErrRequestParam
	}
	if req.ClusterID <= 0 {
		logrus.Errorf("[CreatePodByYaml] - [ClusterID] - clusterId is invalid: %d", req.ClusterID)
		return nil, ecode.ErrRequestParam
	}
	if req.YAMLContent == "" {
		logrus.Errorf("[CreatePodByYaml] - [YAMLContent] - YAML content is empty")
		return nil, ecode.ErrRequestParam
	}

	return service.Svc.Cluster.CreatePodByYaml(ctx, req.ClusterID, req.YAMLContent)
}

func DeletePodInClusterID(ctx *gin.Context) (any, error) {
	req := struct {
		PodName   string `json:"podName"`
		ClusterID int    `json:"clusterId"`
		Namespace string `json:"namespace"`
	}{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("[DeletePodInClusterID] - [ShouldBindJSON] - failed to bind json: %v", err)
		return nil, ecode.ErrRequestParam
	}
	if req.PodName == "" || req.Namespace == "" {
		logrus.Errorf("[DeletePodInClusterID] - [PodName/Namespace] - podName or namespace is empty")
		return nil, ecode.ErrRequestParam
	}
	if req.ClusterID <= 0 {
		logrus.Errorf("[DeletePodInClusterID] - [ClusterID] - clusterId is invalid: %d", req.ClusterID)
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.Cluster.DeletePodInClusterID(ctx, req.ClusterID, req.Namespace, req.PodName)
}
