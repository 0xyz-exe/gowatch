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

Current verification (2026-12-03): Go 1.27.4 tests, vet, formatting, build, module verification, and govulncheck pass; Playwright Chromium 1 scenario passes; remote GitHub Actions run 47094063250 on commit aa743acd072148a67d25f2a63502e450b00d01d2 passes including Linux race. Measured statement coverage: 63.6% overall, 63.5% in cmd/gowatch. Local Windows race testing remains unavailable with CGO_ENABLED=0 and no compatible C compiler. E2E uses an isolated temporary DB and controlled TCP fixtures on an explicitly allowlisted local interface; README demo screenshots mask fixture target fields. These are local previews, not production data.

Implemented since the initial brief: login throttling (in-memory, per source IP; five failures per 15-minute window), loopback-only bind enforcement, CI, expanded auth/monitor E2E, populated dashboard screenshots and additional handler tests.

Not implemented or incomplete: password recovery/rotation, multi-admin/RBAC, monitor editing, incident thresholds/history, aggregated availability metrics, SSE, DNS/TLS-only monitors, notifications, retention/versioned migrations/backup workflow, OpenAPI, benchmarks, full accessibility/security audit. Docker image builds; host-network Compose starts and responds inside the daemon network namespace but is not Windows-host reachable. A dedicated-bridge candidate failed cross-bridge isolation and was reverted. Local tests and CI do not constitute production readiness.

## Constraints and acceptance criteria
- Native Go HTTP, no frontend framework.
- SQLite pure-Go driver; parameterized SQL.
- Loopback binding by default; never expose unauthenticated probing service.
- Bound workers and queue; cancel checks on shutdown; test races.
- SSRF protections validated locally, TLS verification retained.
- Every user-visible capability must have deterministic local tests before it is described as verified.

## Risks
The service must remain loopback-only; an unauthenticated local process can manage monitors and trigger outbound checks. DNS validation and custom dialing require further adversarial regression tests. SQLite single-connection mode favors simplicity, not high-throughput claims. Scheduler due-time logic is provisional and needs targeted lifecycle tests. Release remains gated on broader security/accessibility validation and operational packaging.

## Release gates
Deeper authentication/security review (including distributed throttling and reverse-proxy policy); complete CRUD/state semantics; robust incident/metrics; independently reviewed SSRF/rebinding/redirect defenses; broader race/integration tests; real responsive UI/E2E; accessibility and dependency checks; operational docs; CI. Mark features as planned until each gate passes.
