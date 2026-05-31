## ADDED Requirements

### Requirement: Alert handlers extracted to internal/alert/handler.go
The system SHALL provide `AlertHandler` struct in `internal/alert/handler.go` with methods for all alert endpoints: `handleCreateAlertRule`, `handleGetAlertRules`, `handleUpdateAlertRule`, `handleDeleteAlertRule`, `handleGetAlertHistory`, `handleAcknowledgeAlert`, `handleSilenceAlert`, `handleCreateAlertChannel`, `handleGetAlertChannels`, `handleTestAlertChannel`, `handleCorrelationAlert`. The `AlertHandler` SHALL receive `*AlertService` via constructor.

#### Scenario: Create alert rule handler
- **WHEN** POST /api/v1/alerts/rules is received
- **THEN** `AlertHandler.handleCreateAlertRule` decodes request, calls `svc.CreateAlertRule`, and returns 201 with created rule identical to current implementation

#### Scenario: Get alert rules with pagination
- **WHEN** GET /api/v1/alerts/rules/{clusterID} is received
- **THEN** `AlertHandler.handleGetAlertRules` parses pagination, calls `svc.GetAlertRules`, and returns paged result identical to current implementation

### Requirement: Alert routes registered via RegisterRoutes
The system SHALL provide `internal/alert/routes.go` with a `RegisterRoutes(r chi.Router, handler *AlertHandler)` function that mounts the `/api/v1/alerts` route group with all sub-routes.

#### Scenario: Alert routes mounted
- **WHEN** `RegisterRoutes` is called with the chi router and alert handler
- **THEN** all 11 alert endpoints are registered under /api/v1/alerts with identical paths and methods