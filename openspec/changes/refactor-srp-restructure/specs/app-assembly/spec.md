## ADDED Requirements

### Requirement: App struct assembles all dependencies and starts server
The system SHALL provide an `App` struct in `internal/app/app.go` that holds all service instances (`*db.Database`, `*plugin.Registry`, domain services, `*http.Server`). The `App.Run(ctx)` method SHALL initialize the database, register component managers, create all domain services, build the router, start the HTTP server, and handle graceful shutdown on context cancellation.

#### Scenario: Application startup
- **WHEN** `cmd/polaris-api/main.go` calls `app.Run(ctx)` with parsed flags
- **THEN** `App` initializes database, creates all services, registers routes, starts HTTP server, and blocks until context is cancelled

#### Scenario: Graceful shutdown
- **WHEN** SIGINT or SIGTERM is received
- **THEN** `App.Run()` cancels the context, calls `srv.Shutdown()` with 10-second timeout, and returns

### Requirement: App eliminates global variables
The system SHALL NOT use package-level global variables for `*db.Database`, `*http.Server`, or database file path. All such state SHALL be held in the `App` struct and passed to consumers via struct fields or function parameters.

#### Scenario: Agent mode accesses database and server
- **WHEN** agent mode is triggered via shutdown handler
- **THEN** agent loop receives `*db.Database` and `*http.Server` references from `App` struct fields, not from global variables

### Requirement: Router centralizes route registration
The system SHALL provide `internal/app/router.go` with a `NewRouter(app *App) *chi.Mux` function that creates the chi router with middleware, mounts all domain routes via each module's `RegisterRoutes`, adds health/registry endpoints, and mounts frontend serving.

#### Scenario: All API endpoints remain identical
- **WHEN** `NewRouter(app)` builds the router
- **THEN** all HTTP endpoints (paths, methods, response formats) SHALL be identical to the pre-refactor version