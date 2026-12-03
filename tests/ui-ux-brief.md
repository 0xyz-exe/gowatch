# UI/UX Design Brief (planned)

## Audience and jobs
Self-hosting operator needs at-a-glance availability, quickest path to a monitor, and clear recent failures. Distinguish observed availability from unknown/no-data periods.

## Visual direction
Original dark-first infrastructure console: deep navy surfaces, restrained teal accent, semantic success/warning/error text+icon labels. Dense desktop summary; mobile single-column cards. Avoid borrowing product branding/assets.

## Information architecture
Overview → monitors → monitor detail/history → incidents → settings. Create/edit flow: type first, validate target/interval/timeout inline, explain network policy, confirm destructive delete. Loading, empty, validation, network error, and stale-data states are first-class.

## Interaction/accessibility
Semantic landmarks and table headers, visible focus, keyboard-operable actions, labels tied to inputs, live announcement for meaningful status changes, reduced motion, text status in addition to color. Mobile monitor table may become labeled stacked records with accessible names preserved. Charts must have textual summaries.

## Data integrity
Render only persisted API data. Unknown is not green; empty results are not 100% uptime. Explain estimate method and coverage. Show actual check time and time range.

## Acceptance (not implemented)
At 390px and 1440px: no horizontal overflow; monitor create/pause/resume/check/delete journey works against authenticated API; reduced-motion, keyboard, accessible names, error recovery checked with Playwright + axe and manual keyboard pass. Current source contains no dashboard, so no screenshots are claimed.