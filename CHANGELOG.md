# Changelog

## Unreleased

- Local MVP: loopback-only Go HTTP service; SQLite-backed HTTP(S)/TCP checks with bounded scheduler/workers; monitor dashboard; single-administrator setup, login/logout, expiring hashed sessions, CSRF/origin checks, and per-process login throttling.
- GitHub Actions CI validates Go modules, format, vet, unit tests, Linux race, coverage, build, govulncheck, and Chromium E2E.
- Dashboard E2E covers local TCP UP/DOWN/PAUSED states; README has labeled local screenshots with fixture target fields masked.
- Not implemented: incident lifecycle, metrics, notifications, monitor editing, DNS/TLS-only checks, migrations/retention, Docker packaging. Not production-ready.