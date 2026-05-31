## ADDED Requirements

### Requirement: Manual host input form
The frontend SHALL provide a form for manually inputting host information (hostname, IP, SSH user, SSH port, role) when the user selects the "manual hosts" connection mode.

#### Scenario: Add host entry
- **WHEN** user selects "manual hosts" mode and clicks "Add Host"
- **THEN** the system SHALL display a form row with fields for hostname, IP address, SSH user, SSH port (default 22), and role (dropdown: master/worker/generic), and allow adding multiple rows

#### Scenario: Validate host entries
- **WHEN** user submits host entries and any entry has empty hostname or invalid IP format
- **THEN** the system SHALL show validation errors on the respective fields and prevent submission until all entries are valid

#### Scenario: Submit host list creates cluster and nodes
- **WHEN** user submits valid host entries
- **THEN** the system SHALL create a cluster record with `source: "manual"` and `deploy_mode: "ansible"`, then create Node records for each host entry with the provided hostname, IP, SSH user, SSH port, and role, and set each node status to "pending"

### Requirement: SSH connectivity pre-check
The backend SHALL provide an API endpoint to verify SSH connectivity to manually specified hosts before proceeding to deployment.

#### Scenario: SSH connectivity check for host list
- **WHEN** user calls `/api/v1/bootstrap/ssh-check` with a list of `{hostname, ip, ssh_user, ssh_port}` entries
- **THEN** the system SHALL attempt SSH connection to each host (using the provided credentials or system default SSH key) and return `{hosts: [{ip: "...", reachable: true/false, error: "..."}]}` for each host

#### Scenario: Some hosts unreachable
- **WHEN** SSH connectivity check is performed and some hosts are unreachable
- **THEN** the system SHALL return the check results with `reachable: false` for unreachable hosts and `error` message, and allow the user to proceed with reachable hosts only or fix the issues

### Requirement: Ansible inventory generation
The backend SHALL automatically generate Ansible inventory files from Node records stored in the database before executing ansible-playbook.

#### Scenario: Generate inventory for component deployment
- **WHEN** Ansible Engine is about to deploy a component and the cluster has Node records
- **THEN** the system SHALL generate a temporary inventory YAML file grouping nodes by role (master/worker/generic) with their IP addresses and SSH connection parameters, write it to a temp directory, and pass it to ansible-playbook as `-i` parameter

#### Scenario: Clean up inventory after deployment
- **WHEN** ansible-playbook execution completes (success or failure)
- **THEN** the system SHALL delete the temporary inventory file from the temp directory

### Requirement: Ansible execution log capture
The Ansible Engine SHALL capture ansible-playbook stdout and stderr output and store it in the DeployTask.LogOutput field for frontend display.

#### Scenario: Successful Ansible execution output
- **WHEN** ansible-playbook runs and completes successfully
- **THEN** the system SHALL capture the full stdout output and store it in `DeployTask.LogOutput`, and set `DeployTask.Status` to "completed"

#### Scenario: Failed Ansible execution output
- **WHEN** ansible-playbook runs and fails
- **THEN** the system SHALL capture both stdout and stderr output, store it in `DeployTask.LogOutput`, and set `DeployTask.Status` to "failed" with `ErrorMsg` containing the Ansible error summary

### Requirement: Frontend deploy page mode-aware
The frontend DeployPage SHALL adapt its display and flow based on the selected deploy target mode (K8s vs Ansible).

#### Scenario: K8s deploy mode display
- **WHEN** the cluster deploy_mode is `"k8s-local"` or `"k8s-remote"`
- **THEN** the system SHALL show the existing K8s deployment UI (Steps component with component progress, SSE log stream)

#### Scenario: Ansible deploy mode display
- **WHEN** the cluster deploy_mode is `"ansible"`
- **THEN** the system SHALL show Ansible-specific deployment UI (component deployment progress per host, playbook execution logs retrieved from DeployTask.LogOutput)