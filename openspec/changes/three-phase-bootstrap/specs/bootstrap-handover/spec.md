## ADDED Requirements

### Requirement: Shutdown endpoint for local binary
The local `polaris-api` binary SHALL expose `POST /api/v1/bootstrap/shutdown` that accepts `{mode: "exit" | "agent"}`. In `"exit"` mode, the binary SHALL delete the local `polarisdata.db` file and call `os.Exit(0)`. In `"agent"` mode, the binary SHALL close the HTTP server, stop serving the web UI, and transition to a background process that collects local OS metrics and reports them to the in-cluster control plane.

#### Scenario: Exit mode shutdown
- **WHEN** `POST /api/v1/bootstrap/shutdown` is called with `{mode: "exit"}`
- **THEN** the binary SHALL delete `polarisdata.db`, send a final response `{status: "shutting_down"}`, and terminate the process within 5 seconds

#### Scenario: Agent mode downgrade
- **WHEN** `POST /api/v1/bootstrap/shutdown` is called with `{mode: "agent"}`
- **THEN** the HTTP server SHALL stop accepting new connections, the web UI SHALL become inaccessible, and the process SHALL continue running as a background metrics collector

### Requirement: Agent mode metrics collection
In agent mode, the local binary SHALL collect local OS metrics (CPU usage percentage, memory usage percentage, disk usage percentage) at 30-second intervals and POST them to the in-cluster control plane's `POST /api/v1/bootstrap/agent/report` endpoint. The agent SHALL use the kubeconfig stored in the local SQLite to reach the in-cluster Service.

#### Scenario: Agent posting metrics
- **WHEN** the agent is running and 30 seconds have elapsed
- **THEN** the agent SHALL POST `{cpu_percent: X, memory_percent: Y, disk_percent: Z, hostname: "local", timestamp: T}` to the in-cluster endpoint

#### Scenario: Agent connection failure
- **WHEN** the agent cannot reach the in-cluster endpoint for 3 consecutive attempts
- **THEN** the agent SHALL log the failure and continue retrying with exponential backoff, but SHALL NOT exit

### Requirement: Agent report endpoint on in-cluster control plane
The in-cluster `polaris-platform-core` SHALL expose `POST /api/v1/bootstrap/agent/report` that accepts edge agent metrics. The endpoint SHALL store the received metrics as `ResourceMetric` records in the in-cluster database, tagged with the agent's hostname.

#### Scenario: Agent metrics stored
- **WHEN** an agent POSTs metrics to `/api/v1/bootstrap/agent/report`
- **THEN** the in-cluster database SHALL contain `ResourceMetric` records with `cluster_id`, `node_id` (agent hostname), `metric` (cpu/memory/disk), `value`, and `timestamp`

### Requirement: Handover step in bootstrap wizard
The `/bootstrap/handover` step SHALL display the in-cluster Polaris URL and offer two choices: "Shut down local binary" (exit mode) and "Keep as edge agent" (agent mode). Selecting either SHALL call `POST /api/v1/bootstrap/shutdown` with the chosen mode and display a confirmation message. The "Shut down" option SHALL warn that the local web UI will become inaccessible.

#### Scenario: User chooses exit mode
- **WHEN** user selects "Shut down local binary" and confirms
- **THEN** the wizard SHALL call the shutdown endpoint with `{mode: "exit"}` and display "Initialization complete. Access your production environment at http://polaris.internal:8080"

#### Scenario: User chooses agent mode
- **WHEN** user selects "Keep as edge agent" and confirms
- **THEN** the wizard SHALL call the shutdown endpoint with `{mode: "agent"}` and display "Local binary now running as edge agent. Access your production environment at http://polaris.internal:8080"