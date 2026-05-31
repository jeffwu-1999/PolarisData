## ADDED Requirements

### Requirement: Deploy target mode selection
The frontend SHALL provide a deploy target selection UI that allows users to choose between deploying to a local K8s cluster, a manually specified K8s cluster, or a manually specified host list before initiating one-click deployment.

#### Scenario: Select local K8s cluster deployment
- **WHEN** user selects "local K8s cluster" as the deploy target
- **THEN** the system SHALL set `deploy_mode: "k8s-local"` and `source: "local"` on the cluster record and route deployment through the K8s Apply Engine using the local kubeconfig

#### Scenario: Select manual K8s cluster deployment
- **WHEN** user selects "manual K8s cluster" as the deploy target
- **THEN** the system SHALL set `deploy_mode: "k8s-remote"` and `source: "remote"` on the cluster record and route deployment through the K8s Apply Engine using the manually provided kubeconfig

#### Scenario: Select manual host deployment
- **WHEN** user selects "manual hosts" as the deploy target
- **THEN** the system SHALL set `deploy_mode: "ansible"` and `source: "manual"` on the cluster record and route deployment through the Ansible Engine

### Requirement: Deploy engine routing
The backend `DeployEngine.Deploy` SHALL route the deployment execution based on the cluster's `DeployMode` field, choosing between K8s Apply Engine and Ansible Engine.

#### Scenario: K8s local or remote deploy mode
- **WHEN** the cluster `deploy_mode` is `"k8s-local"` or `"k8s-remote"`
- **THEN** the system SHALL execute deployment through the existing K8s Apply Engine (plugin Registry → component Install → resource.ApplyEngine), using the cluster's stored kubeconfig

#### Scenario: Ansible deploy mode
- **WHEN** the cluster `deploy_mode` is `"ansible"`
- **THEN** the system SHALL execute deployment through the `AnsibleEngine`, generating inventory from node records and calling `ansible-playbook` for each component in dependency order

#### Scenario: Ansible playbook not found
- **WHEN** deployment is routed to Ansible Engine but the required playbook does not exist in `deploy/ansible/<component>/`
- **THEN** the system SHALL mark the DeployTask as failed with error message "ansible playbook for <component> not found"

#### Scenario: ansible-playbook command not available
- **WHEN** deployment is routed to Ansible Engine but `ansible-playbook` is not installed on the system
- **THEN** the system SHALL mark the DeployTask as failed with error message "ansible-playbook command not found, please install Ansible"

### Requirement: Cluster source field
The `Cluster` database model SHALL include a `Source` field that records the origin of the cluster (local, remote, manual).

#### Scenario: Cluster created with local source
- **WHEN** a cluster is created via local discovery
- **THEN** the system SHALL set `source: "local"` on the cluster record

#### Scenario: Cluster created with remote source
- **WHEN** a cluster is created with manually pasted kubeconfig
- **THEN** the system SHALL set `source: "remote"` on the cluster record

#### Scenario: Cluster created with manual source
- **WHEN** a cluster is created with manually inputted host list
- **THEN** the system SHALL set `source: "manual"` on the cluster record

#### Scenario: Cluster list displays source
- **WHEN** user views the cluster management page
- **THEN** the system SHALL display the cluster source as a labeled tag (Local/Remote/Manual) alongside each cluster entry