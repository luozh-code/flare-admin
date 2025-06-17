package model

type ClusterModel struct {
	Name        string          `json:"name"`
	Type        string          `json:"type"`
	Status      string          `json:"status"`
	KubeVersion string          `json:"kube_version"`
	Nodes       []NodeDescModel `json:"node"`
}

type NodeDescModel struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Role   string `json:"role"`
	IP     string `json:"ip"`
}

type AddClusterResponse struct {
	Message string `json:"message"`
}

type DeleteClusterResponse struct {
	Message string `json:"message"`
}
