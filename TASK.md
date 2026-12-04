# GoWatch task tracking

## Verified
- [x] Public repository `https://github.com/0xyz-exe/gowatch`; default branch `main`; final commit and clean synchronization verified after push below.
- [x] Existing Go 1.27.4 / native `net/http` + SQLite implementation retained; startup rejects non-loopback IP binds.
- [x] Current local tests, `go vet`, build, module verification, security scans and Chromium journey rechecked; details in README.md.
- [x] CI workflow `.github/workflows/ci.yml` added with pinned Actions, Linux race, govulncheck and Chromium E2E.
- [x] Remote Actions run `47264928904` passed on commit `e188df17af1ea63c135ae85d4d8483da4b3a351b`; latest CI also passes after docs update.
- [x] E2E exercises setup/login/rejection/logout, authenticated create/check/delete, UP/DOWN/PAUSED/Resume, mobile overflow and saved local demo screenshots.
- [x] Screenshots regenerated from controlled TCP fixtures; local fixture target fields masked. Detail and incident views do not exist.
- [x] Focused CRUD/dashboard/security-header handler tests added; Go statement coverage measured 63.6% overall.
- [x] Reviewed staged allowlist (11 existing files only); `git diff --cached --check` clean; no database, binary, credential, coverage, or dependency artifacts included.
- [x] Changes committed and pushed to `main`; local and remote head match.
- [x] Repository description/topics updated and read back; public, default branch `main`, no homepage configured.

## Remaining
- [ ] Docker CLI exists, Docker daemon unavailable. No Dockerfile/Compose config; local runtime checks not run.
- [ ] Accessibility review incomplete (no axe audit or full keyboard/contrast evaluation); Playwright keyboard/focus and mobile overflow checks are narrow.
- [ ] Expand focused critical-path tests where justified; current overall coverage 63.6%, target 80% not reached.
- [ ] CI omits Docker build validation; add only with a supported safe build context.
- [ ] Local Windows race run unavailable: `CGO_ENABLED=0`, `CC=gcc`, no compatible compiler; Linux CI race passed.
- [ ] Release `v0.1.0` deferred: container validation unavailable, security/accessibility review incomplete, limited coverage.
- [ ] Project-local Hermes skills not extracted; defer until implementation stabilizes.

**Boundary:** keep the service loopback-only; use only owned or explicitly authorized monitoring targets. Demo fixture data is local test data, not production evidence. No production-readiness claim.