## ADDED Requirements

### Requirement: Dashboard shows cluster health
The system SHALL display the current cluster health status on the dashboard page.

#### Scenario: Healthy cluster
- **WHEN** the cluster health API returns status "Healthy" with multiple ready nodes
- **THEN** the dashboard SHALL show a green health badge with node count

#### Scenario: Degraded cluster
- **WHEN** the cluster health API returns status "Degraded"
- **THEN** the dashboard SHALL show a yellow/orange warning badge

#### Scenario: Unavailable cluster
- **WHEN** the cluster health API returns an error or status "Unavailable"
- **THEN** the dashboard SHALL show a red error badge

### Requirement: Dashboard shows cluster resources
The system SHALL display total and allocatable CPU/memory resources and their ratios.

#### Scenario: Resources displayed
- **WHEN** the cluster resources API returns CPU and memory data
- **THEN** the dashboard SHALL display total CPU, allocatable CPU, ratio, total memory, allocatable memory, ratio

#### Scenario: Resource API error
- **WHEN** the cluster resources API returns an error
- **THEN** the dashboard SHALL show an error message instead of the resource data

### Requirement: Dashboard shows StorageClass list
The system SHALL list all available StorageClasses with their details.

#### Scenario: StorageClasses listed
- **WHEN** the storage-classes API returns a list
- **THEN** the dashboard SHALL display each StorageClass with name, provisioner, reclaim policy, and default indicator

#### Scenario: No StorageClasses
- **WHEN** the storage-classes API returns an empty list
- **THEN** the dashboard SHALL show "No StorageClasses found" message

### Requirement: Dashboard auto-refreshes
The system SHALL periodically refresh the dashboard data.

#### Scenario: Auto refresh
- **WHEN** the dashboard is visible
- **THEN** it SHALL refresh cluster health and resources every 30 seconds
- **AND** it SHALL NOT refresh when the browser tab is hidden (Page Visibility API)
