package cluster

type ClusterCreateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Environment string `json:"environment"`
	DeployMode  string `json:"deploy_mode"`
	Source      string `json:"source"`
	KubeConfig  string `json:"kube_config"`
}

type ClusterUpdateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Environment string `json:"environment"`
	Source      string `json:"source"`
	DeployMode  string `json:"deploy_mode"`
	KubeConfig  string `json:"kube_config"`
}

type NodeAddRequest struct {
	ClusterID string `json:"cluster_id"`
	Hostname  string `json:"hostname"`
	IP        string `json:"ip"`
	Role      string `json:"role"`
	SSHUser   string `json:"ssh_user"`
	SSHPort   int    `json:"ssh_port"`
	CPUCores  int    `json:"cpu_cores"`
	MemoryMB  int    `json:"memory_mb"`
	DiskGB    int    `json:"disk_gb"`
}

type NodeRemoveRequest struct {
	Confirm bool `json:"confirm"`
}

type ComponentControlRequest struct {
	Action        string `json:"action"`
	ComponentName string `json:"component_name"`
	ClusterID     string `json:"cluster_id"`
}

type ScaleRequest struct {
	Replicas      int32  `json:"replicas"`
	ComponentName string `json:"component_name"`
	ClusterID     string `json:"cluster_id"`
}