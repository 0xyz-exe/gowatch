# GoWatch delivery status

**Assessment date:** 2026-12-04
**Repository:** `0xyz-exe/gowatch`, `main`
**Latest verified commit:** `c58f1ecd61800cea0d6d0873acd165a015d31c9f` (prior to current documentation-only changes)
**Release:** none. **Production readiness:** not claimed.

## Summary

GoWatch is a functioning self-hosted monitoring MVP, not a completed full-feature product. The PRD describes an initial local foundation; requested broader features are classified individually in [COMPLETION-MATRIX.md](COMPLETION-MATRIX.md). An aggregate completion percentage is not meaningful: no weighted, approved requirement set exists, and the expanded feature list mixes core foundation items with unimplemented capabilities.

## Verification evidence

| Check | Status | Evidence |
|---|---|---|
| Go unit/integration suite | PASS | `go test -count=1 ./...` on current source before documentation-only edits. |
| Go vet/build | PASS | `go vet ./...`; `go build -buildvcs=false -o /dev/null ./cmd/gowatch`. |
| Go race | PASS — Linux container | Go 1.27.4, Alpine, GCC; current source mounted into container: `go test -race -count=1 ./...`. |
| Go race | NOT RUN — Windows native | Windows Go environment has `CGO_ENABLED=0`; Linux result is not a Windows result. |
| Coverage | PASS, target unmet | `go test -coverprofile=coverage.out ./...`; `go tool cover -func=coverage.out`: **68.7% overall**, **68.6% `cmd/gowatch`**. Target: 80%. |
| govulncheck | PASS | `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`: no vulnerabilities found. |
| npm audit | PASS | 0 vulnerabilities. |
| Playwright | PASS with one transient failure | Chromium: 1 passed; Firefox: 1 timeout, then 1 passed on rerun; WebKit: 1 passed. |
| Compose config/image | PASS | `docker compose config`; `docker build --pull -t gowatch:local .`. |
| Compose runtime (existing host network) | PARTIAL | Container started, log showed `127.0.0.1:8080`; health passed from a helper sharing the service network namespace; graceful stop exited 0. Windows host cannot reach daemon/VM loopback. |
| Bridge networking host access | PASS, isolation gate FAIL | Candidate with container `0.0.0.0:8080`, Windows publication `127.0.0.1:8080:8080`, dedicated bridge: Windows `/healthz` HTTP 200; unauthenticated monitor API HTTP 401. A container on Docker's separate default bridge reached the service at its bridge IP. Candidate reverted; no boundary verified. |
| Accessibility | PARTIAL | Existing automated axe and browser scans; manual keyboard and screen-reader conformance not performed. |
| GitHub Actions | PASS on previous latest source commit | Run [47297189441](https://github.com/0xyz-exe/gowatch/actions/runs/47297189441), conclusion success, exact head SHA `c58f1ecd61800cea0d6d0873acd165a015d31c9f`. Current docs-only changes require a new run after publication. |

## Docker security decision

The original Compose file remains unchanged and uses `network_mode: host`; this is not Windows-host-accessible in the tested Docker Desktop configuration. The authorized candidate bridge setup was tested with explicit host-loopback publication and a dedicated non-attachable network. Host-only publication did not prevent direct container-IP access from a different default bridge. We stopped and removed only the candidate GoWatch container/network and reverted the candidate app, Dockerfile, and Compose changes. The persistent volume was retained. No container-specific wildcard listener is currently enabled.

**Blocker:** produce and verify a network policy that allows Windows host access only via `127.0.0.1`, prevents access from unrelated container networks and other host interfaces, and preserves outbound monitoring, authentication, persistence, and graceful shutdown. Do not enable the candidate until this passes.

## Remaining requirements

Not implemented or partially implemented: DNS-only monitoring, certificate-expiry monitoring, monitor update/edit, incident lifecycle, aggregated availability metrics, retention, notifications, complete API contract/OpenAPI, SSE, versioned migrations/backup, performance benchmarks, manual accessibility review, broad independent security audit, project-local reusable Hermes skills, 80% coverage target, and verified Windows-host Docker networking. See [COMPLETION-MATRIX.md](COMPLETION-MATRIX.md) and [TASK.md](../TASK.md).

## Publication and repository

At the last remote read, local `main` and `origin/main` were synchronized at `c58f1ecd61800cea0d6d0873acd165a015d31c9f`, worktree clean, with successful CI on that SHA. The current report/matrix and status reconciliations are new documentation changes and are not yet committed or CI-verified. No release or public deployment was created. Screenshots were not regenerated; prior verified assets remain unchanged.
