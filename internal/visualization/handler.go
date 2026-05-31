package visualization

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/go-chi/chi/v5"
	"polarisdata/pkg/api"
	"polarisdata/pkg/db"
)

type VisualizationService struct {
	db *db.Database
}

func NewVisualizationService(database *db.Database) *VisualizationService {
	return &VisualizationService{db: database}
}

func (s *VisualizationService) RegisterRoutes(r chi.Router) {
	r.Route("/api/v1/clusters/{clusterID}/visualization", func(sub chi.Router) {
		sub.Post("/ui", s.handleRegisterComponentUI)
		sub.Get("/ui", s.handleGetComponentUIs)
		sub.Get("/ui/{componentName}/proxy/{path}", s.handleProxyComponentUI)
		sub.Get("/embedded/{componentName}", s.handleGetEmbeddedVisualization)
		sub.Post("/spark/submit", s.handleSparkSubmit)
		sub.Post("/flink/submit", s.handleFlinkSubmit)
		sub.Post("/starrocks/sql", s.handleStarRocksSQL)
	})
}

type EmbeddedData struct {
	ComponentName string      `json:"component_name"`
	Type          string      `json:"type"`
	Data          interface{} `json:"data"`
}

func (s *VisualizationService) RegisterComponentUI(ctx context.Context, clusterID, componentName, uiURL string) (*db.ComponentUI, error) {
	entry := db.ComponentUI{
		ClusterID:     clusterID,
		ComponentName: componentName,
		URL:           uiURL,
	}
	if err := s.db.WithContext(ctx).Create(&entry).Error; err != nil {
		return nil, fmt.Errorf("register component ui: %w", err)
	}
	return &entry, nil
}

func (s *VisualizationService) GetComponentUIs(ctx context.Context, clusterID string) ([]db.ComponentUI, error) {
	var entries []db.ComponentUI
	if err := s.db.WithContext(ctx).Where("cluster_id = ?", clusterID).Find(&entries).Error; err != nil {
		return nil, fmt.Errorf("get component uis: %w", err)
	}
	return entries, nil
}

func (s *VisualizationService) ProxyComponentUI(ctx context.Context, clusterID, componentName, path string) (*httputil.ReverseProxy, error) {
	var entry db.ComponentUI
	if err := s.db.WithContext(ctx).Where("cluster_id = ? AND component_name = ?", clusterID, componentName).First(&entry).Error; err != nil {
		return nil, fmt.Errorf("find component ui for proxy: %w", err)
	}

	target, err := url.Parse(entry.URL)
	if err != nil {
		return nil, fmt.Errorf("parse component url: %w", err)
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		req.URL.Path = path
		req.Host = target.Host
	}

	return proxy, nil
}

func (s *VisualizationService) GetEmbeddedVisualization(ctx context.Context, clusterID, componentName string) (*EmbeddedData, error) {
	var entry db.ComponentUI
	if err := s.db.WithContext(ctx).Where("cluster_id = ? AND component_name = ?", clusterID, componentName).First(&entry).Error; err != nil {
		return nil, fmt.Errorf("find component ui for embedded: %w", err)
	}

	data := EmbeddedData{
		ComponentName: componentName,
		Type:          "iframe",
		Data: map[string]string{
			"url":         entry.URL,
			"description": entry.Description,
		},
	}
	return &data, nil
}

func (s *VisualizationService) handleRegisterComponentUI(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")

	var req struct {
		ComponentName string `json:"component_name"`
		URL           string `json:"url"`
		Description   string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail(fmt.Sprintf("invalid request body: %v", err)))
		return
	}
	if req.ComponentName == "" || req.URL == "" {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("component_name and url are required"))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	entry, err := s.RegisterComponentUI(ctx, clusterID, req.ComponentName, req.URL)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	if req.Description != "" {
		entry.Description = req.Description
		s.db.WithContext(ctx).Save(entry)
	}

	api.WriteJSON(w, http.StatusOK, api.OK(entry))
}

func (s *VisualizationService) handleGetComponentUIs(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	entries, err := s.GetComponentUIs(ctx, clusterID)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(entries))
}

func (s *VisualizationService) handleProxyComponentUI(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	componentName := chi.URLParam(r, "componentName")
	path := chi.URLParam(r, "path")

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	proxy, err := s.ProxyComponentUI(ctx, clusterID, componentName, path)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	proxy.ServeHTTP(w, r)
}

func (s *VisualizationService) handleGetEmbeddedVisualization(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	componentName := chi.URLParam(r, "componentName")

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	data, err := s.GetEmbeddedVisualization(ctx, clusterID, componentName)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(data))
}

func (s *VisualizationService) handleSparkSubmit(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	var req struct {
		JarPath    string `json:"jar_path"`
		MainClass  string `json:"main_class"`
		Args       string `json:"args"`
		ExecutorMem string `json:"executor_memory"`
		ExecutorCores int  `json:"executor_cores"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	task := db.DeployTask{
		ClusterID: clusterID,
		TaskType:  "spark_submit",
		Status:    "submitted",
		StartedAt: time.Now().Unix(),
		LogOutput: fmt.Sprintf("spark-submit --class %s --executor-memory %s --executor-cores %d %s %s", req.MainClass, req.ExecutorMem, req.ExecutorCores, req.JarPath, req.Args),
	}
	if err := s.db.WithContext(r.Context()).Create(&task).Error; err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(map[string]string{
		"task_id": task.ID,
		"status":  "submitted",
	}))
}

func (s *VisualizationService) handleFlinkSubmit(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	var req struct {
		JarPath    string `json:"jar_path"`
		JobName    string `json:"job_name"`
		Parallelism int   `json:"parallelism"`
		Args       string `json:"args"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	task := db.DeployTask{
		ClusterID: clusterID,
		TaskType:  "flink_submit",
		Status:    "submitted",
		StartedAt: time.Now().Unix(),
		LogOutput: fmt.Sprintf("flink run -p %d -c %s %s %s", req.Parallelism, req.JobName, req.JarPath, req.Args),
	}
	if err := s.db.WithContext(r.Context()).Create(&task).Error; err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(map[string]string{
		"task_id": task.ID,
		"status":  "submitted",
	}))
}

func (s *VisualizationService) handleStarRocksSQL(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	var req struct {
		SQL string `json:"sql"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	task := db.DeployTask{
		ClusterID: clusterID,
		TaskType:  "starrocks_sql",
		Status:    "submitted",
		StartedAt: time.Now().Unix(),
		LogOutput: req.SQL,
	}
	if err := s.db.WithContext(r.Context()).Create(&task).Error; err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(map[string]string{
		"task_id": task.ID,
		"status":  "submitted",
	}))
}