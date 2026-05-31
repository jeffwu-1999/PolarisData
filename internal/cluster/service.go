package cluster

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"polarisdata/pkg/api"
	"polarisdata/pkg/db"
	"polarisdata/pkg/plugin"
	"polarisdata/pkg/resource"
)

type ClusterService struct {
	mu sync.Mutex
	db *db.Database
}

func NewClusterService(database *db.Database) *ClusterService {
	return &ClusterService{db: database}
}

func (s *ClusterService) Create(ctx context.Context, req ClusterCreateRequest) (*db.Cluster, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if req.KubeConfig != "" && looksLikeKubeconfigContent(req.KubeConfig) {
		client, err := resource.NewK8sClientFromContent(req.KubeConfig)
		if err != nil {
			return nil, fmt.Errorf("parse kubeconfig: %w", err)
		}
		result := resource.CheckConnectivity(ctx, client)
		if !result.Connected {
			return nil, fmt.Errorf("kubeconfig connectivity check failed: %s", result.Error)
		}
		if result.Permissions != "cluster-admin" {
			return nil, fmt.Errorf("insufficient permissions: %s, cluster-admin required", result.Permissions)
		}
	}

	cluster := &db.Cluster{
		Name:        req.Name,
		Description: req.Description,
		Environment: req.Environment,
		DeployMode:  req.DeployMode,
		Source:      req.Source,
		KubeConfig:  req.KubeConfig,
		Status:      "active",
	}

	if err := s.db.WithContext(ctx).Create(cluster).Error; err != nil {
		return nil, fmt.Errorf("create cluster: %w", err)
	}

	return cluster, nil
}

func looksLikeKubeconfigContent(s string) bool {
	return strings.Contains(s, "apiVersion") && !strings.Contains(s, "/.kube/config")
}

func (s *ClusterService) Get(ctx context.Context, id string) (*db.Cluster, error) {
	var cluster db.Cluster
	if err := s.db.WithContext(ctx).First(&cluster, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("get cluster %s: %w", id, err)
	}
	return &cluster, nil
}

func (s *ClusterService) List(ctx context.Context, pag api.Pagination) (*api.PagedData, error) {
	var clusters []db.Cluster
	offset := (pag.Page - 1) * pag.PageSize

	var total int64
	s.db.WithContext(ctx).Model(&db.Cluster{}).Count(&total)

	if err := s.db.WithContext(ctx).Offset(offset).Limit(pag.PageSize).Find(&clusters).Error; err != nil {
		return nil, fmt.Errorf("list clusters: %w", err)
	}

	return &api.PagedData{
		Items: clusters,
		Pagination: api.Pagination{
			Page:     pag.Page,
			PageSize: pag.PageSize,
			Total:    int(total),
		},
	}, nil
}

func (s *ClusterService) Update(ctx context.Context, id string, req ClusterUpdateRequest) (*db.Cluster, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var cluster db.Cluster
	if err := s.db.WithContext(ctx).First(&cluster, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("get cluster %s: %w", id, err)
	}

	if req.Name != "" {
		cluster.Name = req.Name
	}
	if req.Description != "" {
		cluster.Description = req.Description
	}
	if req.Environment != "" {
		cluster.Environment = req.Environment
	}
	if req.Source != "" {
		cluster.Source = req.Source
	}
	if req.DeployMode != "" {
		cluster.DeployMode = req.DeployMode
	}
	if req.KubeConfig != "" {
		if looksLikeKubeconfigContent(req.KubeConfig) {
			client, err := resource.NewK8sClientFromContent(req.KubeConfig)
			if err != nil {
				return nil, fmt.Errorf("parse kubeconfig: %w", err)
			}
			result := resource.CheckConnectivity(ctx, client)
			if !result.Connected {
				return nil, fmt.Errorf("kubeconfig connectivity check failed: %s", result.Error)
			}
		}
		cluster.KubeConfig = req.KubeConfig
	}

	if err := s.db.WithContext(ctx).Save(&cluster).Error; err != nil {
		return nil, fmt.Errorf("update cluster %s: %w", id, err)
	}

	return &cluster, nil
}

func (s *ClusterService) Delete(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var cluster db.Cluster
	if err := s.db.WithContext(ctx).First(&cluster, "id = ?", id).Error; err != nil {
		return fmt.Errorf("cluster %s not found: %w", id, err)
	}

	if err := s.db.WithContext(ctx).Where("cluster_id = ?", id).Delete(&db.Node{}).Error; err != nil {
		return fmt.Errorf("delete cluster nodes: %w", err)
	}

	if err := s.db.WithContext(ctx).Where("cluster_id = ?", id).Delete(&db.Component{}).Error; err != nil {
		return fmt.Errorf("delete cluster components: %w", err)
	}

	if err := s.db.WithContext(ctx).Delete(&db.Cluster{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("delete cluster %s: %w", id, err)
	}

	return nil
}

type NodeService struct {
	mu sync.Mutex
	db *db.Database
}

func NewNodeService(database *db.Database) *NodeService {
	return &NodeService{db: database}
}

func (s *NodeService) Add(ctx context.Context, req NodeAddRequest) (*db.Node, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var cluster db.Cluster
	if err := s.db.WithContext(ctx).First(&cluster, "id = ?", req.ClusterID).Error; err != nil {
		return nil, fmt.Errorf("cluster %s not found: %w", req.ClusterID, err)
	}

	node := &db.Node{
		ClusterID: req.ClusterID,
		Hostname:  req.Hostname,
		IP:        req.IP,
		Role:      req.Role,
		SSHUser:   req.SSHUser,
		SSHPort:   req.SSHPort,
		CPUCores:  req.CPUCores,
		MemoryMB:  req.MemoryMB,
		DiskGB:    req.DiskGB,
		Status:    "pending",
	}

	if err := s.db.WithContext(ctx).Create(node).Error; err != nil {
		return nil, fmt.Errorf("add node: %w", err)
	}

	node.Status = "ready"
	s.db.WithContext(ctx).Save(node)

	return node, nil
}

func (s *NodeService) Get(ctx context.Context, id string) (*db.Node, error) {
	var node db.Node
	if err := s.db.WithContext(ctx).First(&node, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("get node %s: %w", id, err)
	}
	return &node, nil
}

func (s *NodeService) Remove(ctx context.Context, id string, req NodeRemoveRequest) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !req.Confirm {
		return fmt.Errorf("must confirm node removal by setting confirm=true")
	}

	var node db.Node
	if err := s.db.WithContext(ctx).First(&node, "id = ?", id).Error; err != nil {
		return fmt.Errorf("get node %s: %w", id, err)
	}

	node.Status = "removing"
	s.db.WithContext(ctx).Save(&node)

	if err := s.db.WithContext(ctx).Delete(&node).Error; err != nil {
		return fmt.Errorf("remove node %s: %w", id, err)
	}

	return nil
}

type ComponentControlService struct {
	mu       sync.Mutex
	db       *db.Database
	registry *plugin.Registry
}

func NewComponentControlService(database *db.Database, registry *plugin.Registry) *ComponentControlService {
	return &ComponentControlService{
		db:       database,
		registry: registry,
	}
}

func (s *ComponentControlService) Start(ctx context.Context, req ComponentControlRequest) (api.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	comp, ok := s.registry.Get(req.ComponentName)
	if !ok {
		return api.Fail(fmt.Sprintf("component %s not registered", req.ComponentName)), nil
	}

	var component db.Component
	if err := s.db.WithContext(ctx).First(&component, "cluster_id = ? AND name = ?", req.ClusterID, req.ComponentName).Error; err != nil {
		return api.Fail(fmt.Sprintf("component %s not found in cluster %s", req.ComponentName, req.ClusterID)), nil
	}

	if err := comp.Install(ctx); err != nil {
		component.Status = "failed"
		s.db.WithContext(ctx).Save(&component)
		return api.Fail(fmt.Sprintf("start %s: %v", req.ComponentName, err)), nil
	}

	component.Status = "running"
	s.db.WithContext(ctx).Save(&component)

	return api.OK(component), nil
}

func (s *ComponentControlService) Stop(ctx context.Context, req ComponentControlRequest) (api.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	comp, ok := s.registry.Get(req.ComponentName)
	if !ok {
		return api.Fail(fmt.Sprintf("component %s not registered", req.ComponentName)), nil
	}

	var component db.Component
	if err := s.db.WithContext(ctx).First(&component, "cluster_id = ? AND name = ?", req.ClusterID, req.ComponentName).Error; err != nil {
		return api.Fail(fmt.Sprintf("component %s not found in cluster %s", req.ComponentName, req.ClusterID)), nil
	}

	if err := comp.Uninstall(ctx); err != nil {
		component.Status = "failed"
		s.db.WithContext(ctx).Save(&component)
		return api.Fail(fmt.Sprintf("stop %s: %v", req.ComponentName, err)), nil
	}

	component.Status = "stopped"
	s.db.WithContext(ctx).Save(&component)

	return api.OK(component), nil
}

func (s *ComponentControlService) Restart(ctx context.Context, req ComponentControlRequest) (api.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	comp, ok := s.registry.Get(req.ComponentName)
	if !ok {
		return api.Fail(fmt.Sprintf("component %s not registered", req.ComponentName)), nil
	}

	var component db.Component
	if err := s.db.WithContext(ctx).First(&component, "cluster_id = ? AND name = ?", req.ClusterID, req.ComponentName).Error; err != nil {
		return api.Fail(fmt.Sprintf("component %s not found in cluster %s", req.ComponentName, req.ClusterID)), nil
	}

	if err := comp.Uninstall(ctx); err != nil {
		component.Status = "failed"
		s.db.WithContext(ctx).Save(&component)
		return api.Fail(fmt.Sprintf("restart stop %s: %v", req.ComponentName, err)), nil
	}

	if err := comp.Install(ctx); err != nil {
		component.Status = "failed"
		s.db.WithContext(ctx).Save(&component)
		return api.Fail(fmt.Sprintf("restart start %s: %v", req.ComponentName, err)), nil
	}

	component.Status = "running"
	s.db.WithContext(ctx).Save(&component)

	return api.OK(component), nil
}

func (s *ComponentControlService) Scale(ctx context.Context, req ScaleRequest) (api.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	comp, ok := s.registry.Get(req.ComponentName)
	if !ok {
		return api.Fail(fmt.Sprintf("component %s not registered", req.ComponentName)), nil
	}

	if req.Replicas < 1 {
		return api.Fail("replicas must be >= 1"), nil
	}

	if err := comp.Scale(ctx, req.Replicas); err != nil {
		return api.Fail(fmt.Sprintf("scale %s: %v", req.ComponentName, err)), nil
	}

	return api.OK(map[string]int32{"replicas": req.Replicas}), nil
}

func (s *ComponentControlService) GetStatus(ctx context.Context, req ComponentControlRequest) (api.Response, error) {
	comp, ok := s.registry.Get(req.ComponentName)
	if !ok {
		return api.Fail(fmt.Sprintf("component %s not registered", req.ComponentName)), nil
	}

	status, err := comp.GetStatus(ctx)
	if err != nil {
		return api.Fail(fmt.Sprintf("get status %s: %v", req.ComponentName, err)), nil
	}

	return api.OK(status), nil
}