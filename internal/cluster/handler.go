package cluster

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"polarisdata/pkg/api"
)

func decodeJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}

func (s *ClusterService) handleCreate(w http.ResponseWriter, r *http.Request) {
	var req ClusterCreateRequest
	if err := decodeJSON(r, &req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	ctx := r.Context()
	cluster, err := s.Create(ctx, req)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusCreated, api.OK(cluster))
}

func (s *ClusterService) handleGet(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	ctx := r.Context()

	cluster, err := s.Get(ctx, clusterID)
	if err != nil {
		api.WriteJSON(w, http.StatusNotFound, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(cluster))
}

func (s *ClusterService) handleList(w http.ResponseWriter, r *http.Request) {
	pag := api.ParsePagination(r)
	ctx := r.Context()

	result, err := s.List(ctx, pag)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(result))
}

func (s *ClusterService) handleUpdate(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	var req ClusterUpdateRequest
	if err := decodeJSON(r, &req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	ctx := r.Context()
	cluster, err := s.Update(ctx, clusterID, req)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(cluster))
}

func (s *ClusterService) handleDelete(w http.ResponseWriter, r *http.Request) {
	clusterID := chi.URLParam(r, "clusterID")
	ctx := r.Context()

	if err := s.Delete(ctx, clusterID); err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(map[string]string{"message": "cluster deleted"}))
}

func (s *NodeService) handleAdd(w http.ResponseWriter, r *http.Request) {
	var req NodeAddRequest
	if err := decodeJSON(r, &req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	req.ClusterID = chi.URLParam(r, "clusterID")
	ctx := r.Context()

	node, err := s.Add(ctx, req)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusCreated, api.OK(node))
}

func (s *NodeService) handleGet(w http.ResponseWriter, r *http.Request) {
	nodeID := chi.URLParam(r, "nodeID")
	ctx := r.Context()

	node, err := s.Get(ctx, nodeID)
	if err != nil {
		api.WriteJSON(w, http.StatusNotFound, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(node))
}

func (s *NodeService) handleRemove(w http.ResponseWriter, r *http.Request) {
	nodeID := chi.URLParam(r, "nodeID")
	var req NodeRemoveRequest
	if err := decodeJSON(r, &req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	ctx := r.Context()

	if err := s.Remove(ctx, nodeID, req); err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	api.WriteJSON(w, http.StatusOK, api.OK(map[string]string{"message": "node removed"}))
}

func (s *ComponentControlService) handleStart(w http.ResponseWriter, r *http.Request) {
	var req ComponentControlRequest
	if err := decodeJSON(r, &req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	req.ClusterID = chi.URLParam(r, "clusterID")
	ctx := r.Context()

	resp, err := s.Start(ctx, req)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	status := http.StatusOK
	if !resp.Success {
		status = http.StatusInternalServerError
	}
	api.WriteJSON(w, status, resp)
}

func (s *ComponentControlService) handleStop(w http.ResponseWriter, r *http.Request) {
	var req ComponentControlRequest
	if err := decodeJSON(r, &req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	req.ClusterID = chi.URLParam(r, "clusterID")
	ctx := r.Context()

	resp, err := s.Stop(ctx, req)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	status := http.StatusOK
	if !resp.Success {
		status = http.StatusInternalServerError
	}
	api.WriteJSON(w, status, resp)
}

func (s *ComponentControlService) handleRestart(w http.ResponseWriter, r *http.Request) {
	var req ComponentControlRequest
	if err := decodeJSON(r, &req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	req.ClusterID = chi.URLParam(r, "clusterID")
	ctx := r.Context()

	resp, err := s.Restart(ctx, req)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	status := http.StatusOK
	if !resp.Success {
		status = http.StatusInternalServerError
	}
	api.WriteJSON(w, status, resp)
}

func (s *ComponentControlService) handleScale(w http.ResponseWriter, r *http.Request) {
	var req ScaleRequest
	if err := decodeJSON(r, &req); err != nil {
		api.WriteJSON(w, http.StatusBadRequest, api.Fail("invalid request body"))
		return
	}

	req.ClusterID = chi.URLParam(r, "clusterID")
	ctx := r.Context()

	resp, err := s.Scale(ctx, req)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	status := http.StatusOK
	if !resp.Success {
		status = http.StatusBadRequest
	}
	api.WriteJSON(w, status, resp)
}

func (s *ComponentControlService) handleGetStatus(w http.ResponseWriter, r *http.Request) {
	req := ComponentControlRequest{
		ClusterID:     chi.URLParam(r, "clusterID"),
		ComponentName: chi.URLParam(r, "componentName"),
	}
	ctx := r.Context()

	resp, err := s.GetStatus(ctx, req)
	if err != nil {
		api.WriteJSON(w, http.StatusInternalServerError, api.Fail(err.Error()))
		return
	}

	status := http.StatusOK
	if !resp.Success {
		status = http.StatusInternalServerError
	}
	api.WriteJSON(w, status, resp)
}