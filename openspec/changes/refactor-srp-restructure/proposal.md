## Why

`cmd/polaris-api/main.go` (672 lines) violates single-responsibility principle: it contains initialization, global state, inline handler implementations for deploy/alert/bootstrap, frontend serving, and agent orchestration all in one file. This makes the codebase hard to navigate, test, and extend. Each new domain feature requires editing the same monolithic file, increasing coupling and risk of regression.

## What Changes

- Extract inline deploy handlers (`handleDeploy`, `handleDeployStatus`, `handleDeployLogsStream`, `handleVersionMatrix`) from main.go into `internal/deploy/handler.go` and `internal/deploy/routes.go`
- Extract inline alert handlers (10 handlers) from main.go into `internal/alert/handler.go` and `internal/alert/routes.go`
- Extract inline bootstrap handlers (`handleLocalDiscovery`, `handleSSHCheck`, `handleBootstrapConnectivity`, `handleBootstrapDump`, `handleBootstrapSeed`, `handleBootstrapShutdown`, `handleAgentReport`) from main.go into `internal/bootstrap/handler.go` and `internal/bootstrap/routes.go`
- Create `internal/app/app.go` as the unified dependency injection and assembly entry point, replacing global variables (`globalDB`, `globalDBPath`, `globalSrv`)
- Create `internal/app/router.go` to centralize all route registration, replacing the scattered `registerDeployRoutes`, `registerAlertRoutes`, `registerBootstrapRoutes` calls in main.go
- Slim down `cmd/polaris-api/main.go` to ~30 lines: parse flags, call `app.Run()`, handle shutdown
- Move frontend serving logic into `internal/app/router.go` or `pkg/frontend/server.go`
- Move `handleHealthCheck` and `handleRegistry` into `internal/app/router.go`
- Add `routes.go` to modules that currently lack it (deploy, alert) to decouple route wiring from handler logic
- Refactor `internal/cluster/handler.go` to split into `service.go` (business logic), `handler.go` (HTTP handlers), `routes.go` (route registration), and `model.go` (request/response types)

## Capabilities

### New Capabilities
- `app-assembly`: unified dependency injection and application lifecycle management in `internal/app/`
- `deploy-handler`: HTTP handler and route registration for deploy domain, extracted from main.go
- `alert-handler`: HTTP handler and route registration for alert domain, extracted from main.go
- `bootstrap-handler`: HTTP handler and route registration for bootstrap domain, extracted from main.go

### Modified Capabilities
- (none - no existing spec-level behavior changes, only internal restructuring)

## Impact

- **Code**: `cmd/polaris-api/main.go` reduced from 672 to ~30 lines; new files in `internal/app/`, `internal/deploy/`, `internal/alert/`, `internal/bootstrap/`, `internal/cluster/`
- **APIs**: No breaking API changes - all HTTP endpoints remain identical
- **Dependencies**: No new external dependencies
- **Testing**: Enables unit testing of handlers/services independently (currently impossible due to global state)
- **Global state**: `globalDB`, `globalDBPath`, `globalSrv` eliminated, replaced by dependency injection through `App` struct