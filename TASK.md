# GoWatch task tracking

## Verified before current hardening pass
- [x] Public repository `https://github.com/0xyz-exe/gowatch`; `main`; commit `016d962` clean and synchronized when rechecked at start of pass.
- [x] Existing Go 1.27.4 / `net/http` + SQLite app retained; explicit loopback listener check.
- [x] Previous Actions run `47265205323` passed on then-current commit `016d962eb99342e4f9f904b4a236f729d9aa0f11`.
- [x] Prior Chromium fixture E2E and project publication/screenshots verified; see README.
- [x] Prior committed suite coverage: 63.6% overall (52.7% baseline). Current working-tree suite: 68.4% overall, 68.3% package.

## Current-pass changes / evidence (not yet published)
- [x] Added regression test proving `sameOrigin` accepted attacker-controlled DNS Host values; observed expected red failures for DNS, wildcard, and missing-port hosts.
- [x] `sameOrigin` now requires explicit loopback IP plus port. Focused auth/CSRF regression tests and `go test ./...` pass.
- [x] Coverage now 68.6% overall, 68.5% `cmd/gowatch`; new scheduler, queue-saturation and controlled TCP dial tests explain increase.
- [x] Full local Go tests, vet, module verification, build and `govulncheck` passed; latest `go test -race ./...` locally blocked because `CGO_ENABLED=0`.
- [x] Axe scans pass for authenticated dashboard desktop/mobile and login; measured text/status colors meet sampled WCAG contrast thresholds (automated check only).
- [x] npm audit: 0 vulnerabilities. Playwright Chromium, Firefox and WebKit each: 1 passed.
- [x] Docker image builds as non-root; Compose config parses; actual Windows Docker Desktop health-check smoke failed with strict loopback listener.
- [x] Added axe scans; initial scan found visible-label mismatch, fixed by removing incorrect brand-link aria-label.
- [x] Added multi-stage non-root Dockerfile, `.dockerignore`, and Compose host-network candidate config. Windows runtime remains unverified/failed.
- [x] Updated SECURITY.md, README.md and SKILLS.md with verified results/limitations.
- [x] CI workflow edited for Docker image build and Firefox/WebKit E2E, in addition to existing checks; requires remote CI run before verified.
- [ ] Compose host-network runtime smoke failed in Windows Docker Desktop: container starts and logs the explicit listener, but the listener is unreachable from host. Temporary stack was removed. Never widen app bind to `0.0.0.0` to bypass loopback policy.
- [ ] Remote publication, final-head CI, read-back and verified release gate remain pending.

## Remaining after this pass
- [ ] Manual accessibility evaluation (keyboard-only, focus sequencing, contrast, screen reader); automated axe is not WCAG conformance.
- [ ] Coverage goal 80% not reached; scheduler lifecycle, HTTP/TCP failure cases, DB errors and app lifecycle remain weak/uncovered.
- [ ] Windows race detector unavailable: `CGO_ENABLED=0`, no GCC/Clang; Linux CI race coverage only.
- [ ] Full external security audit, stronger distributed rate limiting/admin recovery/RBAC, incident lifecycle, DNS/TLS-only checks, metrics, notifications, schema migrations remain outside MVP.
- [ ] Docker bind/network design unresolved under mandatory app loopback bind; container image build/config checks passed, runtime API test failed. Do not claim runtime validation.
- [ ] `v0.1.0` release deferred pending review and release gates. No production-readiness claim.
- [ ] Project-local Hermes skills deferred until patterns stabilize.

**Boundary:** keep the service loopback-only; use only owned or explicitly authorized targets. Local screenshots are simulated fixtures, not production evidence.