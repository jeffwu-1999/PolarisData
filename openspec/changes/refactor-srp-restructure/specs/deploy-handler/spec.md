## ADDED Requirements

### Requirement: Deploy handlers extracted to internal/deploy/handler.go
The system SHALL provide `DeployHandler` struct in `internal/deploy/handler.go` with methods for each deploy endpoint: `handleDeploy`, `handleDeployStatus`, `handleDeployLogsStream`, `handleVersionMatrix`. The `DeployHandler` SHALL receive `*DeployEngine` via constructor.

#### Scenario: Deploy handler processes request
- **WHEN** POST /api/v1/deploy/{clusterID} is received
- **THEN** `DeployHandler.handleDeploy` decodes the request body, calls `engine.StartDeploy`, and returns the task_id and status response identical to current implementation

#### Scenario: Deploy SSE stream
- **WHEN** GET /api/v1/deploy/{clusterID}/logs/stream is received
- **THEN** `DeployHandler.handleDeployLogsStream` sets SSE headers, polls deploy tasks from engine.DB every 2 seconds, sends JSON events, and closes when all tasks are completed/failed

### Requirement: Deploy routes registered via RegisterRoutes
The system SHALL provide `internal/deploy/routes.go` with a `RegisterRoutes(r chi.Router, handler *DeployHandler)` function that mounts deploy endpoints at `/api/v1/deploy/`.

#### Scenario: Deploy routes mounted
- **WHEN** `RegisterRoutes` is called with the chi router and deploy handler
- **THEN** routes POST /api/v1/deploy/{clusterID}, GET /api/v1/deploy/{clusterID}/status, GET /api/v1/deploy/{clusterID}/logs/stream, GET /api/v1/deploy/versions are registered