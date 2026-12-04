# GoWatch task tracking

## Verified before current hardening pass
- [x] Public repository `https://github.com/0xyz-exe/gowatch`; `main`; commit `016d962` clean and synchronized when rechecked at start of pass.
- [x] Existing Go 1.27.4 / `net/http` + SQLite app retained; explicit loopback listener check.
- [x] Previous Actions run `47265205323` passed on then-current commit `016d962eb99342e4f9f904b4a236f729d9aa0f11`.
- [x] Prior Chromium fixture E2E and project publication/screenshots verified; see README.
- [x] Prior committed suite coverage: 63.6% overall (52.7% baseline). Current working-tree suite: 68.4% overall, 68.3% package.

## Current-pass changes / evidence (not yet published)
- [x] `sameOrigin` now requires explicit loopback IP plus port and Origin scheme matching the request scheme. Regression first failed on `https` Origin sent to `http`, then focused and full Go tests passed.
- [x] Linux container race check passed on current mounted working tree: Go 1.27.4, Alpine, GCC; `go test -race -count=1 ./...`.
- [x] Compose image built and service started; logs show listener at `127.0.0.1:8080`. A helper container sharing the app network namespace received `/healthz` response `{"status":"ok"}`. `docker compose stop --timeout 10 gowatch` exited 0; test stack removed, named volume preserved.
- [x] Windows host could not reach app at container loopback. Host-network mode shares the Linux Docker daemon/VM network namespace, not Windows host loopback; the app binds container/daemon loopback, not its container interface. No app bind was widened.
- [x] Go tests/vet/build/govulncheck passed; coverage **68.7% total**, **68.6% package**. Chromium passed 1 E2E; Firefox timed out once then passed 1 on rerun. WebKit: 1 E2E passed in previous current-source run.
- [x] Compose config, Docker build and `git diff --check` passed. `README.md` and `SECURITY.md` updated; final checklist update in progress.
- [ ] Do not use current Compose host-network setup as a Windows host-accessible runtime. Candidate only: container-specific `GOWATCH_ADDR=0.0.0.0:8080` plus `127.0.0.1:8080:8080` port publication. This changes container-interface exposure; requires a scoped threat review and explicit approval before applying.
- [ ] Commit/push reviewed files and verify CI against exact published head.

## Remaining after this pass
- [ ] Manual accessibility review; axe is not WCAG conformance.
- [ ] 80% coverage goal; current statement coverage 68.7% total.
- [ ] Windows-native race test unavailable (`CGO_ENABLED=0`); Linux-container race test passed. No claim of Windows race verification.
- [ ] Full independent security audit; password recovery/RBAC, incident lifecycle, DNS/TLS-only checks, metrics, notifications and versioned migrations remain outside MVP.
- [ ] Container-only non-loopback bind/publication design not implemented, pending security review and explicit authorization. Native default remains loopback-only.
- [ ] `v0.1.0` release deferred; no production-readiness claim.
- [ ] Project-local Hermes skills deferred until patterns stabilize.

**Boundary:** keep the service loopback-only; use only owned or explicitly authorized targets. Local screenshots are simulated fixtures, not production evidence.