# GoWatch task tracking

## Local continuation status — 2026-12-06
- [x] Preserved the existing local changes; no branch switch, commit, push, or release.
- [x] Added monitor update API/UI (`PUT /api/v1/monitors/{id}`); edit flow passed Chromium E2E and all-browser E2E.
- [x] Added 30-day recorded-check availability endpoint and unit test.
- [x] Added OpenAPI 3.1 YAML file and local `/openapi.yaml` route; YAML syntax parses. Contract-completeness validation is still pending.
- [x] Fresh `go test -count=1 ./...`, `go vet ./...`, build, `go mod verify`, `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`, and `npm audit`: pass / zero vulnerabilities.
- [x] Playwright E2E: Chromium, Firefox, WebKit each pass on the latest local tree; edit interaction tested on Chromium and included in 3-engine run.
- [x] `git diff --check` passed. Latest statement coverage: **73.2% overall, 73.1% package**; target 80% remains unmet.
- [ ] Latest local edits have not been race-tested on Linux. Windows race test blocked by `CGO_ENABLED=0`.

## Latest Docker boundary investigation (not committed)
- [x] Started a candidate dedicated bridge configuration with `0.0.0.0:8080` container bind and `127.0.0.1:8080:8080` host publication; native app default remained loopback.
- [x] Image build/config passed. Windows host `127.0.0.1` `/healthz` returned 200; unauthenticated monitor API returned 401.
- [x] Security boundary test **failed**: a helper on Docker's separate default bridge reached the service directly at its bridge IP. This violates cross-container isolation requirement.
- [x] Stopped/removed only candidate GoWatch container/network; reverted Dockerfile, Compose and Go code changes. Persistent volume retained. No container non-loopback listener remains active.
- [x] `SECURITY.md` records the access result and blocker.
- [ ] Design an isolation control that blocks unauthorized bridge/container routes while retaining host-loopback publication and outbound checks. Verify host access, non-loopback interfaces, same/other network containers, auth, persistence, graceful stop before enabling.

## Remaining after this pass
- [ ] Manual keyboard/screen-reader review; automated axe is not WCAG conformance.
- [ ] 80% coverage gate: currently 73.2% total, 73.1% package.
- [ ] Linux race run must be rerun on this changed tree; Windows-native race unavailable (`CGO_ENABLED=0`).
- [ ] Product scope remaining: DNS/TLS-expiry checks, incident lifecycle, notification providers, data retention, versioned migrations/backup, SSE, multi-admin/RBAC and password recovery/rotation, reproducible benchmarks, project-local Hermes skills; see `docs/COMPLETION-MATRIX.md`.
- [ ] Broader independent security audit; OpenAPI contract validation; incident/metrics completeness.
- [ ] Docker runtime blocked: Docker daemon unavailable; prior bridge candidate failed cross-container isolation. Preserve loopback-only bind.
- [ ] `v0.1.0` release deferred; no production-readiness claim.

**Boundary:** keep the service loopback-only; use only owned or explicitly authorized targets. Local screenshots are simulated fixtures, not production evidence.