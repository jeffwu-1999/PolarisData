## ADDED Requirements

### Requirement: K8s client accepts kubeconfig as raw text content
The system SHALL provide `NewK8sClientFromContent(content string) (*K8sClient, error)` in `pkg/resource/client.go` that parses kubeconfig YAML from a string without requiring a file on disk. The function SHALL support all authentication methods currently supported by `NewK8sClient`: client certificates, tokens, and basic auth. The existing `NewK8sClient(kubeconfigPath string)` SHALL remain unchanged for backward compatibility.

#### Scenario: Valid kubeconfig text creates working client
- **WHEN** `NewK8sClientFromContent` is called with a valid kubeconfig YAML string containing a client-certificate-data auth entry
- **THEN** a `K8sClient` is returned with the correct API host and TLS configuration, and subsequent API calls succeed

#### Scenario: Invalid kubeconfig text returns error
- **WHEN** `NewK8sClientFromContent` is called with malformed YAML
- **THEN** an error is returned describing the parse failure, and no client is created

### Requirement: Connectivity pre-check endpoint
The system SHALL expose `POST /api/v1/bootstrap/connectivity` that accepts a JSON body `{kubeconfig: string}`. The endpoint SHALL create a temporary `K8sClient` from the provided content, attempt to call `GET /api/v1/nodes` on the target cluster, and verify the user has cluster-admin level permissions via a SelfSubjectAccessReview. The endpoint SHALL return `{connected: bool, permissions: string, node_count: int, error: string}` and SHALL NOT persist the kubeconfig or create any database records.

#### Scenario: Valid kubeconfig with cluster-admin access
- **WHEN** a valid kubeconfig with cluster-admin privileges is submitted to `/api/v1/bootstrap/connectivity`
- **THEN** the response SHALL be `{connected: true, permissions: "cluster-admin", node_count: N}` where N is the number of nodes in the target cluster

#### Scenario: Valid kubeconfig with insufficient permissions
- **WHEN** a valid kubeconfig with read-only access is submitted
- **THEN** the response SHALL be `{connected: true, permissions: "read-only", node_count: N, error: "insufficient permissions: cluster-admin required"}`

#### Scenario: Invalid or unreachable kubeconfig
- **WHEN** a kubeconfig pointing to an unreachable server is submitted
- **THEN** the response SHALL be `{connected: false, permissions: "unknown", node_count: 0, error: "connection refused"}`

### Requirement: Cluster creation accepts kubeconfig content
The `ClusterService.Create()` method SHALL accept `kubeconfig` as a text field in `ClusterCreateRequest`. When kubeconfig content is provided, the system SHALL validate it using `NewK8sClientFromContent` and run the connectivity pre-check before persisting the cluster record. If the pre-check fails, the cluster SHALL NOT be created and an error SHALL be returned.

#### Scenario: Cluster creation with valid kubeconfig
- **WHEN** a cluster is created with a valid kubeconfig that passes connectivity pre-check
- **THEN** the cluster record is persisted with `status: "active"` and the kubeconfig content is stored in the `KubeConfig` field

#### Scenario: Cluster creation with invalid kubeconfig
- **WHEN** a cluster is created with a kubeconfig that fails connectivity pre-check
- **THEN** no cluster record is created and the error from the pre-check is returned