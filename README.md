# GoWatch

[![CI](https://github.com/0xyz-exe/gowatch/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/0xyz-exe/gowatch/actions/workflows/ci.yml)

**Monitor everything. Know before it breaks.**

A self-hosted availability monitor built with Go. This early development snapshot supports local HTTP(S) and TCP checks with single-administrator authentication; it is not production-ready.

## Preview

**Local fixture demo:** captured by Playwright with an isolated temporary database and controlled TCP fixtures. The UI shows a successful endpoint, an unavailable endpoint, and a paused endpoint after real checks; these are generated local test states—not external monitoring, incidents, or production data. Fixture target fields are redacted in screenshots.

![GoWatch dashboard with local demo monitor states](docs/screenshots/dashboard-dark.png)

**Mobile dashboard, same local fixture demo:**

![GoWatch mobile dashboard with local demo monitor states](docs/screenshots/mobile-dashboard.png)

Monitor detail and incident views are not implemented; no screenshots claim otherwise.

## Current status

**Implemented:** HTTP(S)/TCP checks, SQLite check history, bounded scheduler/workers, first-admin setup, bcrypt passwords, hashed expiring sessions, login/logout, authenticated APIs, CSRF/origin checks, per-process login throttling, and loopback-only binding. CI runs Go checks, race tests, vulnerability scanning, and Chromium E2E. The dashboard supports create/list/search/pause/resume/manual-check/delete.

**Current verification:** Go 1.27.4: full tests, `go vet`, module verification, build, and `govulncheck` passed. Linux container `go test -race -count=1 ./...` passed against the current mounted working tree (Go 1.27.4, Alpine, GCC); Windows-native race testing remains unavailable (`CGO_ENABLED=0`). Overall Go statement coverage: **68.7%** (`cmd/gowatch`: **68.6%**). Playwright: **1 E2E passed in each of Chromium, Firefox, and WebKit** on rerun; one Firefox run timed out transiently before a successful rerun. Docker image build and Compose config passed. Compose started and logged the app; `/healthz` returned `{"status":"ok"}` from a helper container sharing the app network namespace; graceful `docker compose stop` exited 0. Windows host access to the service did not work with the app bound to container loopback. The source change was published at `c58f1ec`; final-head CI passed. Docker boundary experiment and remaining requirements are tracked in [completion matrix](docs/COMPLETION-MATRIX.md) and [TASK.md](TASK.md). GitHub Actions status: see [workflow runs](https://github.com/0xyz-exe/gowatch/actions/workflows/ci.yml).

**Limitations:** no password recovery/rotation, multi-admin/RBAC, monitor editing, incident lifecycle, DNS/TLS-only monitors, notifications, or versioned migrations. Login throttling is in-memory and per source IP (5 failures per 15-minute window), not distributed. Automated axe scans and three-browser E2E checks are not full manual accessibility or security audits. Existing host-network Compose was internally healthy but not reachable from the Windows host. A dedicated-bridge candidate allowed Windows loopback access but failed the required cross-bridge isolation check; it was reverted. Docker host access remains blocked pending verified isolation. Keep the native service bound to loopback; do not expose it publicly. This is an early MVP snapshot, not production-ready.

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

Latest local verification (Go 1.27.4): `go mod verify`, `go test -count=1 ./...`, `go vet ./...`, `go test -coverprofile=coverage.out ./...`, `go build -buildvcs=false ./cmd/gowatch`, and `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` passed. `npm audit` reported zero vulnerabilities. Overall coverage is **68.7%** (`cmd/gowatch`: **68.6%**). Windows-native `go test -race ./...` is blocked by `CGO_ENABLED=0`; Linux container race passed on the current working tree. CI remains unverified for the current change until publication. Playwright passed 1 E2E in each Chromium, Firefox, and WebKit. axe-core found and drove a visible-label fix; desktop/mobile dashboard and login scans pass WCAG 2.1 A/AA-tagged automated rules. This is not full manual accessibility conformance.

The local Docker image builds as non-root. Compose uses host networking to retain the loopback bind; config validation, container startup, log inspection, in-container `/healthz`, and graceful stop passed. The health request ran from a helper sharing the app network namespace. Windows Docker Desktop did not forward that Linux daemon/VM loopback to the Windows host. No port publication was configured. Screenshots show local TCP fixture results; targets masked. No production readiness or complete security conformance claim.

## Roadmap

Next gates: broader auth/network/concurrency tests → monitor editing and incident/metrics capabilities → SSE → migrations and retention → accessibility review → Docker packaging → release review.

## License

MIT. See [LICENSE](LICENSE).
