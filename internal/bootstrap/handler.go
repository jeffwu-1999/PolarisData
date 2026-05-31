package bootstrap

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"polarisdata/pkg/api"
	"polarisdata/pkg/db"
	"polarisdata/pkg/resource"
)

type AgentModeCallback interface {
	RunAgentLoop()
	RemoveDB()
}

type BootstrapHandler struct {
	db     *db.Database
	server *http.Server
	app    AgentModeCallback
}

func NewBootstrapHandler(database *db.Database, srv *http.Server, app AgentModeCallback) *BootstrapHandler {
	return &BootstrapHandler{
		db:     database,
		server: srv,
		app:    app,
	}
}

func (h *BootstrapHandler) HandleLocalDiscovery(w http.ResponseWriter, r *http.Request) {
	result := LocalDiscovery(r.Context())
	api.WriteJSON(w, http.StatusOK, api.OK(result))
}

func (h *BootstrapHandler) HandleSSHCheck(w http.ResponseWriter, r *http.Request) {
	var req SSHCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}
	result := SSHConnectivityCheck(r.Context(), req)
	api.WriteJSON(w, http.StatusOK, api.OK(result))
}

func (h *BootstrapHandler) HandleBootstrapConnectivity(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kubeconfig string `json:"kubeconfig"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	client, err := resource.NewK8sClientFromContent(req.Kubeconfig)
	if err != nil {
		api.WriteJSON(w, http.StatusOK, api.OK(resource.ConnectivityResult{
			Connected:   false,
			Permissions: "unknown",
			NodeCount:   0,
			Error:       fmt.Sprintf("parse kubeconfig: %v", err),
		}))
		return
	}

	result := resource.CheckConnectivity(r.Context(), client)
	api.WriteJSON(w, http.StatusOK, api.OK(result))
}

func (h *BootstrapHandler) HandleBootstrapDump(w http.ResponseWriter, r *http.Request) {
	var clusters []db.Cluster
	var nodes []db.Node
	var components []db.Component
	var deployTasks []db.DeployTask
	var configVersions []db.ConfigVersion
	var alertRules []db.AlertRule
	var alertHistory []db.AlertHistory
	var alertChannels []db.AlertChannel
	var componentUIs []db.ComponentUI
	var logEntries []db.LogEntry
	var resourceMetrics []db.ResourceMetric
	var serviceProcesses []db.ServiceProcess

	ctx := r.Context()
	h.db.WithContext(ctx).Find(&clusters)
	h.db.WithContext(ctx).Find(&nodes)
	h.db.WithContext(ctx).Find(&components)
	h.db.WithContext(ctx).Find(&deployTasks)
	h.db.WithContext(ctx).Find(&configVersions)
	h.db.WithContext(ctx).Find(&alertRules)
	h.db.WithContext(ctx).Find(&alertHistory)
	h.db.WithContext(ctx).Find(&alertChannels)
	h.db.WithContext(ctx).Find(&componentUIs)
	h.db.WithContext(ctx).Find(&logEntries)
	h.db.WithContext(ctx).Find(&resourceMetrics)
	h.db.WithContext(ctx).Find(&serviceProcesses)

	total := len(clusters) + len(nodes) + len(components) + len(deployTasks) +
		len(configVersions) + len(alertRules) + len(alertHistory) + len(alertChannels) +
		len(componentUIs) + len(logEntries) + len(resourceMetrics) + len(serviceProcesses)

	api.WriteJSON(w, http.StatusOK, api.OK(map[string]interface{}{
		"clusters":          clusters,
		"nodes":             nodes,
		"components":        components,
		"deploy_tasks":      deployTasks,
		"config_versions":   configVersions,
		"alert_rules":       alertRules,
		"alert_history":     alertHistory,
		"alert_channels":    alertChannels,
		"component_uis":     componentUIs,
		"log_entries":       logEntries,
		"resource_metrics":  resourceMetrics,
		"service_processes": serviceProcesses,
		"records_count":     total,
	}))
}

func (h *BootstrapHandler) HandleBootstrapSeed(w http.ResponseWriter, r *http.Request) {
	var dump map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&dump); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	ctx := r.Context()
	count := 0

	for _, table := range []string{"clusters", "nodes", "components", "deploy_tasks", "config_versions",
		"alert_rules", "alert_history", "alert_channels", "component_uis", "log_entries",
		"resource_metrics", "service_processes"} {
		if records, ok := dump[table].([]interface{}); ok {
			for _, rec := range records {
				data, err := json.Marshal(rec)
				if err != nil {
					continue
				}
				var model interface{}
				switch table {
				case "clusters":
					model = &db.Cluster{}
				case "nodes":
					model = &db.Node{}
				case "components":
					model = &db.Component{}
				case "deploy_tasks":
					model = &db.DeployTask{}
				case "config_versions":
					model = &db.ConfigVersion{}
				case "alert_rules":
					model = &db.AlertRule{}
				case "alert_history":
					model = &db.AlertHistory{}
				case "alert_channels":
					model = &db.AlertChannel{}
				case "component_uis":
					model = &db.ComponentUI{}
				case "log_entries":
					model = &db.LogEntry{}
				case "resource_metrics":
					model = &db.ResourceMetric{}
				case "service_processes":
					model = &db.ServiceProcess{}
				default:
					continue
				}
				if err := json.Unmarshal(data, model); err != nil {
					continue
				}
				h.db.WithContext(ctx).Save(model)
				count++
			}
		}
	}

	api.WriteJSON(w, http.StatusOK, api.OK(map[string]interface{}{
		"success":       true,
		"records_count": count,
	}))
}

func (h *BootstrapHandler) HandleBootstrapShutdown(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(map[string]string{"status": "shutting_down"}))

	go func() {
		time.Sleep(1 * time.Second)
		if req.Mode == "exit" {
			h.app.RemoveDB()
			os.Exit(0)
		}
		if req.Mode == "agent" {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			h.server.Shutdown(shutdownCtx)
			cancel()
			h.app.RunAgentLoop()
		}
	}()
}

func (h *BootstrapHandler) HandleAgentReport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CPUPercent    float64 `json:"cpu_percent"`
		MemoryPercent float64 `json:"memory_percent"`
		DiskPercent   float64 `json:"disk_percent"`
		Hostname      string  `json:"hostname"`
		Timestamp     int64   `json:"timestamp"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	ctx := r.Context()
	now := time.Now().Unix()
	if req.Timestamp == 0 {
		now = time.Now().Unix()
	} else {
		now = req.Timestamp
	}

	for _, metric := range []struct {
		name  string
		value float64
	}{
		{"cpu_percent", req.CPUPercent},
		{"memory_percent", req.MemoryPercent},
		{"disk_percent", req.DiskPercent},
	} {
		entry := db.ResourceMetric{
			ClusterID: "",
			NodeID:    req.Hostname,
			Metric:    metric.name,
			Value:     metric.value,
			Timestamp: now,
		}
		h.db.WithContext(ctx).Create(&entry)
	}

	api.WriteJSON(w, http.StatusOK, api.OK(map[string]string{"status": "recorded"}))
}