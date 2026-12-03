# Style guide

- Format Go with `gofmt`; keep packages small and error paths explicit.
- Use `context.Context` for I/O and bound queues, bodies, and timeouts.
- Parameterize SQL. Never log secrets or raw target errors.
- Keep UI semantic, keyboard-operable, responsive, and never rely only on color.
- Document unsupported behavior honestly; tests must use controlled local endpoints.