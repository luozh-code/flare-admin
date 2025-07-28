package model

type ClusterModel struct {
	ID          int             `json:"id"`
	Name        string          `json:"name"`
	Type        string          `json:"type"`
	Status      string          `json:"status"`
	KubeVersion string          `json:"kube_version"`
	Nodes       []NodeDescModel `json:"node"`
}

type ClusterInfo struct {
	ID          int             `json:"id"`
	Name        string          `json:"name"`
	Type        string          `json:"type"`
	Status      string          `json:"status"`
	KubeVersion string          `json:"kube_version"`
	Nodes       []NodeDescModel `json:"node"`
	NameSpaces  []NameSpaceInfo `json:"namespaces"`
}

type ClusterMetaInfo struct {
	ClusterModel ClusterModel    `json:"cluster_model"`
	NameSpaces   []NameSpaceInfo `json:"namespaces"`
}

type NameSpaceInfo struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type NodeDescModel struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Role    string `json:"role"`
	IP      string `json:"ip"`
	Version string `json:"version"`
}

type AddClusterResponse struct {
	Message string `json:"message"`
}

type DeleteClusterResponse struct {
	Message string `json:"message"`
}

type ClusterResourceRatioModel struct {
	ResourceRatioMap map[string]ResourceRatio `json:"resource_ratio_map"`
}

type ResourceRatio struct {
	Used  float64 `json:"used"`
	Total float64 `json:"total"`
	Unit  string  `json:"unit"`
}
