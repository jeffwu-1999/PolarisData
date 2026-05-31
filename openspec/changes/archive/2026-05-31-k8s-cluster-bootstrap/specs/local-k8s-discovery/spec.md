## ADDED Requirements

### Requirement: Local K8s cluster auto-discovery
The system SHALL provide an API endpoint `/api/v1/bootstrap/local-discovery` that automatically detects local Kubernetes cluster configuration by reading the default kubeconfig file path and testing connectivity.

#### Scenario: Successful local cluster discovery
- **WHEN** user calls the local-discovery API and a valid kubeconfig exists at the default path (`$HOME/.kube/config` or `%USERPROFILE%\.kube\config` on Windows)
- **THEN** the system SHALL return `{discovered: true, kubeconfig_content: <content>, source: "local", cluster_info: {connected: true, node_count: N, permissions: "cluster-admin", cluster_name: <current-context>}}`

#### Scenario: No local kubeconfig found
- **WHEN** user calls the local-discovery API and no kubeconfig file exists at the default path
- **THEN** the system SHALL return `{discovered: false, source: "none", error: "no local kubeconfig found"}`

#### Scenario: Local kubeconfig exists but connectivity fails
- **WHEN** user calls the local-discovery API and a kubeconfig file exists but the cluster is unreachable
- **THEN** the system SHALL return `{discovered: true, kubeconfig_content: <content>, source: "local", cluster_info: {connected: false, error: <connectivity_error>}}`

#### Scenario: Local kubeconfig exists but insufficient permissions
- **WHEN** user calls the local-discovery API and the cluster is reachable but the user does not have cluster-admin permissions
- **THEN** the system SHALL return `{discovered: true, kubeconfig_content: <content>, source: "local", cluster_info: {connected: true, node_count: N, permissions: <actual_permission>, error: "insufficient permissions: cluster-admin required"}}`

### Requirement: Local environment status detection
The system SHALL detect whether common local K8s tools are installed and running (kubectl, minikube, kind) and include this information in the discovery response.

#### Scenario: Local K8s tools detected
- **WHEN** the discovery API runs and kubectl, minikube, or kind commands are available on the system
- **THEN** the system SHALL include `{tools: [{name: "kubectl", installed: true, version: "vX.Y.Z"}, {name: "minikube", installed: true/false, status: "running/stopped/not_installed"}, {name: "kind", installed: true/false, clusters: ["kind-cluster-name"]}]}` in the response

#### Scenario: No local K8s tools detected
- **WHEN** the discovery API runs and no local K8s tools are found
- **THEN** the system SHALL include `{tools: [{name: "kubectl", installed: false}, {name: "minikube", installed: false}, {name: "kind", installed: false}]}` in the response

### Requirement: Frontend local cluster auto-fill
The frontend ConnectPage SHALL automatically call the local-discovery API when the user selects "local cluster" mode and fill in the connection information without requiring manual kubeconfig paste.

#### Scenario: Auto-fill successful local discovery
- **WHEN** user selects "local cluster" mode on ConnectPage and the discovery API returns `{discovered: true}`
- **THEN** the system SHALL auto-fill the kubeconfig field with the returned content and display the cluster connectivity result (nodes, permissions) automatically

#### Scenario: Auto-fill failed discovery fallback
- **WHEN** user selects "local cluster" mode and the discovery API returns `{discovered: false}`
- **THEN** the system SHALL show an informational message "No local cluster found" and prompt the user to either manually paste kubeconfig or switch to another connection mode