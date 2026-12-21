---
paths:
  - "web/**"
  - "internal/dashserver/**"
  - "internal/cli/dashboard.go"
---

Rules are in `AGENTS.md` section 7 (dashboard security), ADR 0057 and ADR 0059; this adds web-specific detail only. Design reference: https://claude.ai/artifact/N8kvqwmgXVNongtvGUhRPX.

- The server holds no rules and no data. A new screen or action first needs the `acp ... --json` command that provides it, with tests; the server only maps a fixed route to a fixed argv and copies stdout.
- Every `/api` request passes `Allowed` (Host, Origin; a POST must carry a matching Origin; a `Sec-Fetch-Site` other than `same-origin` or `none` is refused). There is no token (ADR 0072); an action route needs a new decision first. Add new routes to the guard test table. Never add CORS headers, never bind another address, never return a secret.
- `web/src` is a Vite app (ADR 0059): React, TypeScript strict, Radix and cmdk, Tailwind utilities over the tokens plus `styles/app.css`, shared components in `components/ui`, every length in rem, never px (ADR 0067, ADR 0070; `rem-only.test.ts`); the run map is custom (ADR 0065). Colour, type, space, radius and motion come from `web/src/tokens/tokens.json`: edit it, run `npm --prefix web run tokens`, never edit `tokens.css`. No external request, no remote font or image, no `dangerouslySetInnerHTML`; server text is rendered as React text. Every state shows a word and a shape, colour is the second signal; keyboard focus stays visible and `prefers-reduced-motion` is respected.
- The page keeps no history of its own beyond the current tab; long-lived data comes from `acp state --json`.
- Tests: Vitest and Testing Library for components, stores and the data client (fixtures in `testdata/web`, reached through a `TESTDATA` constant); Go tests check that `dist` exists, has no external URL and stays under budget. There is no browser in CI; check a visual change by running `acp dashboard`.
- `web/dist` is git-ignored build output (ADR 0066): run `make web` before any build or test that needs the console; only `web/dist/.gitkeep` is tracked, so `go build` works without Node and the dashboard shows a "not built" page. `go test ./web` skips the bundle tests locally and fails under `CI`.
- Size matters: budget `web/dist` under 400 KB gzip (ADR 0059). Add an npm package only with a reason in the pull request; keep the run-time dependencies to React, Radix and cmdk unless an ADR says otherwise.
