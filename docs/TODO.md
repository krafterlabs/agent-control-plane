# TODO

What is left, by who can unblock it. Finished work is in [CHANGELOG.md](../CHANGELOG.md), decisions in [ADR.md](ADR.md), structure in [HLD.md](HLD.md), rules in [AGENTS.md](../AGENTS.md). Delete an item when it is done.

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
