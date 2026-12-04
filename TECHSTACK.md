# Technology

- Go 1.27.4 (`net/http`, `context`, `sync`, `net`, `log/slog`, stdlib JSON/testing).
- SQLite via `modernc.org/sqlite` v1.64.0, pure Go.
- Vanilla HTML/CSS/JS static dashboard with authenticated monitor management.
- Build/test: Go 1.27.4 toolchain; Playwright Chromium, Firefox, and WebKit E2E. GitHub Actions CI includes module verification, formatting, vet, unit tests, race detector, coverage, build, govulncheck, browser E2E, and Docker build. Current working-tree Linux container race test passed; Windows-native race remains unavailable (`CGO_ENABLED=0`). Docker runtime health was verified from a helper sharing the app container network namespace; Windows host forwarding with loopback bind is not working.

Version choice follows official Go release metadata checked during setup. Keep dependency updates deliberate; run tests, `go vet`, race and vulnerability checks before release.