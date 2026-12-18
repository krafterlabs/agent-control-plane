---
paths:
  - "web/**"
  - "internal/dashserver/**"
  - "internal/cli/dashboard.go"
---

Rules are in `AGENTS.md` section 7 (dashboard security), ADR 0057 and ADR 0059; this adds web-specific detail only. Design reference: https://claude.ai/artifact/N8kvqwmgXVNongtvGUhRPX.

- The server holds no rules and no data. A new screen or action first needs the `acp ... --json` command that provides it, with tests; the server only maps a fixed route to a fixed argv and copies stdout.
- Every `/api` request passes `Allowed` (Host, Origin, token). Add new routes to the guard test table. Never add CORS headers, never bind another address, never return a token or a secret.
- `web/index.html` is one file: plain JavaScript and inline SVG, no framework, no build step, no external request, no font or image, at most 48 KB. Server text goes in with `textContent` or `createElement`, never `innerHTML`. Every state shows a word and a shape, colour is the second signal; keyboard focus stays visible and `prefers-reduced-motion` is respected.
- The page keeps no history of its own beyond the current tab; long-lived data comes from `acp state --json`.
- Page tests are Go tests over the file text and `testdata/web/state.json`, reached through a `TESTDATA` constant. There is no Node and no browser in CI; check a visual change by running `acp dashboard` and opening it.
- Binary size matters: the dashboard adds about 0.5 MB, almost all of it the standard library HTTP server. Do not add a dependency for the web side.
