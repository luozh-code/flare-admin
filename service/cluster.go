package service

import (
	"errors"
	"flare-admin/db/sqlc/cluster"
	"flare-admin/ecode"
	"flare-admin/http/model"
	"flare-admin/service/external/k8s/clientset"
	"flare-admin/service/external/k8s/facade"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sirupsen/logrus"
)

func (s *Service) GetAllClusterByType(ctx *gin.Context, clusterType string) ([]model.ClusterModel, error) {
	clusters, err := s.dao.Cluster.SelectAllClusterInfo(ctx, clusterType)
	if err != nil {
		return nil, err
	}
	res := make([]model.ClusterModel, 0, len(clusters))
	for _, each := range clusters {
		nodes, err := facade.GetNodesByClusterName(each.Name)
		if err != nil {
			logrus.Errorf("[GetAllClusterByType] - [GetNodesByClusterName] - failed to get nodes for cluster %s: %v", each.Name, err)
			continue
		}
		res = append(res, model.ClusterModel{
			Name:  each.Name,
			Type:  each.ClusterType,
			Nodes: nodes,
		})

	}
	return res, nil
}

func (s *Service) AddClusterConfig(ctx *gin.Context, name, kubeconfig, clusterType string) (model.AddClusterResponse, error) {
	// 1. 通过kubeconfig内容直接创建clientset  2. 使用clientset校验连接性，并获取集群的版本信息
	versionInfo, err := clientset.AddClientsetFromBytes(name, []byte(kubeconfig))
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
		delete(clientset.Map, name)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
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
