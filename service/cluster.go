	package service

	import (
		"context"
		"errors"
		"flare-admin/db/sqlc/cluster"
		"flare-admin/ecode"
		"flare-admin/http/model"
		"flare-admin/service/external/k8s/clientset"
		"github.com/gin-gonic/gin"
		"github.com/jackc/pgx/v5/pgconn"
		"github.com/sirupsen/logrus"
		corev1 "k8s.io/api/core/v1"
		v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	)

	// getNodesByClusterName 获取指定K8s集群中的所有Node信息
	func (s *Service) getNodesByClusterName(clusterType, clusterName string) ([]model.NodeDescModel, error) {
		// clusterName 用于获取对应的clientset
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
