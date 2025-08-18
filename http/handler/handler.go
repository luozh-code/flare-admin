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
	d, err := micro.PatternMatchResultRequest2DTO(&req)
	if err != nil {
		logrus.Errorf("[AddPatternResult] - [PatternMatchResultRequest2DTO] - failed to convert request to DTO: %v", err)
		return nil, err
	}
	return service.Svc.AddPatternMatchResult(ctx, d)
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
		Ctids           []uint64 `json:"ctids"`      // cybertwin的ID列表
		Message         string   `json:"message"`    // 反向shell的消息内容
		SyscallFuncName string   `json:"syscall"`    // 系统调用函数名
		NodeName        string   `json:"node_name"`  // 节点名称
		EventTime       string   `json:"event_time"` // 事件发生时间，格式为RFC3339
	}{}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("[UploadReverseShRecord] -绑定参数错误")
		return nil, ecode.ErrRequestParam
	}
	if len(req.Ctids) == 0 {
		logrus.Errorf("[UploadReverseShRecord] - [Ctids] - ctids is empty")
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.Security.ReverseSh.UploadReverseShRecord(ctx, req.Ctids, req.Message, req.SyscallFuncName, req.NodeName, req.EventTime)
}

func GetAllReverseShAuditResults(ctx *gin.Context) (any, error) {

	dtos, err := service.Svc.Security.ReverseSh.GetAllReverseShAuditResults(ctx)
	if err != nil {
		logrus.Errorf("[GetAllReverseShAuditResults] - failed to get all reverse shell audit results: %v", err)
		return nil, ecode.ErrDBExecution
	}
	results := make([]model.ReverseShAuditResult, 0, len(dtos))
	for _, dto := range dtos {
		results = append(results, model.ReverseShAuditResult{
			ID:          dto.ID,
			CybertwinID: dto.CybertwinID,
			Syscall:     dto.Syscall,
			NodeName:    dto.NodeName,
			EventTime:   dto.EventTime.Format(time.RFC3339),
		})
	}
	return results, nil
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

func GetAllDDoSFlows(ctx *gin.Context) (any, error) {
	flows := []model.DDoSFlow{
		{
			IP: "192.168.0.10", Protocol: 6, FlowDuration: 38994522, FwdPackets: 8, FlowType: "未知类型流量",
			Time: time.Date(2025, 6, 21, 8, 42, 15, 150*1e6, time.UTC),
		},
		{
			IP: "192.168.0.11", Protocol: 6, FlowDuration: 546328, FwdPackets: 7, FlowType: "正常流量",
			Time: time.Date(2025, 6, 21, 8, 47, 3, 920*1e6, time.UTC),
		},
		{
			IP: "192.168.0.12", Protocol: 6, FlowDuration: 3, FwdPackets: 3, FlowType: "正常流量",
			Time: time.Date(2025, 6, 21, 8, 52, 27, 10*1e6, time.UTC),
		},
		{
			IP: "192.168.0.20", Protocol: 17, FlowDuration: 216678, FwdPackets: 6, FlowType: "UDP攻击",
			Time: time.Date(2025, 6, 21, 9, 3, 46, 380*1e6, time.UTC),
		},
		{
			IP: "192.168.0.21", Protocol: 17, FlowDuration: 2, FwdPackets: 2, FlowType: "MSSQL攻击",
			Time: time.Date(2025, 6, 21, 9, 11, 8, 700*1e6, time.UTC),
		},
		{
			IP: "192.168.0.31", Protocol: 6, FlowDuration: 46521122, FwdPackets: 8, FlowType: "UDPLag攻击",
			Time: time.Date(2025, 6, 21, 9, 18, 55, 500*1e6, time.UTC),
		},
		{
			IP: "192.168.0.32", Protocol: 6, FlowDuration: 39018861, FwdPackets: 8, FlowType: "未知类型流量",
			Time: time.Date(2025, 6, 21, 9, 26, 11, 330*1e6, time.UTC),
		},
		{
			IP: "192.168.0.33", Protocol: 17, FlowDuration: 45301, FwdPackets: 2, FlowType: "正常流量",
			Time: time.Date(2025, 6, 21, 9, 33, 42, 980*1e6, time.UTC),
		},
		{
			IP: "192.168.0.40", Protocol: 6, FlowDuration: 19014054, FwdPackets: 4, FlowType: "UDPLag攻击",
			Time: time.Date(2025, 6, 21, 9, 10, 0, 150*1e6, time.UTC),
		},
		{
			IP: "192.168.0.41", Protocol: 17, FlowDuration: 51, FwdPackets: 2, FlowType: "NetBIOS攻击",
			Time: time.Date(2025, 6, 21, 9, 12, 30, 680*1e6, time.UTC),
		},
		{
			IP: "192.168.0.42", Protocol: 17, FlowDuration: 4, FwdPackets: 2, FlowType: "LADP攻击",
			Time: time.Date(2025, 6, 21, 9, 15, 45, 230*1e6, time.UTC),
		},
		{
			IP: "192.168.0.43", Protocol: 17, FlowDuration: 32405, FwdPackets: 2, FlowType: "正常流量",
			Time: time.Date(2025, 6, 21, 9, 18, 12, 120*1e6, time.UTC),
		},
		{
			IP: "192.168.0.44", Protocol: 6, FlowDuration: 65277863, FwdPackets: 10, FlowType: "未知流量",
			Time: time.Date(2025, 6, 21, 9, 20, 50, 510*1e6, time.UTC),
		},
	}

	return flows, nil
}

func GetAllZtrustEvents(ctx *gin.Context) (any, error) {
	return service.Svc.GetAllZtrustEvents(ctx)
}

func GetCtZtrustEvents(ctx *gin.Context) (any, error) {
	var (
		cybertwinIDStr string
	)
	cybertwinIDStr = ctx.Param("cybertwin_id")
	cybertwinID, err := strconv.ParseUint(cybertwinIDStr, 10, 64)
	if err != nil {
		logrus.Errorf("[GetCtZtrustEvents] - [ParseUint] - failed to parse cybertwin_id: %v", err)
		return nil, ecode.ErrRequestParam
	}
	if cybertwinID == 0 || (cybertwinID&(1<<63)) != 0 {
		logrus.Errorf("[GetCtZtrustEvents] - invalid cybertwin_id (%d)", cybertwinID)
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.GetCtZtrustEvents(ctx, cybertwinIDStr)
}

func GetAllZtrustScores(ctx *gin.Context) (any, error) {
	return service.Svc.GetAllZtrustScores(ctx)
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

func GetAllDeploymentsInNamespace(ctx *gin.Context) (any, error) {
	var (
		namespace string
		clusterID string
	)
	namespace = ctx.Param("namespace")
	if namespace == "" {
		logrus.Errorf("[GetAllDeploymentsInNamespace] - namespace is empty")
		return nil, ecode.ErrRequestParam
	}
	clusterID = ctx.Param("cluster_id")
	if clusterID == "" {
		logrus.Errorf("[GetAllDeploymentsInNamespace] - cluster_id is empty")
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.Cluster.Deployment.ListDeploymentsByClusterID(ctx, clusterID, namespace)
}

func CreateDeploymentByYaml(ctx *gin.Context) (any, error) {
	req := struct {
		ClusterID   int    `json:"clusterId"`
		YAMLContent string `json:"yaml"` // Deployment的YAML内容
	}{}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("[CreateDeploymentByYaml] - [ShouldBindJSON] - failed to bind json: %v", err)
		return nil, ecode.ErrRequestParam
	}
	if req.ClusterID <= 0 {
		logrus.Errorf("[CreateDeploymentByYaml] - [ClusterID] - clusterId is invalid: %d", req.ClusterID)
		return nil, ecode.ErrRequestParam
	}
	if req.YAMLContent == "" {
		logrus.Errorf("[CreateDeploymentByYaml] - [YAMLContent] - YAML content is empty")
		return nil, ecode.ErrRequestParam
	}

	return service.Svc.Cluster.CreateDeploymentByYaml(ctx, req.ClusterID, req.YAMLContent)
}

func DeleteDeploymentInClusterID(ctx *gin.Context) (any, error) {
	req := struct {
		DeploymentName string `json:"deploymentName"`
		ClusterID      int    `json:"clusterId"`
		Namespace      string `json:"namespace"`
	}{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		logrus.Errorf("[DeleteDeploymentInClusterID] - [ShouldBindJSON] - failed to bind json: %v", err)
		return nil, ecode.ErrRequestParam
	}
	if req.DeploymentName == "" || req.Namespace == "" {
		logrus.Errorf("[DeleteDeploymentInClusterID] - [DeploymentName/Namespace] - deploymentName or namespace is empty")
		return nil, ecode.ErrRequestParam
	}
	if req.ClusterID <= 0 {
		logrus.Errorf("[DeleteDeploymentInClusterID] - [ClusterID] - clusterId is invalid: %d", req.ClusterID)
		return nil, ecode.ErrRequestParam
	}
	return service.Svc.Cluster.DeleteDeploymentInClusterID(ctx, req.ClusterID, req.Namespace, req.DeploymentName)
}
