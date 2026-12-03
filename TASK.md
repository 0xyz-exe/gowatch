# GoWatch task tracking

## Verified
- [x] Public repository `https://github.com/0xyz-exe/gowatch`; default branch `main`; current starting commit `aa743acd072148a67d25f2a63502e450b00d01d2`.
- [x] Existing Go 1.27.4 / native `net/http` + SQLite implementation retained; startup rejects non-loopback IP binds.
- [x] Current local tests, `go vet`, build, module verification, security scans and Chromium journey rechecked; details in README.md.
- [x] CI workflow `.github/workflows/ci.yml` added with pinned Actions, race, govulncheck and Chromium E2E.
- [x] Remote Actions run `47094063250` passed on workflow commit `aa743acd072148a67d25f2a63502e450b00d01d2`.
- [x] E2E now exercises setup/login/rejection/logout, authenticated create/check/delete, UP/DOWN/PAUSED/Resume, mobile overflow and saved local demo screenshots.
- [x] Screenshots regenerated from controlled TCP fixtures; local fixture target fields are masked. Detail and incident views do not exist.
- [x] Focused CRUD/dashboard/security-header handler tests added; Go statement coverage measured 63.6% overall.

## Remaining
- [ ] Finish screenshot/doc review, reconcile final diff and publish remaining changes to `main`.
- [ ] Local race run unavailable: `CGO_ENABLED=0`, `CC=gcc`, and `gcc` absent. Linux CI race passed; keep statuses distinct.
- [ ] Docker CLI exists, Docker daemon unavailable. No Dockerfile/Compose config yet; local runtime checks not run.
- [ ] Accessibility review incomplete (no axe audit or full keyboard/contrast evaluation); Playwright mobile check is narrow.
- [ ] Expand focused critical-path tests where justified; current overall coverage 63.6%, target 80% not reached.
- [ ] CI currently omits Docker validation; add only if a safe build context is implemented and supported.
- [ ] Inspect current screenshots and exact final diff/security allowlist, then commit and push remaining work.
- [ ] Release `v0.1.0` deferred: no container validation, incomplete security/accessibility checks and limited coverage.
- [ ] Project-local Hermes skills not extracted; defer until implementation stabilizes.

**Boundary:** keep the service loopback-only; use only owned or explicitly authorized monitoring targets. Demo fixture data is local test data, not production evidence. No production-readiness claim.