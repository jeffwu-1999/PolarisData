package deploy

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"polarisdata/pkg/api"
	"polarisdata/pkg/db"
)

type DeployHandler struct {
	engine *DeployEngine
}

func NewDeployHandler(engine *DeployEngine) *DeployHandler {
	return &DeployHandler{engine: engine}
}

func (h *DeployHandler) HandleDeploy(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	var req struct {
		Components []string `json:"components"`
		Kubeconfig string   `json:"kubeconfig"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}
	taskID, err := h.engine.StartDeploy(clusterID, req.Components, req.Kubeconfig)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(map[string]string{"task_id": taskID, "status": "running"}))
}

func (h *DeployHandler) HandleDeployStatus(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	tasks, err := h.engine.GetDeployStatus(clusterID)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}
	api.WriteJSON(w, http.StatusOK, api.OK(tasks))
}

func (h *DeployHandler) HandleVersionMatrix(w http.ResponseWriter, r *http.Request) {
	api.WriteJSON(w, http.StatusOK, api.OK(h.engine.Versions))
}

func (h *DeployHandler) HandleDeployLogsStream(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		return
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			var tasks []db.DeployTask
			h.engine.DB.WithContext(r.Context()).Where("cluster_id = ? AND task_type = ?", clusterID, "deploy").Order("started_at DESC").Find(&tasks)

			data, _ := json.Marshal(tasks)
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()

			allDone := true
			for _, t := range tasks {
				if t.Status != "completed" && t.Status != "failed" {
					allDone = false
				}
			}
			if allDone && len(tasks) > 0 {
				return
			}
		}
	}
}

func (h *DeployHandler) HandleGetDeployStatus(ctx context.Context, clusterID string) ([]db.DeployTask, error) {
	return h.engine.GetDeployStatus(clusterID)
}