# GoWatch

**Monitor everything. Know before it breaks.**

A self-hosted availability monitor built with Go. This early development snapshot supports local HTTP(S) and TCP checks with single-administrator authentication; it is not production-ready.

## Preview

**Local development preview:** real dashboard in its authenticated empty state, captured by Playwright with an isolated temporary database. No targets or private infrastructure are displayed. Not captured from a published release.

![GoWatch dashboard — local development preview](docs/screenshots/dashboard-dark.png)

Mobile preview: [docs/screenshots/mobile-dashboard.png](docs/screenshots/mobile-dashboard.png).

## Current status

**Implemented locally:** HTTP(S)/TCP checks, SQLite history, bounded scheduler/workers, first-admin setup, bcrypt passwords, hashed expiring sessions, login/logout, authenticated APIs, CSRF/origin checks, per-process login throttling. Local Go tests, vet/build and one Playwright monitor journey pass; local race testing is currently blocked by a missing C compiler. Measured Go statement coverage: 52.7%.

**Not implemented:** password recovery/rotation, multi-admin/RBAC, monitor editing, incidents, metrics, SSE, DNS/TLS-only monitors, notifications, versioned migrations, Docker/CI, accessibility audit. Login throttling is per-process, source-IP based (5 failed attempts/15 minutes); it is not distributed. Keep listening on loopback; startup rejects non-loopback binds. This remains an early, non-production snapshot.

## Requirements

- Go 1.27.4 or newer compatible stable Go release
- Internet access to download Go modules on first build

## Run

```powershell
go mod download
go run ./cmd/gowatch
```

Open `http://127.0.0.1:8080/`. On first run, create the administrator in the setup page; no default credentials exist. Configure with `GOWATCH_ADDR` and `GOWATCH_DATABASE_PATH` (default DB: `./data/gowatch.db`). Bind must be an explicit loopback IP. Authenticated API clients must preserve session cookies and send the CSRF cookie value in `X-CSRF-Token` plus the exact request `Origin`.

## API (implemented subset)

- `GET /healthz`, `GET /readyz`
- `GET /api/v1/auth/status`
- `POST /api/v1/auth/setup`, `/login`, `/logout`
- `GET/POST /api/v1/monitors`
- `GET/DELETE /api/v1/monitors/{id}`
- `POST /api/v1/monitors/{id}/pause`, `/resume`, `/check`
- `GET /api/v1/monitors/{id}/checks`
- `GET /api/v1/dashboard`

Dashboard `/` requires a session. It supports create/list/search/pause/resume/check/delete and polls every 15 seconds. Mutations require the CSRF cookie/header and same-origin `Origin`. No SSE yet. First admin setup is one-time; use a unique username and password 12-72 bytes. No default credentials.

Monitor JSON example:

```json
{"name":"Public documentation","type":"http","target":"https://example.org","interval_seconds":60,"timeout_seconds":10}
```

HTTP checks use TLS verification by default, cap response reads, reject credentials and unsupported schemes, validate DNS results, block non-public addresses, and recheck redirect destinations. TCP accepts `host:port`. Private destinations require operator-configured `GOWATCH_ALLOWED_CIDRS`; loopback, link-local, multicast, and unspecified destinations remain blocked. These controls are not a full SSRF review; use authorized targets only.

## Architecture

```mermaid
flowchart LR
  Scheduler -->|bounded channel| Workers[5 worker goroutines]
  API -->|manual job| Workers
  Workers --> Check[HTTP/TCP checkers]
  Check --> SQLite[(SQLite WAL)]
  API --> SQLite
```

SQLite uses a pure-Go driver (`modernc.org/sqlite`). Queue size is bounded at 100; saturation drops scheduled checks with a warning and rejects manual enqueue with HTTP 429. No scale or reliability claims are made.

## Verification

Verified locally on Go 1.27.4: `go test ./...`, `go vet ./...`, and `go build -buildvcs=false -o /dev/null ./cmd/gowatch` passed; `go test -coverprofile=coverage.out ./...` measured 52.7% statement coverage; `npm run test:e2e` passed (1 Chromium test); `npm audit --omit=dev` reported 0 vulnerabilities; `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` reported no vulnerabilities. `CGO_ENABLED=1 go test -race ./...` was blocked because `gcc` is unavailable. Both screenshot files were visually inspected: they show the authenticated empty local-preview dashboard and no IP address, URL, credential, or private target. These checks do not establish production readiness or full security/accessibility coverage.

## Roadmap

Next gates: deeper auth/security tests → monitor editing and incidents/metrics → SSE → migrations and retention → accessibility/E2E breadth → CI/Docker validation → public release.

## License

MIT. See [LICENSE](LICENSE).
