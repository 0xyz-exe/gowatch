# Technology

- Go 1.27.4 (`net/http`, `context`, `sync`, `net`, `log/slog`, stdlib JSON/testing).
- SQLite via `modernc.org/sqlite` v1.64.0, pure Go.
- Vanilla HTML/CSS/JS static dashboard with authenticated monitor management.
- Build/test: Go 1.27.4 toolchain; Playwright Chromium E2E. GitHub Actions runs module verification, formatting, vet, unit tests, race detector, coverage, build, govulncheck, and Chromium E2E on main pushes/PRs.

Version choice follows official Go release metadata checked during setup. Keep dependency updates deliberate; run tests, `go vet`, race and vulnerability checks before release.