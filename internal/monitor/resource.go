package monitor

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"polarisdata/pkg/api"
	"polarisdata/pkg/db"
)

type ResourceMonitorService struct {
	db *db.Database
}

func NewResourceMonitorService(database *db.Database) *ResourceMonitorService {
	return &ResourceMonitorService{db: database}
}

type ResourceOverview struct {
	TotalCPU         float64 `json:"total_cpu"`
	TotalMemoryMB    float64 `json:"total_memory_mb"`
	TotalDiskGB      float64 `json:"total_disk_gb"`
	TotalNetworkMbps float64 `json:"total_network_mbps"`
	UsedCPU          float64 `json:"used_cpu"`
	UsedMemoryMB     float64 `json:"used_memory_mb"`
	UsedDiskGB       float64 `json:"used_disk_gb"`
	UsedNetworkMbps  float64 `json:"used_network_mbps"`
	CPUPct           float64 `json:"cpu_pct"`
	MemoryPct        float64 `json:"memory_pct"`
	DiskPct          float64 `json:"disk_pct"`
	NetworkPct       float64 `json:"network_pct"`
}

type NodeResource struct {
	NodeID      string `json:"node_id"`
	Hostname    string `json:"hostname"`
	IP          string `json:"ip"`
	CPUPct      string `json:"cpu_pct"`
	MemoryPct   string `json:"memory_pct"`
	DiskPct     string `json:"disk_pct"`
	NetworkMbps string `json:"network_mbps"`
	Status      string `json:"status"`
}

type ResourceHistoryPoint struct {
	Timestamp int64   `json:"timestamp"`
	Value     float64 `json:"value"`
}

type ComponentResourceUsage struct {
	ComponentName string  `json:"component_name"`
	CPU           float64 `json:"cpu"`
	MemoryMB      float64 `json:"memory_mb"`
	DiskGB        float64 `json:"disk_gb"`
}

func (s *ResourceMonitorService) GetClusterResourceOverview(ctx context.Context, clusterID string) (*ResourceOverview, error) {
	var nodes []db.Node
	if err := s.db.WithContext(ctx).Where("cluster_id = ?", clusterID).Find(&nodes).Error; err != nil {
		return nil, fmt.Errorf("query nodes: %w", err)
	}

	if len(nodes) == 0 {
		return nil, fmt.Errorf("cluster %s has no nodes", clusterID)
	}

	var totalCPU, totalMemory, totalDisk int
	for _, n := range nodes {
		totalCPU += n.CPUCores
		totalMemory += n.MemoryMB
		totalDisk += n.DiskGB
	}

	var metrics []db.ResourceMetric
	now := time.Now().Unix()
	window := now - 300
	if err := s.db.WithContext(ctx).
		Where("cluster_id = ? AND timestamp >= ?", clusterID, window).
		Find(&metrics).Error; err != nil {
		return nil, fmt.Errorf("query metrics: %w", err)
	}

	usedCPU := 0.0
	usedMemory := 0.0
	usedDisk := 0.0
	usedNetwork := 0.0
	for _, m := range metrics {
		switch m.Metric {
		case "cpu_used":
			usedCPU += m.Value
		case "memory_used":
			usedMemory += m.Value
		case "disk_used":
			usedDisk += m.Value
		case "network_used":
			usedNetwork += m.Value
		}
	}

	totalCPUF := float64(totalCPU)
	totalMemoryF := float64(totalMemory)
	totalDiskF := float64(totalDisk)
	totalNetworkF := float64(10000)

	var cpuPct, memoryPct, diskPct, networkPct float64
	if totalCPUF > 0 {
		cpuPct = usedCPU / totalCPUF * 100
	}
	if totalMemoryF > 0 {
		memoryPct = usedMemory / totalMemoryF * 100
	}
	if totalDiskF > 0 {
		diskPct = usedDisk / totalDiskF * 100
	}
	if totalNetworkF > 0 {
		networkPct = usedNetwork / totalNetworkF * 100
	}

	return &ResourceOverview{
		TotalCPU:         totalCPUF,
		TotalMemoryMB:    totalMemoryF,
		TotalDiskGB:      totalDiskF,
		TotalNetworkMbps: totalNetworkF,
		UsedCPU:          usedCPU,
		UsedMemoryMB:     usedMemory,
		UsedDiskGB:       usedDisk,
		UsedNetworkMbps:  usedNetwork,
		CPUPct:           cpuPct,
		MemoryPct:        memoryPct,
		DiskPct:          diskPct,
		NetworkPct:       networkPct,
	}, nil
}

func (s *ResourceMonitorService) GetNodeResourceDetail(ctx context.Context, clusterID string, nodeID string) (*NodeResource, error) {
	var node db.Node
	if err := s.db.WithContext(ctx).Where("cluster_id = ? AND id = ?", clusterID, nodeID).First(&node).Error; err != nil {
		return nil, fmt.Errorf("query node: %w", err)
	}

	var metrics []db.ResourceMetric
	now := time.Now().Unix()
	window := now - 300
	if err := s.db.WithContext(ctx).
		Where("cluster_id = ? AND node_id = ? AND timestamp >= ?", clusterID, nodeID, window).
		Find(&metrics).Error; err != nil {
		return nil, fmt.Errorf("query metrics: %w", err)
	}

	cpuPct := "0%"
	memoryPct := "0%"
	diskPct := "0%"
	networkMbps := "0"
	for _, m := range metrics {
		switch m.Metric {
		case "cpu_pct":
			cpuPct = fmt.Sprintf("%.1f%%", m.Value)
		case "memory_pct":
			memoryPct = fmt.Sprintf("%.1f%%", m.Value)
		case "disk_pct":
			diskPct = fmt.Sprintf("%.1f%%", m.Value)
		case "network_mbps":
			networkMbps = fmt.Sprintf("%.1f", m.Value)
		}
	}

	return &NodeResource{
		NodeID:      node.ID,
		Hostname:    node.Hostname,
		IP:          node.IP,
		CPUPct:      cpuPct,
		MemoryPct:   memoryPct,
		DiskPct:     diskPct,
		NetworkMbps: networkMbps,
		Status:      node.Status,
	}, nil
}

func (s *ResourceMonitorService) GetResourceHistory(ctx context.Context, clusterID string, nodeID string, metric string, duration string) ([]ResourceHistoryPoint, error) {
	dur, err := parseDuration(duration)
	if err != nil {
		return nil, fmt.Errorf("invalid duration: %w", err)
	}

	now := time.Now().Unix()
	window := now - int64(dur.Seconds())

	query := s.db.WithContext(ctx).
		Where("cluster_id = ? AND metric = ? AND timestamp >= ?", clusterID, metric, window)

	if nodeID != "" {
		query = query.Where("node_id = ?", nodeID)
	}

	var metrics []db.ResourceMetric
	if err := query.Order("timestamp asc").Find(&metrics).Error; err != nil {
		return nil, fmt.Errorf("query metrics: %w", err)
	}

	points := make([]ResourceHistoryPoint, 0, len(metrics))
	for _, m := range metrics {
		points = append(points, ResourceHistoryPoint{
			Timestamp: m.Timestamp,
			Value:     m.Value,
		})
	}

	return points, nil
}

func (s *ResourceMonitorService) GetComponentResourceUsage(ctx context.Context, clusterID string) ([]ComponentResourceUsage, error) {
	var components []db.Component
	if err := s.db.WithContext(ctx).Where("cluster_id = ?", clusterID).Find(&components).Error; err != nil {
		return nil, fmt.Errorf("query components: %w", err)
	}

	usages := make([]ComponentResourceUsage, 0, len(components))
	for _, comp := range components {
		var metrics []db.ResourceMetric
		now := time.Now().Unix()
		window := now - 300
		if err := s.db.WithContext(ctx).
			Where("cluster_id = ? AND node_id IN (?) AND timestamp >= ?", clusterID, comp.NodeIDs, window).
			Find(&metrics).Error; err != nil {
			continue
		}

		var cpuUsed, memoryUsed, diskUsed float64
		for _, m := range metrics {
			switch m.Metric {
			case "cpu_used":
				cpuUsed += m.Value
			case "memory_used":
				memoryUsed += m.Value
			case "disk_used":
				diskUsed += m.Value
			}
		}

		usages = append(usages, ComponentResourceUsage{
			ComponentName: comp.Name,
			CPU:           cpuUsed,
			MemoryMB:      memoryUsed,
			DiskGB:        diskUsed,
		})
	}

	return usages, nil
}

func (s *ResourceMonitorService) RegisterRoutes(r chi.Router) {
	r.Route("/monitor/resource", func(r chi.Router) {
		r.Get("/overview/{clusterID}", s.handleGetClusterResourceOverview)
		r.Get("/node/{clusterID}/{nodeID}", s.handleGetNodeResourceDetail)
		r.Get("/history/{clusterID}", s.handleGetResourceHistory)
		r.Get("/components/{clusterID}", s.handleGetComponentResourceUsage)
	})
}

func (s *ResourceMonitorService) handleGetClusterResourceOverview(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	ctx := r.Context()

	overview, err := s.GetClusterResourceOverview(ctx, clusterID)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(overview))
}

func (s *ResourceMonitorService) handleGetNodeResourceDetail(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	nodeID := chi.URLParam(r, "nodeID")
	ctx := r.Context()

	detail, err := s.GetNodeResourceDetail(ctx, clusterID, nodeID)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(detail))
}

func (s *ResourceMonitorService) handleGetResourceHistory(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	nodeID := r.URL.Query().Get("node_id")
	metric := r.URL.Query().Get("metric")
	duration := r.URL.Query().Get("duration")
	if metric == "" {
		metric = "cpu_pct"
	}
	if duration == "" {
		duration = "1h"
	}
	ctx := r.Context()

	points, err := s.GetResourceHistory(ctx, clusterID, nodeID, metric, duration)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(points))
}

func (s *ResourceMonitorService) handleGetComponentResourceUsage(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	ctx := r.Context()

	usages, err := s.GetComponentResourceUsage(ctx, clusterID)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(usages))
}

func parseDuration(s string) (time.Duration, error) {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("parse duration %s: %w", s, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("duration must be positive")
	}
	return d, nil
}