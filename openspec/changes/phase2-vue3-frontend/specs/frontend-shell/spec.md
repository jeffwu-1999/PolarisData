## ADDED Requirements

### Requirement: Frontend has a responsive layout
The system SHALL provide a responsive layout with sidebar navigation and main content area.

#### Scenario: Desktop layout
- **WHEN** the viewport width is >= 1024px
- **THEN** the sidebar SHALL be visible on the left side with navigation links

#### Scenario: Mobile layout
- **WHEN** the viewport width is < 1024px
- **THEN** the sidebar SHALL be hidden by default
- **AND** SHALL be togglable via a hamburger menu button

### Requirement: Frontend has page routing
The system SHALL support client-side routing with Vue Router.

#### Scenario: Navigate to dashboard
- **WHEN** the user clicks "Dashboard" in the sidebar
- **THEN** the URL SHALL change to `/dashboard`
- **AND** the dashboard page SHALL be displayed

#### Scenario: Navigate to installer
- **WHEN** the user clicks "Component Installer" in the sidebar
- **THEN** the URL SHALL change to `/installer`
- **AND** the installer page SHALL be displayed

#### Scenario: Default route
- **WHEN** the user visits the root path `/`
- **THEN** the system SHALL redirect to `/dashboard`

### Requirement: Frontend has reusable API client
The system SHALL provide a centralized API client for backend communication.

#### Scenario: API client GET request
- **WHEN** a component calls `apiClient.get('/health')`
- **THEN** the client SHALL make a GET request to `/api/v1/health`
- **AND** SHALL return typed response data

#### Scenario: API client POST request
- **WHEN** a component calls `apiClient.post('/deploy/starrocks', data)`
- **THEN** the client SHALL make a POST request to `/api/v1/deploy/starrocks` with JSON body
- **AND** SHALL return typed response data

#### Scenario: API error handling
- **WHEN** any API request fails
- **THEN** the client SHALL throw a structured error with status code and message

### Requirement: Frontend has a loading state component
The system SHALL provide a reusable loading spinner component.

#### Scenario: Loading state displayed
- **WHEN** a page is loading data from the API
- **THEN** the system SHALL display a centered loading spinner
