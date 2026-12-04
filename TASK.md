# GoWatch task tracking

## Verified before current hardening pass
- [x] Public repository `https://github.com/0xyz-exe/gowatch`; `main`; commit `016d962` clean and synchronized when rechecked at start of pass.
- [x] Existing Go 1.27.4 / `net/http` + SQLite app retained; explicit loopback listener check.
- [x] Previous Actions run `47265205323` passed on then-current commit `016d962eb99342e4f9f904b4a236f729d9aa0f11`.
- [x] Prior Chromium fixture E2E and project publication/screenshots verified; see README.
- [x] Prior committed suite coverage: 63.6% overall (52.7% baseline). Current working-tree suite: 68.4% overall, 68.3% package.

## Latest Docker boundary investigation (not committed)
- [x] Started a candidate dedicated bridge configuration with `0.0.0.0:8080` container bind and `127.0.0.1:8080:8080` host publication; native app default remained loopback.
- [x] Image build/config passed. Windows host `127.0.0.1` `/healthz` returned 200; unauthenticated monitor API returned 401.
- [x] Security boundary test **failed**: a helper on Docker's separate default bridge reached the service directly at its bridge IP. This violates cross-container isolation requirement.
- [x] Stopped/removed only candidate GoWatch container/network; reverted Dockerfile, Compose and Go code changes. Persistent volume retained. No container non-loopback listener remains active.
- [x] `SECURITY.md` records the access result and blocker.
- [ ] Design an isolation control that blocks unauthorized bridge/container routes while retaining host-loopback publication and outbound checks. Verify host access, non-loopback interfaces, same/other network containers, auth, persistence, graceful stop before enabling.

## Remaining after this pass
- [ ] Manual accessibility review; axe is not WCAG conformance.
- [ ] 80% coverage goal; current statement coverage 68.7% total, 68.6% package.
- [ ] Windows-native race test unavailable (`CGO_ENABLED=0`); Linux-container race test passed on current working tree; Windows-native race not claimed.
- [ ] Full independent security audit; password recovery/RBAC, incident lifecycle, DNS/TLS-only checks, metrics, notifications, OpenAPI, migrations/retention, performance benchmarks and project-local skills remain incomplete or require scope traceability; see `docs/COMPLETION-MATRIX.md`.
- [ ] Windows-host Docker support blocked: approved candidate failed separate-bridge isolation; current Compose remains host-network, not a verified Windows-accessible runtime.
- [ ] Commit/push latest security evidence and verify CI at exact head.
- [ ] `v0.1.0` release deferred; no production-readiness claim.

**Boundary:** keep the service loopback-only; use only owned or explicitly authorized targets. Local screenshots are simulated fixtures, not production evidence.