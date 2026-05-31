package monitor

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"polarisdata/pkg/api"
	"polarisdata/pkg/db"
)

type HealthState string

const (
	HealthStateHealthy HealthState = "healthy"
	HealthStateWarning HealthState = "warning"
	HealthStateError   HealthState = "error"
	HealthStateUnknown HealthState = "unknown"
)

type MonitorService struct {
	db *db.Database
}

func NewMonitorService(database *db.Database) *MonitorService {
	return &MonitorService{db: database}
}

func (s *MonitorService) GetComponentHealthStatus(ctx context.Context, clusterID string, componentName string) (HealthState, error) {
	var component db.Component
	if err := s.db.WithContext(ctx).Where("cluster_id = ? AND name = ?", clusterID, componentName).First(&component).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return HealthStateUnknown, fmt.Errorf("component %s not found in cluster %s", componentName, clusterID)
		}
		return HealthStateUnknown, fmt.Errorf("query component health: %w", err)
	}
	return HealthState(component.HealthState), nil
}

func (s *MonitorService) GetClusterHealthOverview(ctx context.Context, clusterID string) (*ClusterHealthOverviewResponse, error) {
	var components []db.Component
	if err := s.db.WithContext(ctx).Where("cluster_id = ?", clusterID).Find(&components).Error; err != nil {
		return nil, fmt.Errorf("query cluster components: %w", err)
	}

	componentMap := make(map[string]HealthState)
	overallStatus := HealthStateHealthy

	for _, comp := range components {
		state := HealthState(comp.HealthState)
		componentMap[comp.Name] = state

		switch state {
		case HealthStateError:
			overallStatus = HealthStateError
		case HealthStateWarning:
			if overallStatus != HealthStateError {
				overallStatus = HealthStateWarning
			}
		case HealthStateUnknown:
			if overallStatus == HealthStateHealthy {
				overallStatus = HealthStateWarning
			}
		}
	}

	return &ClusterHealthOverviewResponse{
		ClusterID:     clusterID,
		Components:    componentMap,
		OverallStatus: overallStatus,
		Timestamp:     time.Now().Unix(),
	}, nil
}

type ClusterHealthOverviewResponse struct {
	ClusterID     string                 `json:"cluster_id"`
	Components    map[string]HealthState `json:"components"`
	OverallStatus HealthState            `json:"overall_status"`
	Timestamp     int64                  `json:"timestamp"`
}

func (s *MonitorService) GetComponentMetrics(ctx context.Context, clusterID string, componentName string) (map[string]interface{}, error) {
	var component db.Component
	if err := s.db.WithContext(ctx).Where("cluster_id = ? AND name = ?", clusterID, componentName).First(&component).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("component %s not found in cluster %s", componentName, clusterID)
		}
		return nil, fmt.Errorf("query component: %w", err)
	}

	metrics := map[string]interface{}{
		"component":    component.Name,
		"version":      component.Version,
		"health_state": component.HealthState,
		"status":       component.Status,
		"timestamp":    time.Now().Unix(),
	}

	return metrics, nil
}

func (s *MonitorService) GetServiceProcesses(ctx context.Context, clusterID string, componentName string) ([]db.ServiceProcess, error) {
	var processes []db.ServiceProcess
	if err := s.db.WithContext(ctx).Where("cluster_id = ? AND component = ?", clusterID, componentName).Find(&processes).Error; err != nil {
		return nil, fmt.Errorf("query service processes: %w", err)
	}
	return processes, nil
}

func (s *MonitorService) RegisterRoutes(r *chi.Mux) {
	r.Route("/api/v1/monitor/{clusterID}", func(r chi.Router) {
		r.Get("/health", s.handleClusterHealthOverview)
		r.Get("/health/{componentName}", s.handleComponentHealthStatus)
		r.Get("/metrics/{componentName}", s.handleComponentMetrics)
		r.Get("/processes/{componentName}", s.handleServiceProcesses)
	})
}

func (s *MonitorService) handleClusterHealthOverview(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	overview, err := s.GetClusterHealthOverview(r.Context(), clusterID)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(overview))
}

func (s *MonitorService) handleComponentHealthStatus(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	componentName := chi.URLParam(r, "componentName")
	state, err := s.GetComponentHealthStatus(r.Context(), clusterID, componentName)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(map[string]interface{}{
		"component": componentName,
		"state":     state,
	}))
}

func (s *MonitorService) handleComponentMetrics(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	componentName := chi.URLParam(r, "componentName")
	metrics, err := s.GetComponentMetrics(r.Context(), clusterID, componentName)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(metrics))
}

func (s *MonitorService) handleServiceProcesses(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	componentName := chi.URLParam(r, "componentName")
	processes, err := s.GetServiceProcesses(r.Context(), clusterID, componentName)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	pagination := api.ParsePagination(r)
	api.WriteJSON(w, http.StatusOK, api.OK(api.PagedData{
		Items:      processes,
		Pagination: pagination,
	}))
}