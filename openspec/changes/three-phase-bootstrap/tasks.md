## 1. Kubeconfig Text Injection & Connectivity Pre-check

- [x] 1.1 Add `NewK8sClientFromContent(content string)` to `pkg/resource/client.go` — parse kubeconfig YAML from string, build TLS config and HTTP client, no file I/O
- [x] 1.2 Add `POST /api/v1/bootstrap/connectivity` handler to `cmd/polaris-api/main.go` — accept `{kubeconfig: string}`, create temp K8sClient, call `GET /api/v1/nodes`, run SelfSubjectAccessReview, return `{connected, permissions, node_count, error}`
- [x] 1.3 Add SelfSubjectAccessReview check to `pkg/resource/client.go` or `pkg/resource/health.go` — method that verifies cluster-admin permission via K8s authorization API
- [x] 1.4 Refactor `ClusterService.Create()` in `internal/cluster/handler.go` — when `KubeConfig` field contains text content (not a path), validate via `NewK8sClientFromContent` + connectivity pre-check before persisting; reject creation if pre-check fails

## 2. Embedded Frontend

- [x] 2.1 Add `//go:embed web/dist` directive and static file serving to `cmd/polaris-api/main.go` — mount `http.FileServer` for embedded assets as catch-all route after API routes
- [x] 2.2 Add SPA fallback handler — serve `index.html` for any non-API, non-static-file path so React Router can handle client-side routes
- [x] 2.3 Add `--dev-frontend` flag to `cmd/polaris-api/main.go` — when set, skip embed directive and proxy `/` requests to `http://localhost:5173` (Vite dev server)
- [x] 2.4 Create or update `scripts/build.sh` (or Makefile target) — runs `cd web && npm run build` before `go build`, producing `web/dist/`

## 3. Bootstrap Wizard (React Frontend)

- [x] 3.1 Add bootstrap route structure to React app — `/bootstrap/connect`, `/bootstrap/configure`, `/bootstrap/deploy`, `/bootstrap/handover` with shared BootstrapContext
- [x] 3.2 Implement `/bootstrap/connect` page — textarea for kubeconfig, "Test Connection" button calling `/api/v1/bootstrap/connectivity`, display result, enable/disable "Next" based on connectivity status
- [x] 3.3 Implement `/bootstrap/configure` page — namespace field (default `polarisdata`), component sizing fields (StarRocks FE/BE replicas, Flink TM replicas, HDFS DN count), "Create Cluster" button calling `POST /api/clusters/`
- [x] 3.4 Implement `/bootstrap/deploy` page — "Start Deployment" button calling `POST /api/v1/deploy/{clusterID}`, SSE stream via `/api/v1/deploy/{clusterID}/logs/stream`, real-time progress display, auto-advance on completion
- [x] 3.5 Implement `/bootstrap/handover` page — display in-cluster URL, two choice buttons ("Shut down" → exit mode, "Keep as agent" → agent mode), call `POST /api/v1/bootstrap/shutdown`, display confirmation message
- [x] 3.6 Add auto-redirect logic — when cluster list is empty, redirect to `/bootstrap/connect`; when cluster exists but not deployed, redirect to `/bootstrap/deploy`

## 4. Platform Self-Deploy (polaris-platform-core)

- [x] 4.1 Create `manifests/polaris-platform-core/` — namespace.yaml, deployment.yaml (polaris-api binary with PVC-mounted SQLite), service.yaml (ClusterIP 8080), pvc.yaml (SQLite persistence), configmap.yaml (initial config)
- [x] 4.2 Add `polaris-platform` ResourceDef to `internal/deploy/engine.go` — register as a deployable component with dependencies on all big data components, manifests loaded from `manifests/polaris-platform-core/`
- [x] 4.3 Create `internal/bootstrap/platform.go` (or extend `internal/deploy/engine.go`) — PlatformSelfDeploy component implementing `plugin.Component` interface, with Install() applying manifests via `pkg/resource/apply.go`
- [x] 4.4 Update `DeployEngine.Deploy()` dependency order — ensure `polaris-platform` is always appended last after all user-selected components

## 5. Data Clone

- [x] 5.1 Add `GET /api/v1/bootstrap/dump` handler to `cmd/polaris-api/main.go` — query all model tables from SQLite, return as JSON `{clusters, nodes, components, deploy_tasks, config_versions, ...}`
- [x] 5.2 Add `POST /api/v1/bootstrap/seed` handler to `cmd/polaris-api/main.go` — accept full data dump JSON, bulk-insert/upsert into in-cluster database, return `{success, records_count}`
- [x] 5.3 Add automatic data clone logic — after `polaris-platform-core` Pod is Running, discover in-cluster Service URL via K8s API, dump local data, call seed endpoint with exponential backoff (5 retries: 1s, 2s, 4s, 8s, 16s)

## 6. Bootstrap Handover (Shutdown & Agent)

- [x] 6.1 Add `POST /api/v1/bootstrap/shutdown` handler to `cmd/polaris-api/main.go` — accept `{mode: "exit" | "agent"}`; exit mode: delete `polarisdata.db`, `os.Exit(0)`; agent mode: close HTTP server, transition to metrics collector loop
- [x] 6.2 Implement agent mode metrics collector — loop collecting CPU/memory/disk percentages every 30s, POST to `POST /api/v1/bootstrap/agent/report` on in-cluster control plane, use kubeconfig from local SQLite to discover Service URL
- [x] 6.3 Add `POST /api/v1/bootstrap/agent/report` handler to `cmd/polaris-api/main.go` — accept agent metrics, store as `ResourceMetric` records with agent hostname as node_id
- [x] 6.4 Add graceful HTTP server shutdown in agent mode — stop listening on the UI port, close existing connections, but keep the process alive for the metrics loop