# GoWatch task tracking

- [x] Implement authenticated monitor service, SQLite persistence, bounded workers, scheduler, HTTP/TCP checks, loopback-only bind, CSRF/origin protection, and per-process login throttling.
- [x] Reconcile README and SECURITY status against current implementation and recent local verification.
- [x] Run Go 1.27.4 checks: `go test ./...`, `go vet ./...`, build; all passed.
- [x] Run statement coverage: 52.7% (`go test -coverprofile=coverage.out ./...`, `go tool cover -func=coverage.out`).
- [x] Run Playwright E2E on current tree: `npm run test:e2e`; 1 Chromium test passed.
- [x] Run `npm audit --omit=dev`; 0 vulnerabilities.
- [x] Run `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`; no vulnerabilities found.
- [x] Inspect both README screenshot assets; no IP addresses, URLs, credentials, or private targets visible.
- [ ] Run local race test; blocked because `gcc` is unavailable for CGO (`CGO_ENABLED=1 go test -race ./...`).
- [ ] Complete secret scanning, Docker/CI validation, broader accessibility/E2E and security review.
- [x] Review and publish the exact 33-file allowlist to `https://github.com/0xyz-exe/gowatch`; local commit `70bb7ab943ef5893cd0ab99eb878b222fa176c20` is on public `main`; remote tree/assets/readme/metadata read-back verified.
- [ ] Add CI workflows and verify remote CI; the repository currently has no workflows or runs.
- [ ] Add remaining product scope: monitor editing, incident lifecycle/history, metrics, migrations/retention, SSE, DNS/TLS-only checks, notifications.
- [ ] Release only after documented release gates pass.

**Current status:** local project on intended `main` branch, no local Git commits, remote repo currently empty. `git` works via `C:/Program Files/Git/cmd/git.exe`; prior UCRT Git entry returns permission denied. Do not expose the application beyond loopback or claim production readiness. Publication remains pending review of the complete allowlist and all release checks.

This checklist reflects current observed state; prior checks are historical unless restated above.