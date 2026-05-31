## ADDED Requirements

### Requirement: Data seed endpoint on in-cluster control plane
The in-cluster `polaris-platform-core` SHALL expose `POST /api/v1/bootstrap/seed` that accepts a JSON body containing all data tables from the local bootstrap SQLite. The endpoint SHALL bulk-insert the received data into the in-cluster database, overwriting any existing records with matching IDs. The endpoint SHALL only be accessible during the bootstrap handover phase.

#### Scenario: Successful data seeding
- **WHEN** the local binary sends a seed request with all Cluster, Node, Component, DeployTask, ConfigVersion, AlertRule, AlertHistory, AlertChannel, ComponentUI, LogEntry, ResourceMetric, and ServiceProcess records
- **THEN** the in-cluster control plane SHALL persist all records and return `{success: true, records_count: N}`

#### Scenario: Seed endpoint rejects duplicate seeding
- **WHEN** a seed request is sent to an in-cluster control plane that already has data
- **THEN** the endpoint SHALL overwrite existing records with matching IDs and log a warning

### Requirement: Data dump from local SQLite
The local `polaris-api` binary SHALL provide `GET /api/v1/bootstrap/dump` that returns all database records as a JSON object suitable for seeding. The dump SHALL include all model tables with their complete field values.

#### Scenario: Local data dump
- **WHEN** `GET /api/v1/bootstrap/dump` is called on the local binary
- **THEN** the response SHALL contain `{clusters: [...], nodes: [...], components: [...], deploy_tasks: [...], config_versions: [...], alert_rules: [...], alert_history: [...], alert_channels: [...], component_uis: [...], log_entries: [...], resource_metrics: [...], service_processes: [...]}`

### Requirement: Automatic data clone during ignition
After the `polaris-platform-core` Pod is Running, the local binary SHALL automatically call the in-cluster seed endpoint with the local data dump. The local binary SHALL determine the in-cluster Service URL via the K8s API (listing Services in the target namespace) and SHALL retry the seed request with exponential backoff until success or timeout.

#### Scenario: Successful data clone
- **WHEN** the in-cluster `polaris-platform-core` Pod is Running and its Service is discoverable
- **THEN** the local binary SHALL dump local data, find the Service endpoint, call `POST /api/v1/bootstrap/seed`, and verify the response indicates success

#### Scenario: In-cluster service not yet reachable
- **WHEN** the in-cluster Service endpoint is not yet reachable after Pod is Running
- **THEN** the local binary SHALL retry the seed request up to 5 times with exponential backoff (1s, 2s, 4s, 8s, 16s) before reporting a failure