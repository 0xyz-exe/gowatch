# Architecture (current snapshot)

```mermaid
flowchart LR
  Scheduler -->|bounded queue 100| WorkerPool[5 workers]
  API -->|manual check| WorkerPool
  WorkerPool --> Checker[HTTP/TCP checker]
  Checker --> SQLite[(SQLite WAL)]
  API --> SQLite
  Browser -->|local static files| HTTP
  HTTP --> API
```

The application runs as one Go process. `database/sql` uses the pure-Go modernc SQLite driver with one connection; schema creation runs at startup. A five-second scheduler submits due enabled monitors to a bounded channel (capacity 100). Five workers use a per-monitor in-flight guard. Results and basic UP/DOWN status persist in SQLite. Queue-full scheduled checks are logged and dropped; manual checks return 429. Authentication tables use the same DB. First-admin setup is transactional, passwords use bcrypt, random session and CSRF tokens are stored as SHA-256 digests, session lifetime is 12 hours, and browser writes require same-origin plus CSRF token validation.

## Container networking
Compose currently uses `network_mode: host`; with Docker Desktop this is the Linux daemon/VM network namespace, not Windows host networking. The process listens on `127.0.0.1:8080` in that Linux host namespace. A helper sharing that namespace successfully fetched `/healthz`; the Windows host could not reach that daemon/VM loopback. No port is published. The native default remains loopback-only. A future container-only `GOWATCH_ADDR=0.0.0.0:8080` with a published `127.0.0.1:8080:8080` could permit Windows host access, but exposes the service on container interfaces and requires a separate threat review and explicit approval; it is not enabled or verified.

Shutdown cancels app context, calls HTTP server shutdown with a ten-second deadline, waits for scheduler/workers, then closes DB. Cancellation and bounded shutdown are implemented; broader lifecycle/recovery behavior still needs integration testing.

## Boundaries / known gaps
Dashboard and monitor APIs require the single administrator session. Initial setup is first-use only. Startup rejects non-loopback IP binds. Login rate limiting is in-memory and per source IP (five failed attempts per 15-minute window); it is not shared across processes. Password recovery/rotation, multi-admin/RBAC, and hardened reverse-proxy cookie configuration are absent. Destination validation rejects non-global addresses after DNS resolution and on redirects; custom dialing pins the first validated IP. Explicit `GOWATCH_ALLOWED_CIDRS` allows selected private unicast destinations, while loopback, link-local, multicast and unspecified addresses remain blocked. This opt-in broadens SSRF impact: configure only networks the operator owns or is authorized to monitor. Full DNS rebinding and IPv4/IPv6 security review remains outstanding. SQLite schema is startup-created, not versioned. No SSE, notifications, incident transitions, or metrics yet.
