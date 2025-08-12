package resource

import "flare-admin/db/dao"

func NewPodService(dao *dao.DBTXQuery) *PodService {
	return &PodService{
		dao: dao,
	}
}

func NewDeploymentService(dao *dao.DBTXQuery) *DeploymentService {
	return &DeploymentService{
		dao: dao,
	}
}
