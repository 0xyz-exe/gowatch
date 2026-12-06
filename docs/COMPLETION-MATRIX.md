# GoWatch completion matrix

Status reconciled against the local working tree and checks run 2026-12-06. “Partial” means some implementation exists but acceptance is not fully evidenced. The source PRD defines a staged local foundation, not a complete production-monitoring platform; broader capabilities remain explicitly separate from that initial scope.

| Requirement | Status | Evidence / remaining work |
|---|---|---|
| HTTP/HTTPS checks | Implemented, partial verification | `cmd/gowatch`; local fixtures and E2E; adversarial SSRF review remains incomplete. |
| TCP checks | Implemented, partial verification | Controlled TCP fixture E2E and checker tests. |
| DNS-only monitor | Not implemented | No DNS monitor type/handler. |
| TLS-certificate monitor | Not implemented | HTTPS uses Go TLS verification; no certificate-expiry monitor. |
| Scheduler lifecycle | Partial | Bounded scheduler/workers exist; targeted lifecycle/failure coverage remains. |
| Bounded worker pool/queue | Implemented | Five workers, queue capacity 100; saturation tests exist. |
| Monitor CRUD | Partial | Create/read/update/delete/pause/resume/check; update and edit added in local tree and exercised in Chromium. Full API error matrix still incomplete. |
| Incident lifecycle | Not implemented | Basic UP/DOWN status only; no incident state transitions/acknowledgment. |
| Historical availability metrics | Partial | Check history persisted; local `GET /api/v1/monitors/{id}/metrics` computes a trailing 30-day check-success ratio; no incident-based or duration-weighted uptime yet. |
| Data retention | Not implemented | No retention policy/job. |
| Notification providers | Not implemented | No notification integration. |
| REST API | Partial | Existing authenticated monitor/auth endpoints; OpenAPI 3.1 spec added at `docs/openapi.yaml`, served at `/openapi.yaml`; schemas are not yet generated/contract-validated. |
| OpenAPI documentation | Partial | OpenAPI 3.1 document and loopback-served `/openapi.yaml` route added locally; contract validation and complete error/security response schemas remain. |
| Authentication | Implemented, review incomplete | First-admin setup, bcrypt, sessions, login/logout; no recovery/rotation. |
| Authorization/RBAC | Partial | Single administrator gate; no roles or multi-admin model. |
| CSRF/Origin | Implemented, regression-tested | CSRF token and same-origin checks; Origin scheme now matches request TLS state. |
| Real-time updates | Not implemented | Dashboard polls; no SSE/WebSocket. |
| Database persistence | Implemented | SQLite, startup schema creation, check history. |
| Versioned migrations | Not implemented | Schema is created at startup; no migration framework/version ledger. |
| Performance benchmarks | Not implemented | No reproducible benchmark suite/results recorded. |
| Native deployment | Partial | Local binary and Docker image build. |
| Docker runtime, host access | Blocked | Host-network Compose service was internally healthy but Windows host could not reach daemon loopback. |
| Docker bridge, host-only exposure | Failed security gate; reverted | Candidate `127.0.0.1` publication worked from Windows; unauthenticated API returned 401; a separate default-bridge container reached the service directly by container IP. No safe boundary verified. |
| Accessibility | Partial | Automated axe checks/E2E exist; manual keyboard/screen-reader evaluation remains. |
| Linux race verification | Verified | Go 1.27.4 Alpine container with GCC, current mounted worktree: `go test -race -count=1 ./...` passed. |
| Windows-native race verification | Not run | Windows Go has `CGO_ENABLED=0`; do not conflate with Linux-container pass. |
| Statement coverage | Below target | Fresh local `go test -coverprofile=coverage.out ./...` plus `go tool cover -func=coverage.out`: 73.2% overall, 73.1% `cmd/gowatch`. Target 80%. |
| Browser E2E | Partial | Chromium, Firefox and WebKit each passed one scenario on the latest local tree. Added monitor-edit interaction specifically rerun successfully in Chromium; rerun all-engine suite passed. Manual accessibility remains separate. |
| Project-local Hermes skills | Not implemented | No verified project skill package created. |

## Docker boundary experiment

The proposed Compose-only listener used `GOWATCH_ADDR=0.0.0.0:8080` inside the container and `127.0.0.1:8080:8080` on the Windows host, on a dedicated bridge. It passed build/config, container startup, Windows loopback health access (HTTP 200), and unauthenticated monitor API denial (HTTP 401). It **failed** the isolation acceptance test: a helper container on Docker's separate default bridge reached the GoWatch container IP. The GoWatch container, its dedicated network, and test helper were removed; persistent volume was retained. Compose/Dockerfile/source changes for this experiment were reverted. No listener boundary was weakened in the committed source.

**Gate:** do not enable a non-loopback container listener until a control is demonstrated to block direct access from unauthorized networks/containers while preserving Windows-host loopback access, authenticated API behavior, outbound monitoring, persistence, and graceful shutdown. Native default must remain `127.0.0.1:8080`. No public deployment.

## Completion assessment

No defensible overall completion percentage is assigned: the PRD does not enumerate weighted mandatory requirements, and the broader feature list contains unimplemented optional/planned capabilities. The table reports each item independently. The product is not 100% complete, not release-ready, and not production-ready.
