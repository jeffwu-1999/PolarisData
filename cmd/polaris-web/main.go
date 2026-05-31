package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"polarisdata/internal/starrocks"
	"polarisdata/pkg/resource"
)

//go:embed web/index.html
var indexHTML string

type Server struct {
	mu      sync.Mutex
	manager *starrocks.Manager
	config  Config
}

type Config struct {
	Kubeconfig string `json:"kubeconfig"`
	Namespace  string `json:"namespace"`
	Version    string `json:"version"`
	Replicas   int32  `json:"replicas"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func main() {
	srv := &Server{}

	kubeconfig := os.Getenv("KUBECONFIG")
	if kubeconfig == "" {
		home, _ := os.UserHomeDir()
		kubeconfig = home + "/.kube/config"
	}

	srv.config = Config{
		Kubeconfig: kubeconfig,
		Namespace:  getEnv("POLARIS_NAMESPACE", "polarisdata"),
		Version:    getEnv("POLARIS_VERSION", "latest"),
		Replicas:   3,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", srv.handleFrontend)
	mux.HandleFunc("/api/config", srv.handleConfig)
	mux.HandleFunc("/api/install", srv.handleInstall)
	mux.HandleFunc("/api/status", srv.handleStatus)
	mux.HandleFunc("/api/uninstall", srv.handleUninstall)
	mux.HandleFunc("/api/scale", srv.handleScale)

	handler := withCORS(mux)

	port := getEnv("POLARIS_WEB_PORT", "8080")
	log.Printf("PolarisData Web UI starting on http://localhost:%s", port)
	log.Printf("Kubeconfig: %s", srv.config.Kubeconfig)
	log.Printf("Namespace: %s", srv.config.Namespace)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func (s *Server) buildManager() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	values := &resource.Values{
		Namespace: s.config.Namespace,
		Version:   s.config.Version,
		Replicas:  s.config.Replicas,
	}

	mgr, err := starrocks.NewManager(s.config.Kubeconfig, values)
	if err != nil {
		return fmt.Errorf("create manager: %w", err)
	}
	s.manager = mgr
	return nil
}

func (s *Server) handleFrontend(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(indexHTML))
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, APIResponse{Success: true, Data: s.config})
	case http.MethodPost:
		var cfg Config
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			writeJSON(w, APIResponse{Success: false, Error: "invalid request body"})
			return
		}
		if cfg.Kubeconfig == "" {
			cfg.Kubeconfig = s.config.Kubeconfig
		}
		if cfg.Namespace == "" {
			cfg.Namespace = s.config.Namespace
		}
		if cfg.Version == "" {
			cfg.Version = s.config.Version
		}
		if cfg.Replicas <= 0 {
			cfg.Replicas = s.config.Replicas
		}
		s.config = cfg
		s.manager = nil
		writeJSON(w, APIResponse{Success: true, Data: s.config})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleInstall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := s.buildManager(); err != nil {
		writeJSON(w, APIResponse{Success: false, Error: err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	if err := s.manager.Install(ctx); err != nil {
		writeJSON(w, APIResponse{Success: false, Error: err.Error()})
		return
	}

	status, err := s.manager.GetStatus(ctx)
	if err != nil {
		writeJSON(w, APIResponse{Success: false, Error: err.Error()})
		return
	}

	writeJSON(w, APIResponse{Success: true, Data: status})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if s.manager == nil {
		if err := s.buildManager(); err != nil {
			writeJSON(w, APIResponse{Success: false, Error: err.Error()})
			return
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	status, err := s.manager.GetStatus(ctx)
	if err != nil {
		writeJSON(w, APIResponse{Success: false, Error: err.Error()})
		return
	}

	writeJSON(w, APIResponse{Success: true, Data: status})
}

func (s *Server) handleUninstall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := s.buildManager(); err != nil {
		writeJSON(w, APIResponse{Success: false, Error: err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	if err := s.manager.Uninstall(ctx); err != nil {
		writeJSON(w, APIResponse{Success: false, Error: err.Error()})
		return
	}

	writeJSON(w, APIResponse{Success: true, Data: map[string]string{"message": "uninstall initiated"}})
}

func (s *Server) handleScale(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if s.manager == nil {
		if err := s.buildManager(); err != nil {
			writeJSON(w, APIResponse{Success: false, Error: err.Error()})
			return
		}
	}

	var req struct {
		Replicas int32 `json:"replicas"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, APIResponse{Success: false, Error: "invalid request body"})
		return
	}
	if req.Replicas < 1 {
		writeJSON(w, APIResponse{Success: false, Error: "replicas must be >= 1"})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := s.manager.Scale(ctx, req.Replicas); err != nil {
		writeJSON(w, APIResponse{Success: false, Error: err.Error()})
		return
	}

	writeJSON(w, APIResponse{Success: true, Data: map[string]int32{"replicas": req.Replicas}})
}

func writeJSON(w http.ResponseWriter, resp APIResponse) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}


