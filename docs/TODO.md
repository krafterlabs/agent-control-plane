# TODO

What is left, by who can unblock it. Finished work is in [CHANGELOG.md](../CHANGELOG.md), decisions in [ADR.md](ADR.md), structure in [HLD.md](HLD.md), rules in [AGENTS.md](../AGENTS.md). Delete an item when it is done.

## Plan: web console feedback (2026-12-21)

Owner feedback on the preview (port 6911). Do these before the P items below. Same Rules as below (no git, test first, scratch homes only).

**Next, in priority order** (checkpoint 2026-12-21: everything below the line is built and tested; web 173/173, `make test` green except one e2e test, now fixed and rerun):
1. Owner: restart the real dashboard to get the new UI: `kill 68969`, then `acp dashboard --ensure --open`. Nothing else to do for the UI; `make web` runs as part of `make build` and `make setup`.
2. Owner decision W8 (no cookie): (a) drop the token and rely on the Host and Origin checks, which already stop other websites (recommended for a single-user tool; changes AGENTS.md section 7, needs an ADR); or (b) keep it and store it in sessionStorage so a reload works.
3. Owner decision: let `agents.py statusline` save Claude's `rate_limits` to `~/.acp/quota/claude-statusline.json` so ACP reads live Claude quota with no `/usage` call. Then add that reader (test first).
4. W3 rest: show ledger history (dropped and done tickets) when no run is active.
5. Run the review loop not yet run on this change: `make test`, `go test -race -count=3 ./cmd/...`, `make setup DRY_RUN=1 ACP_INSTALL_HOME=<scratch>`, `make -s test-scripts`, `/ponytail-review`; look at Pipeline, Inbox and Usage in both densities in a browser.
6. W7 rest: write the quota-source table (Claude, Codex, Gemini, Grok, Cursor) into HLD's quota row; show Claude's Sonnet weekly limit (`seven_day_sonnet`) when present.
7. W5 rest: move `app.css` view styles to Tailwind utilities, one view per change.
8. Then the P plan below: P1, P3, P6, P4, P8.

| Item | What | Status |
|---|---|---|
| W1 | Quota is stale on the web page; add a Refresh button | [x] |
| W2 | Compact and comfortable density do nothing useful | [x] |
| W3 | One reusable empty, error and offline state | [x] centred panels, real error text, retry without reload; history-without-run still open |
| W4 | Pipeline page: centred, padded, fits the canvas | [x] empty state; canvas fit unchanged |
| W5 | Tailwind v4 back, reusable components in `web/src/components/ui` | [x] set up (ADR 0070); app.css moves to utilities view by view |
| W6 | rem only: guide, ADR, and a check that fails on `px` | [x] |
| W7 | Where each agent keeps its quota (research) | [x] researched in chat; HLD row still to write; owner to decide on the status-line file option |
| W8 | `?t=` token in the URL: owner to choose (cookie or keep) | [ ] owner |

**W1 Quota refresh.** Cause: the web dashboard only runs `acp state --json`, which never calls `refreshQuota`; only `acp quota`, `acp tick`, launches and the frozen TUI do. Readings stay stale until someone runs `acp quota` (seen: Claude weekly 52%, recorded 24 h ago, real value 66%). A 10-minute stamp in `runQuotaCommand` also blocks a manual re-read.
- Add `acp quota --refresh`, which skips the stamp for that run (failing test first in `internal/cli`).
- Add a token-guarded `POST /api/quota/refresh` in `internal/dashserver` that runs `acp quota --refresh --json`, with guard tests (token, Host, Origin, method).
- Add a Refresh button on Usage and in the sidebar provider block, showing the busy, done and failed states.
- The web app calls the plain refresh (no `--refresh`) once a minute while open, matching the TUI's `QUOTA_DASHBOARD_EVERY`.
- Check: the button updates the shown percentage and its "recorded" time; the tests pass.

**W2 Density.** `web/src/styles/app.css` sets 2.5rem and 3rem rows and the same label size for both. Spec (`docs/design/web-console/preview.html`): compact is 2rem rows with sm text; comfortable is 2.5rem rows with md text, for rows, table cells and labels. Check: an App test reads the root variables for each density.

**W3 States.** Build one `EmptyState` (icon, title, detail, optional action) and one `ErrorState` (what failed, the `acp` error text, Retry) to use in every view and for a lost connection. Views show the ledger history (for example a dropped ticket) even when no run is active. Check: a test for each view's empty and error rendering.

**W4 Pipeline.** In `.main.flush` the empty text sits in the top-left corner with no padding. Use W3's EmptyState centred in the canvas, and fit the graph to the view. Check: a headless screenshot at 1280 and 800 width.

**W5 Tailwind.** The owner prefers Tailwind (this replaces the "no Tailwind" part of ADR 0067; write a new ADR). Pin `tailwindcss` and `@tailwindcss/vite` 4.3.5, map the design tokens in `@theme` in rem, and move view styling to shared components (Button, Card, Badge, Alert, EmptyState, ErrorState, Menu). Check: build plus tests; `web/dist` stays within its budget.

**W6 rem only.** Convert every `px` in `web/src` (91 today, including hairlines as 0.0625rem and media queries). Write the rule in `.claude/rules/web.md` and in the ADR. Add a web test that fails on `[0-9]px` in `src/**/*.{css,ts,tsx}`. Check: the test passes and `grep -rE '[0-9]px' web/src` is empty.

**W7 Quota sources.** Using primary docs, record for Claude Code, Codex, Gemini CLI, Cursor and Grok where each keeps its usage or limit data, the command that refreshes it, and what ACP reads today (`~/.claude.json` `cachedUsageUtilization`, `~/.codex` session files, `agy /quota`, `grok usage --json`; Cursor: none). Put the result in HLD's quota row.

**W8 Token.** The per-run token is in the URL so a link opens the page, and the page then removes it from the address bar. Option: swap it for an HttpOnly, SameSite=Strict cookie on the first load so the URL stays clean and a reload works. Waiting on the owner's choice.

## Plan: faster, safer, easier to use (2026-12-21)

Owner decisions (2026-12-21): no MCP server, improve the CLI instead; ask once about keeping the computer awake and remember it; fixes first; the remaining items are implemented by a separate session (Sonnet, medium effort) from this section alone.

| Item | What | Status | Who |
|---|---|---|---|
| [P1](#p1-pull-request-template) | Pull request template and its CI check | template done; CI check and AGENTS line open | next session |
| [P2](#p2-release-notes-say-what-and-when) | Release text from the CHANGELOG section | done | - |
| [P3](#p3-faster-build) | Faster build, measured before and after | open | next session |
| [P4](#p4-five-decisions-instead-of-69-adrs) | 69 ADRs into five decisions, no context lost | open | next session |
| [P5](#p5-shell-completion-that-works) | Shell completion (zsh fix, flags, roles, tickets) | done | - |
| [P6](#p6-a-command-surface-agents-can-rely-on) | Command surface agents can rely on | open | next session |
| [P7](#p7-keep-the-computer-awake) | Keep the computer awake while workers run | done | - |
| [P8](#p8-audit-for-speed-security-and-gaps) | Audit for speed, security and gaps | open | next session |

The next session is to be started by the owner (Sonnet, medium effort) with this section as its only brief: "Implement the open items of the Plan section in docs/TODO.md, in its order, following its Rules."

Status marks: `[ ]` pending, `[x]` done (its acceptance check passed), `[-]` dropped (with the reason). Mark an item only after its check passed; never delete an item; add new items when new work is found.

### Rules for whoever implements this

- Work only in this worktree. **No git operation of any kind** (no commit, branch, stash, push, reset, checkout); the owner commits. Leave the git index alone.
- Read `AGENTS.md`, `CLAUDE.md` and `.claude/rules/*.md` first; they are binding (no comments in Go files, constants in `internal/constants` as SCREAMING_SNAKE_CASE, types in `internal/types` or the package's `types.go` while it is unmigrated, one job per file, a sibling `_test.go` for every Go file with a function, test data under `testdata/`).
- Test first: write the failing test, run it and see it fail for the right reason, then implement.
- Never run `acp setup -g` or `make setup` against the real home. Use `make setup DRY_RUN=1 ACP_INSTALL_HOME=<scratch dir>`.
- Go tools: start shell commands with `export PATH=$HOME/.local/go/bin:$PATH`. Temporary files go in the session scratchpad, never in the repo.
- Stop only processes you started. Do not touch `~/.claude`, `~/.acp` or any file outside this worktree.
- After each item run its acceptance check, then `go test ./internal/archtest`, and update this file. At the end run the full set: `npm --prefix web run build && npm --prefix web test`, `make test`, `go test -race -count=3 ./cmd/...`, `make setup DRY_RUN=1 ACP_INSTALL_HOME=<scratch>`, `make -s test-scripts`.
- If a step needs a decision that changes shared behavior, the owner's goal or anything outside the worktree, stop and write the question at the top of this section.

Order: P1, P3, P6, P4, P8. P4 rewrites `docs/ADR.md`, so do it after the code items, which may add ADR lines.

### P1 Pull request template
- [x] `.github/pull_request_template.md` with **What**, **Why**, **How**, **Impact**; each section at most 4 bullets, each bullet at most 300 words.
- [ ] `scripts/test-ci.sh`: fail when `.github/pull_request_template.md` is missing or lacks any of the headings `## What`, `## Why`, `## How`, `## Impact`, or the line saying "at most 4 bullets". Add the check near the other `.github` checks, with a message that says what is missing.
- [ ] AGENTS.md section 11 (Boundaries): one line, "Pull requests use `.github/pull_request_template.md` (What, Why, How, Impact; at most 4 bullets per section)."
- Acceptance: `sh scripts/test-ci.sh` passes; deleting a heading from a copy of the template makes the check fail (prove it once by hand, then restore).

### P2 Release notes say what and when
- [x] `scripts/release-notes.sh VERSION CHANGELOG` prints the version's section with its date, the install line and the update line; tested by `scripts/test-release-notes.sh` (in `make test-scripts`).
- [x] `release.yml` passes it to GoReleaser with `--release-notes`; `.goreleaser.yaml` has `changelog: disable: true`; `scripts/test-ci.sh` checks both.
- [x] CHANGELOG convention line at the top of `CHANGELOG.md`.

### P3 Faster build
Goal: shorter local and CI builds without dropping any check.
- [ ] Measure first and write the numbers here. Cold means after `go clean -cache` and moving `web/node_modules` and `web/dist` aside (restore them after); warm means a second run.
  - `time make build` (cold, warm), `time make web` (cold, warm), `time make test` (warm), `time sh scripts/verify.sh fast` (warm).
  - CI: read the step timings of the latest `ci` run with `gh run view <id> -R krafterlabs/agent-control-plane --json jobs` (read only; never re-run or change anything on GitHub).
- [ ] Candidates. Apply only what the numbers support, one at a time, and re-measure after each:
  1. `web/package.json` `build` runs `tsc -b && vite build`, and `make web-test` runs `typecheck` again: drop the second type check when `make web` ran first, or confirm `tsc -b` is incremental (`.tsbuildinfo` survives the `rm -rf dist/...` in `build`).
  2. The `vet` stage of `scripts/verify.sh` runs `go vet` three times in a row (host, darwin/amd64, darwin/arm64): run the two darwin passes in parallel (`&` plus `wait`, keeping each exit status), or keep one darwin pass if there are no per-arch files.
  3. `make build` flags: check `-trimpath`; do not change release binaries without a reason.
  4. `make web` re-runs `npm ci` only when `package-lock.json` is newer than `web/node_modules`; confirm the stamp works on a fresh checkout and locally.
  5. Vite: confirm no source maps in production and a modern `build.target`.
- Acceptance: a before and after table in this section; `make verify` green; `scripts/test-ci.sh` green; no stage removed from `verify` or from `ci.yml`.

### P4 Five decisions instead of 69 ADRs
`docs/ADR.md` has 69 entries, and 16 files cite them by number: `.claude/rules/*.md`, `.claude/skills/acp-safe-setup/SKILL.md`, `.claude/skills/acp-test/SKILL.md`, `AGENTS.md`, `CHANGELOG.md`, `README.md`, `docs/HLD.md`, `docs/TODO.md`, `cmd/acp/pty_test.go`, `internal/archtest/layout_test.go`, `scripts/test-ci.sh`. The owner wants five decisions anyone can read quickly, with no context lost.
- [ ] Rewrite `docs/ADR.md` as:
  - A short intro: what the file is, how to add to it (amend a decision with a dated line in its History; never add a sixth without the owner), and a one-line index of the five.
  - Five decisions, each with these headings, in plain words:
    - **Decision**: what is true today, as bullets (current state only; superseded choices go to History).
    - **Why**: the reasons, as bullets.
    - **Limits and accepted risks**: every limit, consequence and accepted risk from the old entries that still applies, one bullet each. Keep numbers, names, paths and commands exactly.
    - **History**: one line per old entry it absorbs: `0057 (date): what was decided; superseded by or amended by ...`.
  - The five:
    1. **ADR-1 Product and code**: one Go binary, Go only, name `acp`, layout, layers and naming, conventions and their tests, configuration (Viper, strict decode, `~/.acp`), wire and mockgen, CLI registry and help from one table, graph layering, test data location (0001, 0002, 0009, 0010, 0012, 0020, 0022, 0023, 0024, 0025, 0031, 0033, 0034, 0035, 0037, 0044).
    2. **ADR-2 Work model and safety**: SQLite ledger, command-driven scheduling, identity from process evidence, roles, provider argv safety, untrusted text, briefs in files, `acp send`, activity, tickets by name, graph columns and states, quota readings, weekly ceilings, cost, `max_sessions`, keep awake (0006, 0007, 0011, 0013, 0014, 0015, 0016, 0018, 0019, 0036, 0040, 0043, 0047, 0048, 0050, 0052, 0053, 0055, 0056, 0069).
    3. **ADR-3 Install, setup and update**: manifest installer, generations and rollback, `setup -g` as the only live writer, idempotent hooks, shared permission policy, self-update and the refresh after it, uninstall, completion, plugins and skills from the marketplace (0005, 0008, 0017, 0027, 0028, 0032, 0045, 0054, 0058, 0060, 0062, and the setup and update parts of 0067).
    4. **ADR-4 Dashboards**: the frozen TUI and its frozen tests, the web console on port 6900 (the CLI is its only API; its security rules), stack, design pack, rem units, build not committed, `--ensure` and the build id (0003, 0004, 0042, 0046, 0049, 0051, 0057, 0059, 0064, 0065, 0066, the console parts of 0067, 0068).
    5. **ADR-5 Delivery**: repository history and protection, git hooks and `make verify`, CI (two jobs, no merge run, built-in caching, allowed actions), coverage floor, bot approval, releases from CHANGELOG and their notes (0021, 0026, 0029, 0030, 0038, 0039, 0041, 0061, 0063).
  - Last: a table `| Old | Now in | Section |` with all 69 old numbers, so an old reference can still be looked up.
- [ ] Before writing, extract every "Limits", "Consequence", "Accepted" and "Why" sentence of the old file into a scratch list with a short script; after writing, check that each one's key terms appear in the new file and list any that do not. Nothing may be dropped silently: either it is in the new file or it is recorded here as obsolete with the reason.
- [ ] Replace references: `ADR 00NN`, `ADR-00NN` and links `docs/ADR.md#00nn-...` in those files become `ADR-N` with a link to the decision's heading anchor, for example `[ADR-4](docs/ADR.md#adr-4-dashboards)`. In Go test strings and shell messages use plain `ADR-4`. CHANGELOG entries of released versions keep their old numbers (they are history); only `[Unreleased]` is updated.
- [ ] `AGENTS.md` section 3 and `.claude/rules/docs.md`: a new decision amends one of the five with a dated History line; the index of five stays in sync.
- Acceptance: `rg -n "ADR[ -]?0[0-9]{3}" --glob '!docs/ADR.md' --glob '!CHANGELOG.md'` finds nothing (CHANGELOG `[Unreleased]` checked by eye); every old number is in the mapping table; the extraction check reports zero missing items; `go test ./internal/archtest`, `sh scripts/test-ci.sh` and `make test` pass.

### P5 Shell completion that works
- [x] Generated from `commandTable` and each command's own flag set (a private `probe` on `IO` makes `parse` return the flag set before any work); hidden `acp __complete WORDS...`.
- [x] Completes flags, roles (`launch`, `roles edit`), ticket names (read-only ledger), subcommands and shells; skips the value after a flag that takes one.
- [x] zsh works from `fpath` and when sourced before or after `compinit`; bash quotes names with spaces; fish calls the same helper. Tested in real `bash` and `zsh`.

### P6 A command surface agents can rely on
Already true (verify, do not redo): with `--json`, errors are one JSON object on stdout plus the exit code (`printErrorJSON` in `internal/cli/errors_json.go`); `acp help --json` prints the command table (`helpManifest` in `internal/cli/help.go`); `setup -g` asks its one question only on a terminal.
- [ ] `--json` on every command an agent calls. Missing today: `tick` (add `--json` printing what `Sched.Tick` returns as one object) and `completion` (leave it: it prints a script for people; say so in its help). `tui` is frozen: leave it, but list it under a "Frozen" help group.
- [ ] `acp help --json` includes each command's flags (name, bool or value, default, usage) from the same probe as completion (`commandFlagSet` in `internal/cli/complete.go`), so agents and completion share one source.
- [ ] Commands that open an editor (`config edit`, `roles edit`) fail fast with a clear usage error when stdin is not a terminal, instead of starting an editor an agent cannot drive. Test with the harness (its stdin is not a terminal).
- [ ] Aliases `pick` and `queue`: keep them, list each once in help as an alias line under its command, and add a test that completion's command list never offers them.
- [ ] The `acp-driver` skill lives in the separate skills repository: write here the paragraph it should add (discover commands and flags with `acp help --json`; pass `--json` everywhere; exit 3 means queued) for the owner to apply.
- [ ] One table test over `commandTable`: for every command with a group, `-h` exits 0, an unknown flag exits 2, and with `--json` (where supported) a usage error prints one JSON object with `error` and `code`.
- Acceptance: the table test passes; the `docs/HLD.md` command table is updated; `make test` green.

### P7 Keep the computer awake
- [x] `keep_awake: ask | yes | no` in `config.yml` (default `ask`, validated); `acp setup -g` asks once on a terminal (Enter means yes) and saves the answer (ADR 0069).
- [x] With `yes`, each worker runs under `caffeinate -i --` (macOS) or `systemd-inhibit --what=idle:sleep --` (Linux), the worker's parent, so it ends with the worker.
- [x] `acp state --json` reports `power`; `acp doctor` shows "keep awake"; `acp launch` hints on battery; the web console shows a banner while steps run.

### P8 Audit for speed, security and gaps
- [ ] Review the whole repository for Must (a bug, a security hole, a broken rule from AGENTS.md section 7, data loss), Should (slow path, duplicated fact, dead code, missing test for existing behavior, unclear name) and Could (style). Look especially at: argv building and `--` placement in `internal/provider`, every `exec.Command` call, file modes of everything ACP writes, the dashboard server guard in `internal/dashserver`, path handling in `internal/install` (symlinks, `..`), parsing of untrusted JSON in `web/src/lib/api`, and `npm audit --audit-level=high` in `web/`.
- [ ] Record each Must and Should finding here as `- [ ] P8.n file:line finding -> fix`.
- [ ] Fix every Must and as many Should findings as fit, test first, highest risk first.
- Acceptance: no open Must; open Should items listed with a reason; the full check set (see "Rules") green.

## Next up (2026-12-19)

- [ ] **Merge the open pull request** "Release 0.14.1: fix setup skipping the Claude agent files; leaner CI (ADR 0063)". It fixes a bug shipped in 0.14.0 (with `claude` on `PATH`, `acp setup -g` wrote no `.claude/agents/acp-*.md`) and cuts 0.14.1. Until it merges, tell users on 0.14.0 to run `acp setup -g --no-marketplace` to get the agents.
- [ ] **Check the CI savings** on the first pull request after this merges: compare its run against run 50392133871 (5 jobs, about 6 billed minutes) and record the numbers in ADR 0063.
- [ ] **Same consolidation for the `skills` repository** (6 jobs, a two-version Python matrix for a suite that runs in under a second).
- [ ] **Habit:** open pull requests as drafts (the `ci` job skips drafts), push once, then mark ready; many pushes were a large share of the minutes.
- [ ] **Real Claude install:** run `acp setup -g --plan`, then `acp setup -g` on a machine with `claude`, and confirm `claude plugin list` shows `acp` and `krafterlabs-core` and that `/acp:acp-driver` loads. Only fakes have run so far.
- [ ] **Web console C6** (below): C2 to C5 are built (ADR 0065); the owner does the real-ACP and screen-reader pass, then releases.

## Owner actions

- [ ] **Dashboard**: `acp dashboard --ensure` is released in 0.15.0 and the band (skills #11) calls it. Next: C4 overview, then C5 pipeline (one worker at a time: three at once killed the tmux server on this 3 GB machine), then C6 and the page switch.

Repository settings are the owner's; agents do not apply them.

- [ ] **Codecov upload is off** (ADR 0061). To bring it back, an organization owner allows `codecov/codecov-action@*` in the organization's Actions settings and installs the Codecov GitHub App, then `coverage.yml` is restored from git history (it needs `id-token: write`, no secret).
- [ ] A second ruleset `protect-master` (id 29615511) sits beside `master-protection` and is not in `.github/rulesets/`; keep one: `gh api -X DELETE repos/krafterlabs/agent-control-plane/rulesets/29615511`.
- [ ] Secret scanning and push protection are off: `sh scripts/apply-settings.sh --yes` (includes them).
- [ ] Confirm "Allow GitHub Actions to create and approve pull requests" is on.
- [ ] Decide: `config set` drops YAML comments (ADR 0033); usage readings do not feed quota severity (ADR 0033); pre-release tags sort as text (`rc10` before `rc9`, use `rc.10`).
- [ ] Three branches were left on purpose because no merged pull request covers them: local `backup-pending-work` (a backup of earlier uncommitted work), and remote `claude/krafterlabs-refs` and `v0.4.0`. Delete them if you do not need them.

## Web console (ADR 0059)

0.14.0 is released (0.14.1 fixes setup, see Next up): `acp setup -g` installs the plugins from the marketplace and the dashboard served the 0.13.0 page. C2 to C5 are now built (ADR 0065); C6 is left.

Design reference (interactive, sample data only): https://claude.ai/artifact/N8kvqwmgXVNongtvGUhRPX. Rebuilds the read-only dashboard of 0.13.0 with the same server and the same four routes; no new backend feature. Each ticket is test first.

- [x] **C2 tokens-shell**: Tailwind theme tokens from the concept (light, dark, system), density switch, app shell (rail, top bar, status pills), command palette. Built on branch dash/ensure (38 web tests); not served until C4 and C5.
- [x] **C3 data-layer**: typed client for `/api/state`, `/api/graph`, `/api/events` (token from the URL, then removed from the address bar), SSE with backoff and the replay filter, fixtures in `testdata/web`. Built on branch dash/ensure.
- [x] **C4 inbox, Ledger, Usage** (ADR 0065): sidebar shell, grouped inbox with the row action (shows the `acp` command), strip, filter bar shared by every view, inspector, palette, shortcuts, toasts, states (loading, empty, calm, disconnected, stale, error).
- [x] **C5 run map** (ADR 0065): one time-axis canvas with curved dependency arrows, hover trace, minimap, zoom, fit-until-moved, legend; layout and viewport are tested pure functions.
- [ ] **C6 polish-release**: PR #69 is ready with CI green and 0.16.0 prepared in CHANGELOG; it cuts when the owner merges. The owner still runs the real-ACP, screen-reader and macOS pass, and the README and HLD mention is not written yet.
- [x] **Console fixes** (ADR 0067): layout aligned with `preview.html`, rem units, light stack (no Tailwind), run map fits long runs, 30 s stale, dashboard restarts on a new build and after `acp setup -g`; CI runs web tests before `verify` and Dependabot watches `web/`.
- [x] **TUI tests frozen** (ADR 0068): left out of `make test` and CI; `ACP_TUI_TESTS=1` runs them.
- [ ] **Console follow-ups** (need ACP backend work, so the console leaves them out): cost, context use, model, working directory and last message per step (T8); Pause, Resume, Undo and the Paused state, which need new commands and an actions endpoint (T9).
- [ ] **Console polish left from review**: give the state filters full tab semantics or switch them to toggle buttons; `acp send` and `acp close` argument parsing for text that starts with `-`; after a rework the event-based start fallback keeps the first "running" time (only for an older `acp`).
- [ ] **Delegation setup**: independent reviews by Grok, Gemini and Cursor need the folder trusted in Grok (done for one run), `agy` signed in and `cursor-agent` logged in; Claude workers wait while the weekly quota is above its 90% ceiling.
Order: C0, then C1, then C2 and C3, then C4 and C5 in parallel, then C6.

Done: C0 to C5. `acp dashboard` serves the React console; the 0.13.0 page is deleted.

## Local web dashboard (ADR 0057)

`acp dashboard` is built and released read-only (0.13.0): server, token and Host/Origin checks, `/api/state`, `/api/graph`, `/api/events`. The page is being rebuilt as the web console below. Not built, by decision (no new features in this wave); each is a separate ticket with tests first:

- [ ] **Queue control** (T1, T5): `held` and queue pause in the store and scheduler, `acp pause|resume|queue`, priorities. Pause holds queued work only, never freezes a running process.
- [ ] **`acp tail TICKET`** (T6): last lines of a worker's terminal, cleaned by `safe()`, 200 at most.
- [ ] **`acp config keys --json`** (T3) and the config editor in the page (T10).
- [ ] **`acp state --json` adds `held`, `queue_paused`, `tokens`, `cost`** (T8), after the session join under "Cost per agent".
- [ ] **Actions in the page** (T9): `POST /api/do` with a fixed command table, an explicit "act as orchestrator" switch, a confirm step naming the ticket for force stop.
- [ ] **Retire the TUI** (T11): parity checklist, deprecation line, then removal of `internal/tui` in a release the owner dates.

Out of scope for version 1: freezing a running process (it would keep its scope lease and quota slot), remote or multi-user access, authentication beyond the per-run token.

## Agent activity and CAO review

Decisions are in [ADR 0036](ADR.md#0036-agent-activity-state-and-blocking-launch). Ideas came from AWS CLI Agent Orchestrator (CAO); each was kept only if it fixed a concrete ACP failure.

- [ ] Parallel e2e tests: with `t.Parallel` in the rig, `TestFullFlowWithGenericProvider` failed two of three passes (worker never reported; once "terminal lost: not observed after launch"). Find out whether load alone explains it or whether reconcile can block a live worker, then parallelize (10 s instead of 31 s).

Open, by who unblocks them:

- [ ] Still unseen on a real worker: `working` then `idle` from `source: hook`, and Gemini (`agy`) or Cursor as workers.
- [ ] **Needs a logged-in Claude:** capture the idle prompt, a working spinner and the folder-trust dialog as fixtures before any pane hint may say `idle` or `working`.
- [ ] **Unverified providers show `unknown`:** Gemini, Codex and Cursor turn hooks and screens, and generic commands. Each needs its CLI installed here and real captures.
- [ ] **Needs a logged-in Claude:** confirm a pasted message is submitted (the Enter after 200 ms is not swallowed) and that `UserPromptSubmit` fires for it.
- [ ] **herdr backend (blocked on a real herdr):** herdr is not installable in the build environment (its site is not reachable). CAO's backend starts agents by typing a command into a pane shell (`herdr pane run`), which breaks the argv rule (ADR 0016); verify a herdr way to start an argv array with a custom environment first, then make the adapter pass `internal/terminal/terminaltest.Contract`, which the fake and tmux hosts already run (ADR 0040).
- [ ] **MCP front (rejected for now):** no evidence that agents fail or waste tokens with the CLI and the `acp-driver` skill. Revisit with transcripts that show it.
- [ ] `waiting_input` stays until the next turn event after a permission is granted, and an interrupted turn stays `working` (`Interrupt` and `StopFailure` hooks are newer than some installed Claude versions).

## AI-native CLI (0.12.0)

Goal: an AI agent can set up, drive and orchestrate ACP with no TTY and no prompts. Done in 0.12.0: `acp help --json`; `--json` on `report`, `close`, `rework` and `setup`; a JSON error line on stderr with `--json`; `acp stop` and `acp watch` (state, activity, stall, quota events); `acp rework` of a failed ticket; the `acp-driver` skill and README agent section; `govulncheck` as a pinned module tool in CI; Actions stay on latest major tags (ADR 0035); `role` and `roles` help text.

- [ ] AWS CAO stays design input only (ADR 0036); the herdr backend stays blocked.
- [ ] Grok workers: headless `grok` exits at the first command its allow rules do not cover ("headless run cannot ask for approval"), so the terminal vanishes and the ticket goes Blocked with "terminal lost: not observed after launch". `--deny` is ignored once a broad `--allow Bash` is set, and a broad allow is not acceptable here, so the example providers carry a wide list of narrow rules. A chained command (`cd X && go test`) is refused even when both halves are allowed: tell Grok workers in the brief to run one command per call and never `cd`. Open: a vendor way to ask for approval in headless mode.
- [ ] Grok prints "Hooks loaded with 3 errors": `~/.cursor/hooks.json` (written by `acp setup`) has `subagent_start` and `subagent_stop` entries that Grok skips because `[features] cursor_hook_entries` is off in `~/.grok/config.toml`. Harmless for workers; turning the feature on is the owner's choice.
- [ ] Run the full review loop (`acp-review-loop`, `/ponytail-review`) on the 0.12.0 changes; only per-part reviews were done.
- [ ] Registry-driven CLI dispatch (ADR 0025) would let `help --json`, dispatch and completion share one table; owner decision on the e2e tests is pending.

## Cost per agent (ADR 0055, partly built)

Done: `usage.ClaudeSession` and `usage.GrokSession` read one session's tokens by kind and model; `usage.Cost` and the `pricing:` config table with `Ruleset.PriceFor` (no prices ship by default).

- [ ] Join a ticket to its vendor session ID. Open question: Claude's `sessionId` is in hook payloads, Grok's is in `~/.grok/sessions/<folder>/prompt_history.jsonl`; neither is stored on the ACP session row today. An explorer run on this failed (three times) on shell-policy refusals, so the code still needs reading by hand.
- [ ] `COST` column on the Agents screen, `acp status` and `acp state --json` (`tokens`, `cost`, `source`); `--` when unknown.
- [ ] Find a usage source for Cursor (no usage command, no local data found).
- [ ] Check the Codex rollout `token_count` fields for cost.

## Weekly limits for every agent (ADR 0047, ADR 0056)

Done: `profiles.<name>.weekly_ceiling_pct` (default 70 on the Claude profiles) holds new work for a model near its weekly quota; `quota_source: grok` reads `grok usage --json` and is set on the example Grok providers; `acp watch` emits a `quota` event.

- [ ] Cursor: no usage command in `cursor-agent`, and it is not logged in here (`cursor-agent login` is the owner's step), so there is no reading.
- [ ] Gemini CLI (not installed here) and Codex: confirm the readings on a real account. Needs the CLIs.
- [ ] Estimate for providers with no reading (ledger counts over 7 days against an operator `weekly_budget`), labelled as an estimate. Waiting on the owner's answer: may an estimate hold work, or only warn?
- [ ] Show the source (`tool` or `estimate`) and reset time in `acp quota --json` and `acp state --json`.

## Terminal dashboard (frozen)

- [ ] Verify the Codex quota reader against a real Codex session (fixtures only so far).
- [ ] Cursor has no known quota source and shows no reading.
- [ ] A running agent's folder is read from `/proc`, so on macOS its row shows the process id instead of the folder name.
- [ ] Gemini CLI and Antigravity have no hooks ACP can use, so their sub-agents and busy/idle state are not tracked.

## Remaining

- [~] Rules rollout ([ADR 0024](ADR.md#0024-go-structure-and-naming), [ADR 0035](ADR.md#0035-convention-tests-scope-and-the-05-review-fixes)): foundation packages split by domain; `buildinfo`, `graph`, `update`, `usage` migrated and checked by every archtest. Remaining: `task`, `config`, `store`, `scheduler`, `session`, `terminal`, `provider`, `proc`, `monitor`, `install`, `tui`, `cli`, `app` (40 files without a sibling test are part of that backlog). Unblocked by: any agent, one package per pull request, in dependency order.
- [ ] CLI registry and test strategy ([ADR 0025](ADR.md#0025-cli-registry-and-in-process-tests)): the help table exists; the registry that also drives dispatch, role and app mode, and completion does not. Owner decision pending on replacing e2e and PTY tests.
- [ ] Unattended agy through `acp launch` (five attempts failed). Findings: under `acp launch` agy was denied ReadFile even with read_file rules (the worker needed `printenv` to see `ACP_BRIEF_FILE`); a failed launch still shows the ticket as Running; the generic adapter has no per-provider environment; `acp launch -h` was broken (fixed in 0.3.0). Needs a verified agy adapter before it can run unattended.

## Verification gaps

- [ ] **Antigravity (`agy`) host.** Verified read-only with a scratch HOME: `agy agents` lists markdown agents with `name` and `description` front matter from `~/.gemini/agents` (and `~/.gemini/antigravity-cli/agents`), not from `~/.claude/agents`, `~/.cursor/agents` or `~/.config/agy`. So the existing Gemini host already installs agents that agy reads, and gemini stays. Not verified: where agy reads skills (`~/.agents/skills` is unconfirmed), the hooks file schema and subagent hook events (agy loads `hooks.json` files from `~/.gemini/` and `~/.gemini/config/`, but the format is undocumented here), and the CLI flags for launch. Verify with a real agy session before adding an `agy` host or hook entries.
- [ ] Darwin binaries are cross-compiled and format-checked only; CI never runs them natively. A native macOS test run is the owner's step.
- [ ] Nobody has used the dashboard in a real macOS terminal. The macOS amd64 binary is cross-compiled and format-checked only.
- [ ] Launch a real `claude` worker through `acp launch` end to end (the flag canary passes against claude 2.1.347; no full launch has been run).
- [ ] Install from the published release on a clean machine (needs the repo readable without login).
- [ ] Gemini, Cursor and Codex: agent, skill and hook file formats follow vendor docs (see docs/HLD.md, hosts and roles) and are tested for validity and rollback only; none of those CLIs is installed here. Gemini launch flags (`--approval-mode`, `--prompt-interactive`) are provisional too.
- [ ] Gemini has no documented subagent hook, so ACP records no native subagent events for it. Codex agent files cannot enforce read-only; Cursor's hook timeout unit and `cursor-agent` hook parity are unconfirmed.
- [ ] Cursor already has `cursor-*.md` agent files under `~/.cursor/agents` on this machine (not written by this ACP); check for name clashes before the real-home `make setup`.

## Blocked on tools that are not available here

- [ ] **Codex bridge** (needs a Codex CLI to verify flags and whether its sandbox lets `acp` write the ledger; Codex works today through a configured `command`).
- [ ] **cmux adapter** (wait for a proven adapter; there is no cmux here).

## Accepted limits (revisit if they bite)

- `fake.Replace` is exported because scheduler and session tests in other packages need it; `fake` is a test double.
- `make setup DRY_RUN=1` builds offline; a module missing from the local cache fails it by design.

- External agent identity is heuristic ([ADR 0015](ADR.md#0015-identity-from-process-evidence-roles)).
- Brief text shows in the vendor CLI's process list while a worker runs ([ADR 0016](ADR.md#0016-provider-adapters-build-argv-safely)).
