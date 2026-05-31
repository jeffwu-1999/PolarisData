## 1. Create App Package Foundation

- [x] 1.1 Create `internal/app/app.go` with `App` struct holding `DB *db.Database`, `Registry *plugin.Registry`, `DBPath string`, `Server *http.Server`, and all domain service references
- [x] 1.2 Implement `App.Run(ctx context.Context, cfg Config)` that initializes database, creates plugin registry with component managers, instantiates all domain services, builds router via `NewRouter(app)`, starts HTTP server, and handles graceful shutdown on ctx.Done()
- [x] 1.3 Define `Config` struct in `internal/app/app.go` with fields: `DBPath string`, `Port int`, `Namespace string`, `Version string`, `DevFrontend bool` (maps from CLI flags)

## 2. Extract Deploy Handlers

- [x] 2.1 Create `internal/deploy/handler.go` with `DeployHandler` struct receiving `*DeployEngine` via constructor `NewDeployHandler(engine *DeployEngine)`
- [x] 2.2 Move `handleDeploy`, `handleDeployStatus`, `handleDeployLogsStream`, `handleVersionMatrix` from `cmd/polaris-api/main.go` into `DeployHandler` methods
- [x] 2.3 Create `internal/deploy/routes.go` with `RegisterRoutes(r chi.Router, h *DeployHandler)` mounting POST `/api/v1/deploy/{clusterID}`, GET `/api/v1/deploy/{clusterID}/status`, GET `/api/v1/deploy/{clusterID}/logs/stream`, GET `/api/v1/deploy/versions`

## 3. Extract Alert Handlers

- [x] 3.1 Create `internal/alert/handler.go` with `AlertHandler` struct receiving `*AlertService` via constructor `NewAlertHandler(svc *AlertService)`
- [x] 3.2 Move 11 alert handlers (`handleCreateAlertRule`, `handleGetAlertRules`, `handleUpdateAlertRule`, `handleDeleteAlertRule`, `handleGetAlertHistory`, `handleAcknowledgeAlert`, `handleSilenceAlert`, `handleCreateAlertChannel`, `handleGetAlertChannels`, `handleTestAlertChannel`, `handleCorrelationAlert`) from `cmd/polaris-api/main.go` into `AlertHandler` methods
- [x] 3.3 Create `internal/alert/routes.go` with `RegisterRoutes(r chi.Router, h *AlertHandler)` mounting the `/api/v1/alerts` route group with all 11 sub-routes identical to current `registerAlertRoutes` paths

## 4. Extract Bootstrap Handlers

- [x] 4.1 Create `internal/bootstrap/handler.go` with `BootstrapHandler` struct receiving `*db.Database` and `*http.Server` via constructor `NewBootstrapHandler(db *db.Database, srv *http.Server)`
- [x] 4.2 Move 7 bootstrap handlers (`handleLocalDiscovery`, `handleSSHCheck`, `handleBootstrapConnectivity`, `handleBootstrapDump`, `handleBootstrapSeed`, `handleBootstrapShutdown`, `handleAgentReport`) from `cmd/polaris-api/main.go` into `BootstrapHandler` methods
- [x] 4.3 Update `handleBootstrapShutdown` to use `BootstrapHandler.Server` field instead of `globalSrv` for shutdown, and pass `App` reference or DB to `runAgentLoop()` function
- [x] 4.4 Update `handleBootstrapDump` and `handleBootstrapSeed` to use `BootstrapHandler.DB` field instead of `globalDB`
- [x] 4.5 Create `internal/bootstrap/routes.go` with `RegisterRoutes(r chi.Router, h *BootstrapHandler)` mounting all 7 bootstrap endpoints identical to current `registerBootstrapRoutes` paths

## 5. Refactor Agent and Clone Files

- [x] 5.1 Update `cmd/polaris-api/agent.go`: change `runAgentLoop()` to accept `*db.Database` as parameter instead of using `globalDB`
- [x] 5.2 Update `cmd/polaris-api/clone.go`: change `dumpLocalData()` and `autoCloneData()` to accept `*db.Database` as parameter instead of using `globalDB`

## 6. Create Router Package

- [x] 6.1 Create `internal/app/router.go` with `NewRouter(app *App) *chi.Mux` that builds chi router with middleware (from `pkg/api.NewRouter()`), calls each module's `RegisterRoutes`, mounts health check and registry endpoints, and sets up frontend serving (static or dev proxy)
- [x] 6.2 Move `handleHealthCheck` and `handleRegistry` from `cmd/polaris-api/main.go` into `internal/app/router.go` as local handler functions
- [x] 6.3 Move frontend serving logic (static file server and Vite dev proxy) from `cmd/polaris-api/main.go` into `NewRouter()` in `internal/app/router.go`

## 7. Split Cluster Package

- [x] 7.1 Extract `ClusterService`, `NodeService`, `ComponentControlService` business logic methods (Create, Get, List, Update, Delete, Add, Remove, Start, Stop, Restart, Scale, GetStatus) from `internal/cluster/handler.go` into `internal/cluster/service.go`
- [x] 7.2 Extract request/response DTOs (`ClusterCreateRequest`, `ClusterUpdateRequest`, `NodeAddRequest`, `NodeRemoveRequest`, `ComponentControlRequest`, `ScaleRequest`) from `internal/cluster/handler.go` into `internal/cluster/model.go`
- [x] 7.3 Extract HTTP handler methods (`handleCreate`, `handleGet`, etc.) to stay in `internal/cluster/handler.go` (cleaned, only HTTP layer)
- [x] 7.4 Extract `RegisterRoutes` and route wiring from `internal/cluster/handler.go` into `internal/cluster/routes.go`

## 8. Slim Down Main Entry Point

- [x] 8.1 Rewrite `cmd/polaris-api/main.go` to ~30 lines: parse flags into `app.Config`, create `App`, call `app.Run(ctx, cfg)`
- [x] 8.2 Remove all global variables (`globalDB`, `globalDBPath`, `globalSrv`, `devFrontend`) from `cmd/polaris-api/main.go`
- [x] 8.3 Remove all handler functions and `register*Routes` functions from `cmd/polaris-api/main.go`

## 9. Verify and Clean Up

- [x] 9.1 Run `go build ./...` to verify compilation
- [x] 9.2 Run `go vet ./...` to check for issues
- [x] 9.3 Verify all API endpoints unchanged by comparing route registrations before and after refactor
- [x] 9.4 Remove any dead code or unused imports left from the refactor