# Product Requirements — GoWatch

## Product
GoWatch provides authorized operators a self-hosted view of service availability. Intended users: developers, small teams, and system administrators. Initial delivery is staged; current code is a non-production local foundation.

## Problem and goals
Operators need controlled, persistent availability observations without a mandatory hosted SaaS. Initial engineering goals: HTTP/TCP checks, bounded concurrency, persistent results, safe defaults, observable failures.

## Users and journeys
1. Operator starts the service on loopback.
2. Operator creates a public HTTP or TCP endpoint monitor over local API.
3. Scheduler and manual action enqueue bounded checks.
4. Operator reads status and recent check history.

## Current scope
Implemented locally: monitor create/list/get/delete/pause/resume/manual check; HTTP(S) and TCP host:port checks; SQLite-backed history; dashboard create/list/search/pause/resume/check/delete; bounded queue/workers; loopback-only startup guard; health/readiness; first-admin setup/login/logout, bcrypt passwords, hashed expiring sessions, authenticated monitor APIs, same-origin+CSRF mutation checks.

Verified locally after auth changes: Go test suite passed; `go vet` and application build passed; race tests passed with CGO enabled; Playwright passed one Chromium scenario covering administrator setup, monitor create/manual success/pause/search/delete, and screenshot capture. Current total statement coverage 49.2%. E2E fixture uses a host private IPv4 interface with a generated /32 allowlist in isolated testing; screenshots are local previews, not captured from a published release.

Not implemented: login throttling, password recovery/rotation, multi-admin/RBAC, monitor editing, incident thresholds/history, metrics, SSE, DNS/TLS-only monitor, notifications, retention/versioned migrations/backup workflow, Docker, CI, formal accessibility audit. Local checks are not a full security review or production gate.

## Constraints and acceptance criteria
- Native Go HTTP, no frontend framework.
- SQLite pure-Go driver; parameterized SQL.
- Loopback binding by default; never expose unauthenticated probing service.
- Bound workers and queue; cancel checks on shutdown; test races.
- SSRF protections validated locally, TLS verification retained.
- Every user-visible capability must have deterministic local tests before it is described as verified.

## Risks
Unauthenticated administrative routes are a release blocker; deployment beyond loopback prohibited. DNS validation and custom dialing require adversarial regression tests. SQLite single-connection mode favors simplicity, not high-throughput claims. Scheduler due-time logic is provisional and needs targeted validation.

## Release gates
Deeper authentication/security review (including distributed throttling and reverse-proxy policy); complete CRUD/state semantics; robust incident/metrics; independently reviewed SSRF/rebinding/redirect defenses; broader race/integration tests; real responsive UI/E2E; accessibility and dependency checks; operational docs; CI. Mark features as planned until each gate passes.
