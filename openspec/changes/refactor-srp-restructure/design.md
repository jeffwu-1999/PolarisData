## Context

PolarisData is a Go project managing cloud-native big data components (HDFS, Spark, Flink, StarRocks) on Kubernetes. The current `cmd/polaris-api/main.go` (672 lines) serves as both the entry point and a catch-all for handler implementations spanning 4 domains: deploy, alert, bootstrap, and agent lifecycle. Global variables (`globalDB`, `globalDBPath`, `globalSrv`) create hidden coupling across files (`agent.go`, `clone.go`). The internal packages (cluster, deploy, alert, monitor, visualization, bootstrap) have mixed structures—some have handler/service/routes split, others bundle everything in one file or leak handlers into main.go.

## Goals / Non-Goals

**Goals:**
- Reduce `cmd/polaris-api/main.go` to ~30 lines (flags + `app.Run()` + graceful shutdown)
- Eliminate all global variables; inject dependencies via `App` struct
- Each domain module (deploy, alert, bootstrap) follows consistent file split: `handler.go`, `service.go`, `routes.go`, `model.go`
- Centralize route registration in `internal/app/router.go`
- Maintain 100% API compatibility—no endpoint path, method, or response changes

**Non-Goals:**
- No new business logic or features
- No changes to `pkg/` layer (db, api, plugin, resource, frontend)
- No database schema migrations
- No testing framework introduction (though the refactor enables future testing)
- No changes to `cmd/polaris-web/main.go` or root `main.go`

## Decisions

### D1: App struct with constructor-based DI over wire/DI framework

**Choice**: Manual constructor injection via `App` struct in `internal/app/app.go`
**Alternatives**: Google Wire (codegen), Uber Dig (runtime reflection)
**Rationale**: Project has ~10 services with straightforward dependency chains. Manual DI is explicit, zero-dependency, and matches Go community conventions for small-to-medium projects. Wire/Dig add complexity for little benefit here.

### D2: Route registration via module interface over centralized map

**Choice**: Each module exposes a `RegisterRoutes(r chi.Router)` function/method. `internal/app/router.go` calls each module's `RegisterRoutes`.
**Alternatives**: Central route table (map of path→handler), middleware-based auto-registration
**Rationale**: Module-owned registration keeps route definitions next to handler code (locality of behavior). The `app/router.go` orchestrates order and adds cross-cutting middleware. This matches how `MonitorService` and `VisualizationService` already work.

### D3: Move inline handlers to domain packages, not a generic handlers package

**Choice**: Deploy handlers go to `internal/deploy/handler.go`, alert handlers to `internal/alert/handler.go`, bootstrap handlers to `internal/bootstrap/handler.go`
**Alternatives**: `internal/handlers/deploy_handler.go`, `internal/handlers/alert_handler.go` (group by layer)
**Rationale**: Grouping by domain (vertical slice) keeps handler/service/routes together, matching the user's proposed directory structure and Go best practice for maintainable modules.

### D4: Split cluster package into 4 files

**Choice**: Extract from `internal/cluster/handler.go` (673 lines) into `service.go`, `handler.go`, `routes.go`, `model.go`
**Rationale**: Current cluster package bundles 3 services, all handlers, route registration, and request DTOs in one file. Splitting follows the same pattern as other modules and reduces cognitive load per file.

### D5: Frontend serving stays in app/router.go

**Choice**: Frontend static serving and dev proxy logic moves from main.go into `internal/app/router.go` as a route group
**Alternatives**: Separate `pkg/frontend/server.go` package
**Rationale**: Frontend serving is a router concern (route mounting), not a standalone service. Keeping it in router.go avoids a package for 15 lines of code.

## Risks / Trade-offs

- **[Risk] Import cycle between internal/app and domain packages** → Mitigation: `app` package only calls `RegisterRoutes()` on domain types; domain packages never import `app`. All domain services receive `*db.Database` and `*plugin.Registry` via constructor, not via `app`.
- **[Risk] Breaking existing `agent.go`/`clone.go` which reference `globalDB`** → Mitigation: These files will receive `*db.Database` and `*http.Server` via `App` struct fields or function parameters. The `App` struct stores server/db references needed by agent/clone.
- **[Risk] SSE streaming handler (`handleDeployLogsStream`) directly accesses `engine.DB`** → Mitigation: Move handler into `internal/deploy/handler.go`, pass `*DeployEngine` via constructor. Handler accesses engine's DB field through the service—no new abstraction needed.
- **[Risk] Large PR harder to review** → Mitigation: Task breakdown (tasks.md) splits into incremental steps that can be reviewed/merged one module at a time.