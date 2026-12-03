# Technology

- Go 1.27.4 (`net/http`, `context`, `sync`, `net`, `log/slog`, stdlib JSON/testing).
- SQLite via `modernc.org/sqlite` v1.64.0, pure Go.
- Vanilla HTML/CSS/JS static files; currently placeholder directory only.
- Build/test: Go toolchain. Browser testing, Docker, CI not yet configured.

Version choice follows official Go release metadata checked during setup. Keep dependency updates deliberate; run tests, `go vet`, race and vulnerability checks before release.