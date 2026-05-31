package cluster

import (
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r *chi.Mux, clusterSvc *ClusterService, nodeSvc *NodeService, compSvc *ComponentControlService) {
	r.Route("/api/clusters", func(sub chi.Router) {
		sub.Post("/", clusterSvc.handleCreate)
		sub.Get("/", clusterSvc.handleList)
		sub.Route("/{clusterID}", func(cluster chi.Router) {
			cluster.Get("/", clusterSvc.handleGet)
			cluster.Put("/", clusterSvc.handleUpdate)
			cluster.Delete("/", clusterSvc.handleDelete)
			cluster.Post("/nodes", nodeSvc.handleAdd)
			cluster.Route("/nodes/{nodeID}", func(node chi.Router) {
				node.Get("/", nodeSvc.handleGet)
				node.Delete("/", nodeSvc.handleRemove)
			})
			cluster.Post("/components/start", compSvc.handleStart)
			cluster.Post("/components/stop", compSvc.handleStop)
			cluster.Post("/components/restart", compSvc.handleRestart)
			cluster.Post("/components/scale", compSvc.handleScale)
			cluster.Get("/components/{componentName}/status", compSvc.handleGetStatus)
		})
	})
}