## ADDED Requirements

### Requirement: Component installer shows StarRocks configuration form
The system SHALL provide a form for configuring StarRocks deployment parameters.

#### Scenario: Default form values
- **WHEN** the installer page loads
- **THEN** the form SHALL show default values: name "cdnexus-starrocks", namespace "cdnexus-system", FE replicas 1, BE replicas 3, CPU 4, Memory 8Gi, StorageClass "standard", StorageSize 100Gi

#### Scenario: Form validation
- **WHEN** the user submits with empty required fields or invalid values
- **THEN** the form SHALL display inline validation errors
- **AND** it SHALL NOT submit the request

### Requirement: Component installer submits deploy request
The system SHALL submit the StarRocks deployment configuration to the backend API.

#### Scenario: Successful deployment
- **WHEN** the user fills the form and clicks "Deploy"
- **THEN** the system SHALL POST the configuration to `/api/v1/deploy/starrocks`
- **AND** SHALL display the deployment result (success with manifest or error)

#### Scenario: API error
- **WHEN** the deployment API returns an error
- **THEN** the system SHALL display the error message to the user

### Requirement: Component installer shows SSE installation progress
The system SHALL connect to the SSE stream and display real-time installation progress.

#### Scenario: Progress updates received
- **WHEN** the SSE stream sends progress events
- **THEN** the system SHALL display: component name, stage, message, progress percentage, and status
- **AND** SHALL update a progress bar in real-time

#### Scenario: Installation complete
- **WHEN** the SSE stream sends a "complete" event
- **THEN** the system SHALL display a success message and stop the progress indicator

#### Scenario: SSE connection error
- **WHEN** the SSE connection fails or is interrupted
- **THEN** the system SHALL display a reconnection message
- **AND** SHALL automatically attempt to reconnect
