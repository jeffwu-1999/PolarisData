## ADDED Requirements

### Requirement: Bootstrap wizard step flow
The React frontend SHALL provide a bootstrap wizard at `/bootstrap` with sequential steps: `/bootstrap/connect` (kubeconfig entry), `/bootstrap/configure` (namespace and component sizing), `/bootstrap/deploy` (deployment trigger + progress), `/bootstrap/handover` (shutdown/agent choice). The wizard SHALL be the default view when no cluster exists in the database. Each step SHALL call the corresponding backend API before advancing.

#### Scenario: First launch with no existing cluster
- **WHEN** the application starts and the cluster list API returns zero clusters
- **THEN** the frontend SHALL navigate to `/bootstrap/connect` as the default view

#### Scenario: Step advancement after successful API call
- **WHEN** the user completes the kubeconfig step and connectivity pre-check succeeds
- **THEN** the wizard SHALL advance to `/bootstrap/configure`

#### Scenario: Step blocked on API failure
- **WHEN** the connectivity pre-check fails
- **THEN** the wizard SHALL remain on `/bootstrap/connect` and display the error message

### Requirement: Kubeconfig entry step
The `/bootstrap/connect` step SHALL provide a textarea for pasting kubeconfig content and a "Test Connection" button. The button SHALL call `POST /api/v1/bootstrap/connectivity` and display the result (connected, permissions, node count) to the user. The step SHALL only allow advancement when connectivity is confirmed with cluster-admin permissions.

#### Scenario: Successful connectivity test
- **WHEN** user pastes valid kubeconfig and clicks "Test Connection"
- **THEN** the UI SHALL display "Connected: X nodes, cluster-admin permissions" and enable the "Next" button

#### Scenario: Failed connectivity test
- **WHEN** user pastes invalid kubeconfig and clicks "Test Connection"
- **THEN** the UI SHALL display the error message and the "Next" button SHALL remain disabled

### Requirement: Component configuration step
The `/bootstrap/configure` step SHALL provide a form for: target namespace (default: `polarisdata`), and per-component settings (StarRocks FE replicas, BE replicas, Flink TaskManager replicas, HDFS DataNode count). The form SHALL call `POST /api/clusters/` with the kubeconfig and configuration values to create the cluster record. Upon success, it SHALL advance to the deploy step.

#### Scenario: Configuration form submission
- **WHEN** user fills namespace and component sizing and clicks "Create Cluster"
- **THEN** the backend SHALL create a cluster record with the kubeconfig and configuration, and the wizard SHALL advance to `/bootstrap/deploy`

### Requirement: Deployment trigger step
The `/bootstrap/deploy` step SHALL display a "Start Deployment" button. Clicking it SHALL call `POST /api/v1/deploy/{clusterID}` with the selected components. The step SHALL stream deployment progress via SSE (`GET /api/v1/deploy/{clusterID}/logs/stream`) and display a real-time progress log. When all tasks reach `completed` status, the step SHALL advance to `/bootstrap/handover`.

#### Scenario: Deployment in progress
- **WHEN** deployment is started and SSE stream shows tasks with `status: running`
- **THEN** the UI SHALL display a progress log with each component's status, updated every 2 seconds

#### Scenario: Deployment completed
- **WHEN** all deploy tasks reach `status: completed`
- **THEN** the UI SHALL display "Deployment complete" and advance to `/bootstrap/handover`