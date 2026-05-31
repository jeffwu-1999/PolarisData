package bootstrap

import (
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *BootstrapHandler) {
	r.Get("/api/v1/bootstrap/local-discovery", h.HandleLocalDiscovery)
	r.Post("/api/v1/bootstrap/ssh-check", h.HandleSSHCheck)
	r.Post("/api/v1/bootstrap/connectivity", h.HandleBootstrapConnectivity)
	r.Get("/api/v1/bootstrap/dump", h.HandleBootstrapDump)
	r.Post("/api/v1/bootstrap/seed", h.HandleBootstrapSeed)
	r.Post("/api/v1/bootstrap/shutdown", h.HandleBootstrapShutdown)
	r.Post("/api/v1/bootstrap/agent/report", h.HandleAgentReport)
}