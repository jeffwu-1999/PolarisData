## ADDED Requirements

### Requirement: Polaris platform Deployment manifest
The system SHALL include K8s manifests at `manifests/polaris-platform-core/` defining a `polaris-platform-core` Deployment, ClusterIP Service, PersistentVolumeClaim, and ConfigMap. The Deployment SHALL run the `polaris-api` binary with the same codebase, configured to use the PVC-mounted SQLite database. The Service SHALL expose the API on port 8080 within the cluster.

#### Scenario: Manifests are valid K8s resources
- **WHEN** the manifests at `manifests/polaris-platform-core/` are loaded by `pkg/resource/loader.go`
- **THEN** they SHALL parse into valid `Unstructured` objects with correct GVK (Deployment, Service, PVC, ConfigMap)

### Requirement: Platform self-deploy during ignition
The `DeployEngine.Deploy()` method SHALL, after deploying all big data components, also deploy `polaris-platform-core` into the target cluster. The deployment order SHALL be: (1) Operators + big data components, (2) `polaris-platform-core`. The `polaris-platform-core` Deployment SHALL be registered as a `ResourceDef` named `"polaris-platform"` with dependencies on all previously deployed components.

#### Scenario: Full ignition deployment order
- **WHEN** `Deploy()` is called with components `["hdfs", "starrocks", "flink"]`
- **THEN** the deployment order SHALL be `["hdfs", "starrocks", "flink", "polaris-platform"]` with `polaris-platform` deployed last

#### Scenario: polaris-platform-core Pod reaches Running state
- **WHEN** the `polaris-platform-core` Deployment is applied to the target cluster
- **THEN** the Pod SHALL reach `phase: Running` within a reasonable timeout, verified by the HealthChecker

### Requirement: Platform self-deploy uses target cluster kubeconfig
The `polaris-platform-core` manifests SHALL be applied using the same `K8sClient` that was created from the user's submitted kubeconfig. The in-cluster Polaris SHALL have access to the same K8s API server for ongoing management of big data components.

#### Scenario: Manifests applied to target cluster
- **WHEN** the deploy engine applies `polaris-platform-core` manifests
- **THEN** they SHALL be created in the user's target cluster namespace, not in any local or test cluster