# Security Policy

## Deployment warning
This remains an early development snapshot. A single administrator can initialize the instance once; passwords use bcrypt, sessions use random opaque tokens stored hashed and expire after 12 hours. The dashboard and administrative APIs require authentication; state-changing requests require same-origin `Origin` and CSRF token validation. Login throttling is in-memory and per source IP, limited to five failed attempts per 15-minute window; it resets after a successful login and is not shared across processes. Password recovery/rotation, multiple administrators/RBAC, or hardened reverse-proxy cookie configuration does not exist. Keep the service bound to loopback; do not expose it to LAN, proxy, or public networks. Use only authorized targets.

## Implemented controls (not a complete security audit)
HTTP(S) target parsing rejects embedded credentials and unsupported schemes. TLS verification uses Go defaults. HTTP response reads are capped; redirects are bounded, prevent HTTPS downgrade, and revalidate each destination. Custom dialing pins the first validated address. Public addresses are permitted by default; operator-configured `GOWATCH_ALLOWED_CIDRS` can permit selected private unicast addresses. Loopback, link-local, multicast, unspecified, and reserved/documentation ranges are rejected. API JSON bodies are bounded; HTTP server timeouts/header size and response security headers are configured. These controls are not a complete SSRF/DNS-rebinding audit.

## Remaining limitations
Credential recovery/rotation, multiple administrators/RBAC, hardened reverse-proxy cookie handling, incident lifecycle, DNS/TLS-only checks, metrics, and notifications are not implemented. Login rate limiting is implemented per process and source IP (five failures per 15-minute window); it is not distributed. An unauthenticated local process can manage monitors and initiate outbound checks, so the server must remain on loopback and run only with targets the operator is authorized to monitor. Private-CIDR opt-in expands reachable network scope; set the narrowest necessary ranges and do not use untrusted monitor input. This is not production security certification.

## Reporting
Report suspected vulnerabilities privately to the repository maintainer. Include a minimal reproduction, impact, and affected commit. Do not test against third-party targets.
