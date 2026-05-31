package deploy

import (
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *DeployHandler) {
	r.Post("/api/v1/deploy/{clusterID}", h.HandleDeploy)
	r.Get("/api/v1/deploy/{clusterID}/status", h.HandleDeployStatus)
	r.Get("/api/v1/deploy/{clusterID}/logs/stream", h.HandleDeployLogsStream)
	r.Get("/api/v1/deploy/versions", h.HandleVersionMatrix)
}