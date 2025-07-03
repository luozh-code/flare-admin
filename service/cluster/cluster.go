package cluster

import (
	"context"
	"errors"
	"flare-admin/db/dao"
	"flare-admin/db/sqlc/cluster"
	"flare-admin/ecode"
	"flare-admin/http/model"
	"flare-admin/http/model/k8sresource"
	"flare-admin/service/cluster/resource"
	"flare-admin/service/dto/k8s"
	"flare-admin/service/external/k8s/clientset"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sirupsen/logrus"
	corev1 "k8s.io/api/core/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// Service 处理所有和集群、集群资源相关的操作
type Service struct {
	dao        *dao.DBTXQuery
	Pod        *resource.PodService
	Deployment *resource.DeploymentService
}

func New(dao *dao.DBTXQuery) *Service {
	return &Service{
		dao:        dao,
		Pod:        resource.NewPodService(dao),
		Deployment: &resource.DeploymentService{},
	}
}

// getNodesByClusterName 获取指定K8s集群中的所有Node信息
func (s *Service) getNodesByClusterName(clusterType, clusterName string) ([]model.NodeDescModel, error) {
	// clusterName 用于获取对应的clientset
	cs, err := s.getClientset(clusterType, clusterName)
	if err != nil {
		logrus.Errorf("[getNodesByClusterName] - [GetClientset] - failed to get clientset for cluster %s of type %s: %v", clusterName, clusterType, err)
		return nil, err
	}

	nodeList, err := cs.CoreV1().Nodes().List(context.Background(), v1.ListOptions{})
	if err != nil {
		return nil, err
	}
	res := make([]model.NodeDescModel, 0, len(nodeList.Items))
	for _, nodeItem := range nodeList.Items {
		statusType := nodeItem.Status.Conditions[len(nodeItem.Status.Conditions)-1].Type
		status := "Unknown"
		if statusType == corev1.NodeReady {
			status = "Ready"
		} else {
			status = "NotReady"
		}
		role := "worker"
		if _, ok := nodeItem.Labels["node-role.kubernetes.io/control-plane"]; ok {
			role = "control-plane"
		}

		res = append(res, model.NodeDescModel{
			Name:   nodeItem.Name,
			Status: status,
			Role:   role,
			IP:     nodeItem.Status.Addresses[0].Address,
		})
	}
	return res, nil
}

func (s *Service) loadCluster(clusterName, clusterType string) error {
	res, err := s.dao.Cluster.SelectSingleClusterInfo(context.Background(), cluster.SelectSingleClusterInfoParams{
		Name:        clusterName,
		Clustertype: clusterType,
	})
	if err != nil {
		return err
	}
	_, err = clientset.AddClientsetFromBytes(clusterType, clusterName, []byte(res.Kubeconfig))
	return err
}

func (s *Service) GetAllClusterByType(ctx *gin.Context, clusterType string) ([]model.ClusterModel, error) {
	clusters, err := s.dao.Cluster.SelectAllClusterInfo(ctx, clusterType)
	if err != nil {
		logrus.Errorf("[GetAllClusterByType] - [SelectAllClusterInfo] - failed to select all cluster info for type %s: %v", clusterType, err)
		return nil, err
	}
	res := make([]model.ClusterModel, 0, len(clusters))
	for _, each := range clusters {
		nodes, err := s.getNodesByClusterName(clusterType, each.Name)
		if err != nil {
			logrus.Errorf("[GetAllClusterByType] - [GetNodesByClusterName] - failed to get nodes for cluster %s: %v", each.Name, err)
			continue
		}
		res = append(res, model.ClusterModel{
			ID:          int(each.ID),
			Name:        each.Name,
			Type:        each.ClusterType,
			Status:      each.Status,
			KubeVersion: each.KubeVersion,
			Nodes:       nodes,
		})

	}
	return res, nil
}

func (s *Service) AddClusterConfig(ctx *gin.Context, name, kubeconfig, clusterType string) (model.AddClusterResponse, error) {
	// 1. 通过kubeconfig内容直接创建clientset  2. 使用clientset校验连接性，并获取集群的版本信息
	versionInfo, err := clientset.AddClientsetFromBytes(clusterType, name, []byte(kubeconfig))
	if err != nil {
		logrus.Errorf("[AddClusterConfig] - [AddClientsetFromBytes] - failed to add clientset for cluster %s: %v", name, err)
		return model.AddClusterResponse{
			Message: "无法添加",
		}, err
	}

	err = s.dao.Cluster.AddClusterConfig(ctx, cluster.AddClusterConfigParams{
		Clustertype: clusterType,
		Status:      "Ready",
		Name:        name,
		Kubeconfig:  kubeconfig,
		Kubeversion: versionInfo,
	})
	if err != nil {
		logrus.Errorf("[AddClusterConfig] - [AddClusterConfig] - failed to add cluster config for %s: %v", name, err)
		// 回滚map中的clientset
		_ = clientset.DeleteMapKey(clientset.BuildMapKey(clusterType, name))
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == ecode.ErrPgUniqueKey.String() {
			err = ecode.ErrClusterNameExists
		}
		return model.AddClusterResponse{
			Message: "添加错误",
		}, err
	}
	return model.AddClusterResponse{Message: model.SuccessMessage}, nil
}

func (s *Service) DeleteClusterConfig(ctx *gin.Context, clusterType, name string) (model.DeleteClusterResponse, error) {
	// TODO: 实现删除逻辑
	return model.DeleteClusterResponse{
		Message: "未实现",
	}, nil
}

func (s *Service) GetClusterByID(ctx *gin.Context, clusterID int) (model.ClusterMetaInfo, error) {
	clusterInfo, err := s.dao.Cluster.SelectSingleClusterConfigByID(ctx, int32(clusterID))
	if err != nil {
		logrus.Errorf("[GetClusterByID] - [SelectSingleClusterConfigByID] - failed to select cluster by ID %d: %v", clusterID, err)
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ClusterMetaInfo{}, ecode.ErrClusterNotExists
		}
		return model.ClusterMetaInfo{}, err
	}
	res := model.ClusterMetaInfo{}
	// 获取该集群的node列表
	nodes, err := s.getNodesByClusterName(clusterInfo.ClusterType, clusterInfo.Name)
	if err != nil {
		logrus.Errorf("[GetClusterByID] - 获取节点node列表失败: %v", err)
		return model.ClusterMetaInfo{}, err
	}
	res.ClusterModel.Nodes = nodes

	// TODO: 获取该集群的命名空间
	cs, err := s.getClientset(clusterInfo.ClusterType, clusterInfo.Name)
	if err != nil {
		logrus.Errorf("[GetClusterByID] - [GetClientset] - failed to get clientset for cluster %s of type %s: %v", clusterInfo.Name, clusterInfo.ClusterType, err)
		return model.ClusterMetaInfo{}, err
	}
	list, err := cs.CoreV1().Namespaces().List(ctx, v1.ListOptions{})
	if err != nil {
		logrus.Errorf("[GetClusterByID] - [ListNamespaces] - failed to list namespaces for cluster %s: %v", clusterInfo.Name, err)
		return model.ClusterMetaInfo{}, err
	}
	for _, ns := range list.Items {
		res.NameSpaces = append(res.NameSpaces, model.NameSpaceInfo{
			Name: ns.Name,
		})
	}

	return res, nil
}

func (s *Service) CreatePodInClusterID(ctx *gin.Context, clusterID int, namespace string, pod k8sresource.PodInfo) (string, error) {
	// 1. 获取集群信息
	clusterInfo, err := s.dao.Cluster.SelectSingleClusterConfigByID(ctx, int32(clusterID))
	if err != nil {
		logrus.Errorf("[CreatePodInClusterID] - [SelectSingleClusterConfigByID] - failed to select cluster config by ID %d: %v", clusterID, err)
		return "", err
	}

	// 2. 获取clientset
	cs, err := s.getClientset(clusterInfo.ClusterType, clusterInfo.Name)
	if err != nil {
		logrus.Errorf("[CreatePodInClusterID] - [GetClientset] - failed to get clientset for cluster %s of type %s: %v", clusterInfo.Name, clusterInfo.ClusterType, err)
		return "", ecode.ErrClusterNotExists
	}

	// 3. 转换pod信息并创建
	k8sPod := k8s.TransferPodModelToPod(&pod)
	_, err = cs.CoreV1().Pods(namespace).Create(ctx, k8sPod, v1.CreateOptions{})
	if err != nil {
		logrus.Errorf("[CreatePodInClusterID] - [Create] - failed to create pod in cluster %s: %v", clusterInfo.Name, err)
		return "", ecode.ErrCreateResource
	}
	return model.SuccessMessage, nil
}

/*
getCLientset 通过clusterType和clusterName获取对应的kubernetes.Clientset
获取过程是懒加载的，首先尝试从内存中获取，若不存在，则从数据库中存储的kubeconfig中的获取，并存于map中

注：该方法是线程安全的
*/
func (s *Service) getClientset(clusterType, clusterName string) (*kubernetes.Clientset, error) {
	key := clientset.BuildMapKey(clusterType, clusterName)
	cs, err := clientset.GetClientset(key)
	if errors.Is(err, ecode.ErrClusterNotExists) {
		if err = s.loadCluster(clusterName, clusterType); err != nil {
			return nil, err
		}
	}
	// 再次尝试获取
	cs, err = clientset.GetClientset(key)
	if err != nil {
		return nil, err
	}
	return cs, nil
}

func (s *Service) LoadClusterConfigFromDB(ctx *gin.Context, clusterID int32) (string, error) {
	info, err := s.dao.Cluster.SelectSingleClusterConfigByID(ctx, clusterID)
	if err != nil {
		logrus.Errorf("[LoadClusterConfigFromDB] - [GetClusterByID] - failed to get cluster by ID %d: %v", clusterID, err)
		return "", err
	}
	return clientset.AddClientsetFromBytes(info.ClusterType, info.Name, []byte(info.Kubeconfig))
}
