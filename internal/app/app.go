package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"polarisdata/internal/alert"
	"polarisdata/internal/bootstrap"
	"polarisdata/internal/cluster"
	"polarisdata/internal/config"
	"polarisdata/internal/deploy"
	"polarisdata/internal/flink"
	"polarisdata/internal/hdfs"
	polarislog "polarisdata/internal/log"
	"polarisdata/internal/monitor"
	"polarisdata/internal/spark"
	"polarisdata/internal/starrocks"
	"polarisdata/internal/visualization"
	"polarisdata/pkg/db"
	"polarisdata/pkg/plugin"
	"polarisdata/pkg/resource"
)

type Config struct {
	DBPath      string
	Port        int
	Namespace   string
	Version     string
	DevFrontend bool
}

type App struct {
	DB               *db.Database
	DBPath           string
	Registry         *plugin.Registry
	Server           *http.Server
	DevFrontend      bool

	ClusterSvc       *cluster.ClusterService
	NodeSvc          *cluster.NodeService
	CompSvc          *cluster.ComponentControlService
	DeployEngine     *deploy.DeployEngine
	DeployHandler    *deploy.DeployHandler
	ConfigSvc        *config.ConfigService
	AlertSvc         *alert.AlertService
	AlertHandler     *alert.AlertHandler
	LogSvc           *polarislog.LogService
	MonitorSvc       *monitor.MonitorService
	ResourceSvc      *monitor.ResourceMonitorService
	VisualSvc        *visualization.VisualizationService
	BootstrapHandler *bootstrap.BootstrapHandler
}

func New(cfg Config) (*App, error) {
	database, err := db.New(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("init database: %w", err)
	}
	if err := database.AutoMigrate(); err != nil {
		return nil, fmt.Errorf("auto migrate: %w", err)
	}
	log.Println("database initialized")

	values := &resource.Values{
		Namespace: cfg.Namespace,
		Version:   cfg.Version,
		Replicas:  3,
	}

	reg := plugin.NewRegistry()
	componentManagers := map[string]func() (plugin.Component, error){
		"starrocks": func() (plugin.Component, error) { return starrocks.NewManager("", values) },
		"hdfs":      func() (plugin.Component, error) { return hdfs.NewManager("", values) },
		"spark":     func() (plugin.Component, error) { return spark.NewManager("", values) },
		"flink":     func() (plugin.Component, error) { return flink.NewManager("", values) },
	}

	for name, factory := range componentManagers {
		mgr, err := factory()
		if err != nil {
			log.Printf("skip component %s: %v", name, err)
			continue
		}
		reg.MustRegister(mgr)
		log.Printf("registered component: %s", name)
	}

	clusterSvc := cluster.NewClusterService(database)
	nodeSvc := cluster.NewNodeService(database)
	compSvc := cluster.NewComponentControlService(database, reg)
	deployEngine := deploy.NewDeployEngine(database, reg)
	deployHandler := deploy.NewDeployHandler(deployEngine)
	configSvc := config.NewConfigService(database)
	alertSvc := alert.NewAlertService(database)
	alertHandler := alert.NewAlertHandler(alertSvc)
	logSvc := polarislog.NewLogService(database)
	monitorSvc := monitor.NewMonitorService(database)
	resourceSvc := monitor.NewResourceMonitorService(database)
	visualSvc := visualization.NewVisualizationService(database)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      nil,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	app := &App{
		DB:            database,
		DBPath:        cfg.DBPath,
		Registry:      reg,
		Server:        srv,
		DevFrontend:   cfg.DevFrontend,
		ClusterSvc:    clusterSvc,
		NodeSvc:       nodeSvc,
		CompSvc:       compSvc,
		DeployEngine:  deployEngine,
		DeployHandler: deployHandler,
		ConfigSvc:     configSvc,
		AlertSvc:      alertSvc,
		AlertHandler:  alertHandler,
		LogSvc:        logSvc,
		MonitorSvc:    monitorSvc,
		ResourceSvc:   resourceSvc,
		VisualSvc:     visualSvc,
	}

	srv.Handler = NewRouter(app)
	app.BootstrapHandler = bootstrap.NewBootstrapHandler(database, srv, app)

	return app, nil
}

func (a *App) Run(ctx context.Context) error {
	log.Printf("PolarisData API Server starting on http://localhost%s", a.Server.Addr)
	log.Printf("Registered components: %d", len(a.Registry.List()))

	go func() {
		if err := a.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	a.Server.Shutdown(shutdownCtx)
	log.Println("server stopped")
	return nil
}

func RunWithSignal(cfg Config) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	app, err := New(cfg)
	if err != nil {
		return err
	}

	return app.Run(ctx)
}

func (a *App) RunAgentLoop() {
	runAgentLoop(a.DB)
}

func (a *App) RemoveDB() {
	os.Remove(a.DBPath)
}