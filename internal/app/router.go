package app

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"

	"polarisdata/internal/alert"
	"polarisdata/internal/bootstrap"
	"polarisdata/internal/cluster"
	"polarisdata/internal/deploy"
	"polarisdata/pkg/api"
	"polarisdata/pkg/frontend"
	"polarisdata/pkg/plugin"
)

func NewRouter(app *App) *chi.Mux {
	r := api.NewRouter()

	r.Get("/api/v1/health", handleHealthCheck)

	cluster.RegisterRoutes(r, app.ClusterSvc, app.NodeSvc, app.CompSvc)
	app.ConfigSvc.RegisterRoutes(r)
	app.LogSvc.RegisterRoutes(r)
	app.MonitorSvc.RegisterRoutes(r)
	app.ResourceSvc.RegisterRoutes(r)
	app.VisualSvc.RegisterRoutes(r)

	deploy.RegisterRoutes(r, app.DeployHandler)
	alert.RegisterRoutes(r, app.AlertHandler)
	bootstrap.RegisterRoutes(r, app.BootstrapHandler)

	r.Get("/api/v1/registry", handleRegistry(app.Registry))

	if app.DevFrontend {
		viteURL, _ := url.Parse("http://localhost:5173")
		proxy := httputil.NewSingleHostReverseProxy(viteURL)
		r.Handle("/", proxy)
	} else {
		distFS := frontend.GetDistFS()
		fileServer := http.FileServer(http.FS(distFS))
		r.Handle("/assets/*", http.StripPrefix("/", fileServer))
		r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api") || strings.HasPrefix(r.URL.Path, "/assets") {
				http.NotFound(w, r)
				return
			}
			r.URL.Path = "/"
			fileServer.ServeHTTP(w, r)
		})
	}

	return r
}

func handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	api.WriteJSON(w, http.StatusOK, api.OK(map[string]string{
		"status":  "healthy",
		"service": "polarisdata-api",
		"version": "1.0.0",
	}))
}

func handleRegistry(reg *plugin.Registry) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		names := reg.List()
		api.WriteJSON(w, http.StatusOK, api.OK(names))
	}
}