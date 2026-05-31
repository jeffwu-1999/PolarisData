## Why

Polaris currently has no working end-to-end path from "download binary" to "running big data platform on K8s". Creating a cluster in the web UI only writes a SQLite record (`internal/cluster/handler.go:26-47`) — no K8s connectivity, no component deployment, no real infrastructure provisioning. The project needs a bootstrap lifecycle that transforms a single local binary into a fully operational K8s-deployed control plane, so users can go from zero to a running big data stack in minutes.

## What Changes

- Add kubeconfig text injection: accept raw kubeconfig content from the web UI (not just file paths), enabling browser-based credential entry
- Add K8s connectivity pre-check endpoint: verify kubeconfig validity and cluster-admin permissions before proceeding
- Add `//go:embed` static file hosting: bundle the React frontend into the Go binary so `./polaris` opens a self-contained web UI
- Add bootstrap wizard flow: step-by-step UI for kubeconfig entry, namespace/scale configuration, and one-click deployment trigger
- Add `polaris-platform-core` Deployment: a manifest that deploys Polaris itself as a long-lived in-cluster control plane
- Add data clone mechanism: sync local SQLite state (kubeconfig, config, deploy progress) into the in-cluster control plane's persistent database
- Add handover endpoint (`/api/v1/bootstrap/shutdown`): signal the local binary to either self-destruct (delete DB + exit) or downgrade to an edge agent
- Refactor `ClusterService.Create()`: integrate kubeconfig validation and connectivity pre-check into cluster creation
- **BREAKING**: `NewK8sClient()` currently requires a file path; new `NewK8sClientFromContent()` will be the primary entry for bootstrap flows

## Capabilities

### New Capabilities
- `kubeconfig-injection`: Accept kubeconfig as raw text content, validate connectivity, and verify RBAC permissions
- `bootstrap-wizard`: Step-by-step web UI flow for kubeconfig entry, component configuration, and deployment trigger
- `embedded-frontend`: Go binary serves React static assets via `//go:embed`, single-binary distribution
- `platform-self-deploy`: Deploy Polaris as a `polaris-platform-core` Deployment inside the target K8s cluster
- `data-clone`: Migrate local SQLite state into the in-cluster persistent database
- `bootstrap-handover`: Shutdown or downgrade the local binary after in-cluster control plane is ready

### Modified Capabilities
- *(none — no existing specs)*

## Impact

- **pkg/resource/client.go**: New `NewK8sClientFromContent(string)` constructor alongside existing file-based one
- **internal/cluster/handler.go**: `ClusterService.Create()` must accept kubeconfig content and run pre-check
- **cmd/polaris-api/main.go**: Add `//go:embed` static file mount, bootstrap routes, shutdown handler
- **internal/deploy/engine.go**: `Deploy()` must also deploy `polaris-platform-core` into the target cluster
- **web/**: React frontend needs bootstrap wizard pages (connectivity, config, deploy trigger, handover)
- **manifests/polaris-platform-core/**: New K8s manifests for the in-cluster Deployment + Service
- **New dependency**: `google.golang.org/grpc` (for agent mode in Phase 3B)
- **DB schema**: `Cluster` model already has `KubeConfig` field — will be populated from web UI instead of env vars