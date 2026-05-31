## ADDED Requirements

### Requirement: React frontend embedded in Go binary
The Go binary SHALL embed the built React frontend assets using `//go:embed`. The `cmd/polaris-api/main.go` SHALL declare an embed directive for the `web/dist` directory and serve the assets via `http.FileServer` on a catch-all route. When `./polaris` is executed, the web UI SHALL be accessible at `http://localhost:{port}` without any separate frontend server process.

#### Scenario: Single binary serves web UI
- **WHEN** the `polaris-api` binary is started with `--port 8080`
- **THEN** accessing `http://localhost:8080` in a browser SHALL render the React application without requiring a separate frontend dev server

#### Scenario: Static assets served correctly
- **WHEN** a browser requests `/static/js/main.js` or `/static/css/main.css`
- **THEN** the Go server SHALL serve the corresponding embedded file with appropriate MIME types

### Requirement: API routes precede static file catch-all
The Chi router SHALL register all API routes (`/api/*`) before the static file catch-all route. API requests SHALL be handled by their respective handlers. Non-API routes SHALL fall through to the embedded static file server. The static file server SHALL serve `index.html` for any unrecognized path (SPA fallback).

#### Scenario: API request not intercepted by static server
- **WHEN** a request to `POST /api/v1/bootstrap/connectivity` is received
- **THEN** the Chi router SHALL match the API route handler, not the static file server

#### Scenario: SPA route fallback
- **WHEN** a browser requests `/bootstrap/configure` (a React route, not a real file)
- **THEN** the server SHALL serve `index.html` so the React router can handle the path

### Requirement: Build integration for frontend assets
The project SHALL provide a build step (documented in `scripts/` or Makefile) that runs `npm run build` in `web/` to produce `web/dist/`. The Go binary SHALL only compile successfully when `web/dist/` exists. A development mode flag `--dev-frontend` SHALL allow running without embedded assets, serving the frontend from a separate dev server instead.

#### Scenario: Production build with embedded assets
- **WHEN** `web/dist/` directory exists with built React assets
- **THEN** `go build` SHALL succeed and the binary SHALL serve embedded assets

#### Scenario: Development mode without embedded assets
- **WHEN** the binary is started with `--dev-frontend` flag
- **THEN** the server SHALL proxy frontend requests to `http://localhost:5173` (Vite dev server) and SHALL NOT require `web/dist/` to exist