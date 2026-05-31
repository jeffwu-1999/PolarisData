## Context

Polaris is a cloud-native big data platform manager. The current codebase has two entry points: `main.go` (CLI-only StarRocks installer) and `cmd/polaris-api/main.go` (full API server with SQLite, Chi router, and React frontend). The API server's cluster creation (`internal/cluster/handler.go:26-47`) only writes a DB record — no K8s connectivity, no real deployment. The K8s client (`pkg/resource/client.go`) only accepts kubeconfig from a file path. The frontend is served separately, not embedded. There is no bootstrap lifecycle or handover mechanism.

## Goals / Non-Goals

**Goals:**
- Establish a working end-to-end bootstrap path: download → run → paste kubeconfig → configure → deploy → handover
- Make the Go binary fully self-contained (embedded frontend + SQLite + K8s client)
- Deploy Polaris itself as an in-cluster `polaris-platform-core` Deployment
- Enable graceful handover: local binary exits or downgrades to edge agent after in-cluster control plane is ready

**Non-Goals:**
- Multi-cluster management in this change (single target cluster only)
- Agent mode gRPC implementation details (only the lifecycle/signal mechanism)
- MySQL/PostgreSQL database migration (keep SQLite for bootstrap; in-cluster can upgrade later)
- CI/CD pipeline or release automation
- Authentication/authorization for the bootstrap web UI itself (local-only, ephemeral)

## Decisions

### D1: K8s client accepts kubeconfig as raw text content
`pkg/resource/client.go` currently only has `NewK8sClient(kubeconfigPath string)` reading from a file. Bootstrap requires accepting pasted text from the web UI.

**Decision**: Add `NewK8sClientFromContent(content string) (*K8sClient, error)` that parses kubeconfig YAML directly from a string. Keep the file-based constructor for backward compatibility (in-cluster Polaris will read from mounted kubeconfig files).

**Alternatives considered**: Writing temp file from content → using existing `NewK8sClient()`. Rejected: unnecessary I/O, cleanup complexity, security risk of writing secrets to disk.

### D2: Connectivity pre-check as a separate endpoint
Before cluster creation, we must verify the kubeconfig works and has sufficient permissions.

**Decision**: Add `POST /api/v1/bootstrap/connectivity` that takes kubeconfig content, creates a temporary `K8sClient`, calls `GET /api/v1/nodes` and `GET /apis/authorization.k8s.io/v1/selfsubjectaccessreviews` to verify cluster-admin access, then discards the client. Returns `{connected: bool, permissions: string, nodes: int}`.

**Alternatives considered**: Inline check inside `ClusterService.Create()`. Rejected: separation allows retry without re-creating the cluster, and the UI can show connectivity status before committing.

### D3: Frontend embedded via `//go:embed`
The Go binary must serve React static assets without an external web server.

**Decision**: Build React into `web/dist/`, embed via `//go:embed web/dist`, serve through Chi's `http.FileServer` with a catch-all route. The `cmd/polaris-api/main.go` entry point becomes the sole production binary.

**Alternatives considered**: Sidecar nginx container. Rejected: defeats the single-binary goal. Separate SPA server. Rejected: two processes, two ports, deployment complexity.

### D4: Bootstrap wizard as React route states
The wizard flow (kubeconfig → config → deploy → handover) lives in the React frontend.

**Decision**: Add React routes `/bootstrap/connect`, `/bootstrap/configure`, `/bootstrap/deploy`, `/bootstrap/handover`. State is managed in React context. Each step calls a dedicated API endpoint. The wizard is the default view when no cluster exists in the DB.

**Alternatives considered**: Server-driven multi-page form. Rejected: worse UX, no real-time deploy progress streaming.

### D5: `polaris-platform-core` Deployment manifest
Polaris must deploy itself into the target K8s cluster as a long-lived control plane.

**Decision**: Add `manifests/polaris-platform-core/` with a Deployment (running `polaris-api` binary), a Service (ClusterIP), a PVC for SQLite persistence, and a ConfigMap for initial config. The local binary applies these manifests via `pkg/resource/apply.go` during the Ignition phase.

**Alternatives considered**: Helm chart. Rejected: adds Helm dependency, too complex for bootstrap. Operator. Rejected: circular dependency (need Polaris to install Polaris).

### D6: Data clone via API injection
The local SQLite data must be transferred to the in-cluster control plane.

**Decision**: After the in-cluster `polaris-platform-core` Pod is Running, the local binary calls `POST /api/v1/bootstrap/seed` on the in-cluster Service, sending a JSON dump of all DB tables. The in-cluster server has a `/api/v1/bootstrap/seed` endpoint that bulk-inserts the data.

**Alternatives considered**: SQLite file copy via K8s volume mount. Rejected: requires volume access, fragile. gRPC streaming. Rejected: overkill for one-time data transfer.

### D7: Handover via shutdown signal
The local binary must exit or downgrade after handover.

**Decision**: Add `POST /api/v1/bootstrap/shutdown` with `{mode: "exit" | "agent"}`. Mode `"exit"`: delete `polarisdata.db`, `os.Exit(0)`. Mode `"agent"`: close HTTP server, switch to a background loop collecting OS metrics and reporting to the in-cluster endpoint via HTTP POST (gRPC deferred to future change).

**Alternatives considered**: Automatic detection of readiness (polling in-cluster health). Rejected: race condition risk. User-driven signal is explicit and safe.

## Risks / Trade-offs

- **[Kubeconfig in DB]** → Kubeconfig stored as plaintext in SQLite. Mitigation: in-cluster Polaris should use K8s Secret mounts; the local DB is ephemeral and deleted on handover exit.
- **[Single-binary size]** → Embedded React assets increase binary size (~5-10MB). Mitigation: acceptable for a bootstrap tool; gzip compression in browser.
- **[SQLite persistence in K8s]** → PVC-backed SQLite is not ideal for production. Mitigation: this is Phase 1; in-cluster Polaris can migrate to PostgreSQL later via a separate change.
- **[No auth on bootstrap UI]** → Anyone with access to the local port can configure the cluster. Mitigation: bootstrap runs on the user's laptop, ephemeral, and the port is localhost-only by default.
- **[Network reachability]** → Local binary must reach both the K8s API server AND the in-cluster Polaris Service for data clone. Mitigation: the connectivity pre-check already validates K8s API reachability; the in-cluster Service can be exposed via `kubectl port-forward` or a LoadBalancer Service.