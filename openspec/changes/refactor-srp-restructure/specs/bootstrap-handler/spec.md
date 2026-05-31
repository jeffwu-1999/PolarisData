## ADDED Requirements

### Requirement: Bootstrap handlers extracted to internal/bootstrap/handler.go
The system SHALL provide `BootstrapHandler` struct in `internal/bootstrap/handler.go` with methods for all bootstrap endpoints: `handleLocalDiscovery`, `handleSSHCheck`, `handleBootstrapConnectivity`, `handleBootstrapDump`, `handleBootstrapSeed`, `handleBootstrapShutdown`, `handleAgentReport`. The `BootstrapHandler` SHALL receive `*db.Database` and `*http.Server` via constructor for shutdown/seed operations that need direct DB and server access.

#### Scenario: Bootstrap dump handler
- **WHEN** GET /api/v1/bootstrap/dump is received
- **THEN** `BootstrapHandler.handleBootstrapDump` queries all tables from handler's `*db.Database` field and returns aggregated dump identical to current implementation

#### Scenario: Bootstrap shutdown handler triggers agent mode
- **WHEN** POST /api/v1/bootstrap/shutdown with mode=agent is received
- **THEN** `BootstrapHandler.handleBootstrapShutdown` responds with shutting_down status, then after 1-second delay, shuts down the HTTP server (via `*http.Server` from constructor) and calls `RunAgentLoop()` from agent.go

#### Scenario: Agent report handler records metrics
- **WHEN** POST /api/v1/bootstrap/agent/report is received with cpu_percent, memory_percent, disk_percent, hostname
- **THEN** `BootstrapHandler.handleAgentReport` creates ResourceMetric entries in the database identical to current implementation

### Requirement: Bootstrap routes registered via RegisterRoutes
The system SHALL provide `internal/bootstrap/routes.go` with a `RegisterRoutes(r chi.Router, handler *BootstrapHandler)` function that mounts all bootstrap endpoints.

#### Scenario: Bootstrap routes mounted
- **WHEN** `RegisterRoutes` is called with the chi router and bootstrap handler
- **THEN** all 7 bootstrap endpoints are registered with identical paths and methods