# TODO

What is left, by who can unblock it. Updated 2026-12-18 (completed items removed; see CHANGELOG up to 0.11.0). Finished work is in [CHANGELOG.md](../CHANGELOG.md); decisions are in [ADR.md](ADR.md); structure is in [HLD.md](HLD.md). 0.3.0 is the first release of the clean history; this file lists what is done in it and what remains.

## Agent activity and CAO review

Decisions are in [ADR 0036](ADR.md#0036-agent-activity-state-and-blocking-launch). Ideas came from AWS CLI Agent Orchestrator (CAO); each was kept only if it fixed a concrete ACP failure.

- [ ] **Owner:** install the Codecov GitHub App on this repository (https://github.com/apps/codecov, choose only `agent-control-plane`). No secret is needed: the upload uses OIDC. If the organization limits which actions may run, also allow `codecov/codecov-action@*` (Settings, Actions, General); with it in `ci.yml` the CI workflow failed to start, and `coverage.yml` failed to start the same way on the 0.5.0 merge (ADR 0039).
- [ ] Parallel e2e tests: with `t.Parallel` in the rig, `TestFullFlowWithGenericProvider` failed two of three passes (worker never reported; once "terminal lost: not observed after launch"). Find out whether load alone explains it or whether reconcile can block a live worker, then parallelize (10 s instead of 31 s).

Open, by who unblocks them:

- [ ] Still unseen on a real worker: `working` then `idle` from `source: hook`, and Gemini (`agy`) or Cursor as workers.
- [ ] **Needs a logged-in Claude:** capture the idle prompt, a working spinner and the folder-trust dialog as fixtures before any pane hint may say `idle` or `working`.
- [ ] **Unverified providers show `unknown`:** Gemini, Codex and Cursor turn hooks and screens, and generic commands. Each needs its CLI installed here and real captures.
- [ ] **Needs a logged-in Claude:** confirm a pasted message is submitted (the Enter after 200 ms is not swallowed) and that `UserPromptSubmit` fires for it.
- [ ] **herdr backend (blocked on a real herdr):** herdr is not installable in the build environment (its site is not reachable). CAO's backend starts agents by typing a command into a pane shell (`herdr pane run`), which breaks the argv rule (ADR 0016); verify a herdr way to start an argv array with a custom environment first, then make the adapter pass `internal/terminal/terminaltest.Contract`, which the fake and tmux hosts already run (ADR 0040).
- [ ] **MCP front (rejected for now):** no evidence that agents fail or waste tokens with the CLI and the `acp-driver` skill. Revisit with transcripts that show it.
- [ ] `waiting_input` stays until the next turn event after a permission is granted, and an interrupted turn stays `working` (`Interrupt` and `StopFailure` hooks are newer than some installed Claude versions).

## Dashboard (0.6.0)

Done: one-list layout, named screens, status filters, app and role columns, unassigned agents, role assignment, sub-agents in the tree, per-app Setup screen ([ADR 0046](ADR.md#0046-the-dashboard-is-one-list-with-named-screens)).

Open:

- [ ] Verify the Codex quota reader against a real Codex session (fixtures only so far).
- [ ] Cursor has no known quota source and shows no reading.
- [ ] A running agent's folder is read from `/proc`, so on macOS its row shows the process id instead of the folder name.
- [ ] Gemini CLI and Antigravity have no hooks ACP can use, so their sub-agents and busy/idle state are not tracked.

## Handoff

For the next agent or person (Gemini, Claude or a human). Read [AGENTS.md](../AGENTS.md) first; it is the source of truth for rules.

State: the repository `krafterlabs/agent-control-plane` exists and `master` is protected by an active ruleset (pull request, `ci-ok`, bot approval, squash only). 0.5.0 (the 0.5 review, activity, `launch --wait`, `acp send`, coverage) was published by the release workflow on the merge of its pull request; 0.5.1 (#7: agents tree, worker permission fixes, `~/.acp`, completion install; #6: review fixes) was published the same way when #6 merged. Work goes through a pull request from a branch whose name is not a version tag. Merge with `gh pr merge N --squash --delete-branch --author-email <noreply address>` so no personal address enters the history; never use `--admin`.

Do next:

1. A release is cut by merging a pull request that adds a new `## [X.Y.Z] - date` section to `CHANGELOG.md` (ADR 0041). After each release merge, watch the release workflow tag and publish (GoReleaser, attestation, `install.sh` and `uninstall.sh` assets), then run `acp update --check` and `acp version` from the installed binary.
2. Open pull requests for the items under Remaining and the owner decisions in "0.4.0 review", one concern per PR.

Gotchas:

- Workers launched through `acp launch` cannot run unattended: Claude stops at the folder-trust prompt, and `agy` print mode was denied `ReadFile` in five attempts. Running `agy` directly works: `agy --mode accept-edits --model gemini-4-hydrogen-high --settings FILE --print-timeout 29m --print="PROMPT"`, with `command(...)` and `read_file(...)` allow rules in FILE. Do not use `find`, `echo` or `sed -i` in prompts; they are denied.
- `ACP_HOME` does not isolate the tmux server (shared `-L acp` socket).
- `acp setup -g` and `uninstall.sh` write to the real home; run them only on the owner's request, and use `--home DIR` or `ACP_INSTALL_HOME` for tests.
- Briefs for the unbuilt work sit in the previous session's scratchpad and are not kept; the Remaining list below is the durable scope.

## 0.4.0 review

Reviewed by Claude against AGENTS.md (the whole 0.4.0 diff, with probes on a scratch copy). Decisions are in [ADR 0033](ADR.md#0033-config-editing-effective-view-and-usage-collector) and [ADR 0034](ADR.md#0034-dependency-graph-has-one-layering-function).

Open, recorded decisions for the owner (not defects):

- [ ] `config set` drops YAML comments (ADR 0033). A node-level edit would keep them; say if it is worth the code.
- [ ] Usage readings do not feed quota severity (ADR 0033). Say if they should.
- [ ] Pre-release ordering compares identifiers as text, so `rc10` sorts before `rc9`; use `rc.10` style tags.

## 0.5 review

Whole-codebase review by Claude on 2026-12-15 against AGENTS.md, every lens (security, Go practice, config and names, external interfaces, TUI and CLI, data, layout, tests, CI and release, docs). Each finding had a concrete trigger, reproduced on this tree; each fix started with a test that failed. Decisions: [ADR 0035](ADR.md#0035-convention-tests-scope-and-the-05-review-fixes). Baseline: `make test` failed once on `TestFullFlowWithGenericProvider`; flake check, `go test -race -count=3 ./cmd/...` and `make setup DRY_RUN=1` passed.

Plan, by rank (correctness and data loss, security, load, missing tests, speed, leanness), one batch per package group:

1. archtest and foundation: add the seven checks AGENTS.md names; split `constants`; migrate the 0.4 packages.
2. scheduler, session, store: reconcile race, worker session race, indexes, DSN escaping.
3. utils, config, install, update: one atomic write with fsync; redirect policy.
4. tui, app: clock in `View`, notice sanitizing, XDG paths.
5. scripts, CI, docs.

Not fixed, with the reason and who unblocks it:

- [x] Third-party actions stay on current major tags, not commit SHAs (owner decision 2026-12-18; ADR 0035). Checked: checkout v7, setup-go v7, codecov v7, goreleaser v7, attest-build-provenance v4 are the latest majors.
- [ ] A worker that double-forks so its parent becomes a session subreaper (`systemd --user`) might enroll that process as orchestrator. Heuristic identity limit (ADR 0015); needs a probe on a desktop Linux session. Owner.
- [x] `govulncheck` runs in CI as a pinned `go tool` (checked 2026-12-18: no vulnerabilities).
- [ ] `uninstall.sh` refuses a relative `ACP_HOME` ("must be absolute") while `acp` makes it absolute. Refusing is safe (nothing is deleted); align if it bites. The XDG half is moot since ADR 0044: `XDG_*` only locates an old install, and both `acp` and `uninstall.sh` ignore a relative value. Any agent (Nice).
- [ ] staticcheck ST1012 wants `ErrFoo` names; AGENTS.md mandates `ERR_*`. Kept AGENTS.md; noted as a proposed rule decision in the pull request.
- [x] `internal/buildinfo` coverage is 92.3% (checked 2026-12-18); the 67% figure was stale.
- [ ] Split backlog from `TestSizeReport`: 20 functions over 60 lines (largest `cmdSetup`, `cmdDoctor`, `Apply`, `cmdLaunch`). Split by job only when touched.

Owner actions (repository settings; not run by agents):

- [ ] A second ruleset `protect-master` (id 29615511) targets the default branch beside `master-protection` and is not in `.github/rulesets/`. Keep one: `gh api -X DELETE repos/krafterlabs/agent-control-plane/rulesets/29615511`.
- [ ] Secret scanning and push protection are off on this public repository: `sh scripts/apply-settings.sh --yes` (now includes them).
- [ ] Confirm "Allow GitHub Actions to create and approve pull requests" is on (the Actions settings API is not readable from here): `gh api repos/krafterlabs/agent-control-plane/actions/permissions/workflow`.

## Remaining

Scope decision: [ADR 0023](ADR.md#0023-acp-03-scope) (accepted in a reduced form). Sizes S, M, L.

- [~] Rules rollout ([ADR 0024](ADR.md#0024-go-structure-and-naming), [ADR 0035](ADR.md#0035-convention-tests-scope-and-the-05-review-fixes)): foundation packages split by domain; `buildinfo`, `graph`, `update`, `usage` migrated and checked by every archtest. Remaining: `task`, `config`, `store`, `scheduler`, `session`, `terminal`, `provider`, `proc`, `monitor`, `install`, `tui`, `cli`, `app` (40 files without a sibling test are part of that backlog). Unblocked by: any agent, one package per pull request, in dependency order.
- [ ] CLI registry and test strategy ([ADR 0025](ADR.md#0025-cli-registry-and-in-process-tests)): the help table exists; the registry that also drives dispatch, role and app mode, and completion does not. Owner decision pending on replacing e2e and PTY tests.
- [ ] Unattended agy through `acp launch` (five attempts failed). Findings: under `acp launch` agy was denied ReadFile even with read_file rules (the worker needed `printenv` to see `ACP_BRIEF_FILE`); a failed launch still shows the ticket as Running; the generic adapter has no per-provider environment; `acp launch -h` was broken (fixed in 0.3.0). Needs a verified agy adapter before it can run unattended.

## Auto update

Done ([ADR 0028](ADR.md#0028-opt-in-self-update-with-checksum-verification)): `acp update [--check] [--force] [--json]` verifies SHA-256 against `checksums.txt`, keeps `.acp.prev`, refuses while workers are live without `--force`, and `acp doctor` reports a newer cached release. Open: a real release has never been installed through it (needs the first tag), and `update` writes the check cache under `--check` by design.

## Waiting on the owner

The repository exists, a ruleset is active and releases are cut by merging a CHANGELOG version (0.12.0 is the latest). Confirm `scripts/apply-settings.sh` was run.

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

## Small cleanups

- [ ] Coverage is 77% or more in every package with logic (see the per-package item under "0.5 review"); `internal/app` is at 85.9% from its own unit tests, and the interactive `cmdTUI` loop needs a real terminal.

## ACP band (0.11.0)

Done: the band, `/acp-band`, `/acp` and the `acp setup -g` install ([ADR 0054](ADR.md#0054-the-acp-band-ships-with-setup-as-a-claude-code-plugin)).

Open:

- [ ] Run `acp setup -g` on a real Mac and confirm Claude Code loads the band there; it was checked on Linux only, from a scratch home.
- [ ] Click `ACP TUI` in the Claude desktop app and in a terminal outside tmux (checked with simulated clicks inside tmux only).
- [ ] Run `claude plugin test` on the plugin in CI (needs a Claude Code install there).
- [ ] The band cannot see the terminal width, so it does not shrink on narrow terminals.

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

## Local web dashboard (ADR 0057, planned 2026-12-18)

Goal: `acp dashboard` serves a local page on port 6900 that shows agents, per-agent metrics, progress, events and the graph, edits settings and rules, force-stops or pauses agents and controls the queue. The CLI is its only API; the TUI is frozen. Structure, HTTP contract, screens and tokens are in [HLD.md](HLD.md) ("Web dashboard"). One pull request per phase, tests first, no code until the owner says start.

Defaults taken for the open questions (change on request): pause holds queued work only, never freezes a running process; the dashboard is the operator with an explicit "act as orchestrator" switch; the TUI stays, frozen, until parity.

Ticket order and parallelism. Scopes are what a worker may write; two tickets whose scopes overlap run one after the other (the scheduler queues them). Wave A runs in parallel; wave B starts when its dependencies are merged into the phase branch.

- Built first (2026-12-18, read-only version): T2, T4, T7, reviewed and run against a real ledger. Reviewed with `/code-review` and `/ponytail-audit` on 2026-12-18; every finding was fixed in the same release (SSE restart and replay, shutdown, `--listen` removed, token removed from the address bar, graph refresh, `--port` handling, Grok `timeout` on macOS). Not built yet, by decision (no new features in this wave): T1, T3, T5, T6, T8 to T11.
- Wave B (parallel after T1): **T4 dashserver**, **T5 cli-queue** (needs T1), **T6 tail**.
- Wave C (after T4 and T2): **T7 cmd-dashboard**, then **T8 state-json**.
- Wave D (after T5, T6, T7): **T9 actions**, then **T10 config-editor** (needs T3).
- Wave E: **T11 deprecate-tui-and-release**.

Ticket specs (each becomes a brief with what, why, how, acceptance, out of scope):

- [ ] **T1 hold-core** (scope: `internal/store/**`, `internal/scheduler/**`, `internal/task/**`, `internal/constants/**`). Migration 8: `ALTER TABLE tickets ADD COLUMN held INTEGER NOT NULL DEFAULT 0` and `CREATE TABLE control(key TEXT PRIMARY KEY, value TEXT NOT NULL)`. `task.Ticket.Held`. Tx: `SetHeld`, `QueuePaused`, `SetQueuePaused`, `SetPriority`. Scheduler: `Hold`, `Release`, `SetPriority` (owner only, only while Queued), `PauseQueue`, `ResumeQueue` (any enrolled orchestrator, idempotent), `QueueState`. Admission: held ticket skipped with reason `held by owner` after the dependency check (a broken prerequisite still makes it Stale); paused queue skips every queued ticket with reason `queue paused`; Running, Reserved and Reported are never touched. Event names and reasons in `internal/constants/queue.go`. Acceptance tests: migration on a fresh database and on version 7; held and control round-trip; held ticket stays Queued with zero launches, launches after Release; Hold on a Running ticket and by a non-owner is refused; paused queue holds two tickets and spares a running one, resume launches them; high priority wins the one free slot; events recorded in order. Checks: `go test -race ./internal/store ./internal/scheduler ./internal/task ./internal/archtest`.
- [x] **T2 web-page** (scope: `web/**`, `testdata/web/**`). `index.html` built from the approved mock with live data: reads `?t=TOKEN`, fetches `/api/state`, `/api/graph`, streams `/api/events` with `fetch` and a reader (custom header, so not `EventSource`), reconnects after 3 seconds with a visible banner; six hash-routed screens; `textContent` only; state word plus shape; buttons for actions drawn disabled with "arrives in phase 4". `web/embed.go` (package `web`) exports `Index()`; `.migrated` file. Acceptance tests (Go only, there is no Node here): starts with `<!DOCTYPE html>`; no `http://` or `https://` other than the SVG namespace, no `<script src`, `<link`, `innerHTML`, `eval(`, `document.write`; mentions the six routes, `X-ACP-Token` and the three API paths; at most 48 KB; no font, image or `data:` URI; a hand-written `testdata/web/state.json` parses and has at least four distinct ticket states.
- [ ] **T3 config-keys** (scope: `internal/config/**`, `internal/cli/**`, `testdata/internal/config/**`, `testdata/internal/cli/**`). `acp config keys --json`: every key path with `<name>` placeholders for maps (`profiles.<name>.weekly_ceiling_pct`), kind (`string`, `int`, `bool`, `duration`, `list`, `map`), default, and a one-line doc from a constants table; derived by reflection over `Ruleset` mapstructure tags so a new field cannot be forgotten (a test fails when a field has no doc). `acp config get KEY [--json]` (dots, or `::` as `config set` does) and `acp config show --effective --json`. Acceptance: golden for the keys list (regenerate only after reading the diff); `get` on a dotted key such as `models::gpt-5.1`; unknown key exits 1 with the nearest key named; `help --json` lists the new subcommands.
- [x] **T4 dashserver** (scope: `internal/dashserver/**`, `internal/types/**`, `internal/constants/**`, `testdata/internal/dashserver/**`). The server and `Runner` seam from the HLD, `GET /`, `/api/state`, `/api/graph`, `/api/events`. Host, Origin and token checks, 403 and 502 bodies as in the contract, SSE with 15-second ping and child cleanup on disconnect, graceful shutdown. Acceptance (a fake Runner, `httptest`): wrong Host, wrong Origin, missing and wrong token each 403; DNS-rebinding case `Host: evil.example` 403; state passes stdout through byte for byte; a failing command is 502 with the stderr line and exit code; the stream sends one `data:` per line and a ping, and the child is cancelled when the client goes away (no goroutine leak, `-race`); no import of any backend package (archtest).
- [ ] **T5 cli-queue** (scope: `internal/cli/**`, `testdata/internal/cli/**`). `acp pause TICKET... | --queue`, `acp resume TICKET... | --queue`, `acp queue [--json]`, `acp queue priority TICKET low|normal|high`, all `--json`-capable, owner and role rules from T1, help rows and `help --json` entries. Acceptance: in-process CLI tests like `stop_test.go`, a golden for `help` top, exit codes (2 usage, 1 refused), `--queue` with tickets is a usage error.
- [ ] **T6 tail** (scope: `internal/cli/**`, `internal/terminal/**`). `acp tail TICKET [--lines N] [--json]` through the existing `Host` capture, cleaned by `safe()`, 40 lines default and 200 at most, refuses a ticket with no terminal. Acceptance: fake host test, control characters stripped, 201 lines is a usage error.
- [x] **T7 cmd-dashboard** (scope: `internal/cli/**`, `internal/app/**`, `internal/archtest/**`, `internal/config/**`, `configs/**`, `testdata/internal/config/**`, `AGENTS.md`). `acp dashboard [--port N] [--listen ADDR] [--open]`, token generated with `crypto/rand`, URL printed, `dashboard.port` config key (validated 1 to 65535, default 6900, route goldens regenerated only if the diff is the generation line), `--open` uses the platform opener and never blocks; archtest rule for the new packages. Adds a `web/` line to the layout in AGENTS.md section 2. Size check: build `./cmd/acp` with `-ldflags="-s -w"` before and after, and the difference stays at or below 200 KB (the number goes in the pull request). Acceptance: port busy gives a clear error and exit 1; `--listen` prints the warning; a test starts the server on port 0 and fetches `/` and `/api/state` with the fake runner.
- [ ] **T8 state-json** (scope: `internal/cli/**`). `acp state --json` adds `held` per ticket and `queue_paused`; schema stays 1 (additive). After the session join it also adds `tokens` and `cost`. Acceptance: golden for a held ticket and a paused queue; the band's reader and `help --json` unaffected.
- [ ] **T9 actions** (scope: `internal/dashserver/**`, `web/**`). `POST /api/do` with the fixed command table, the orchestrator switch, confirm dialog for Force stop that names the ticket, optimistic UI replaced by the next event. Acceptance: table test of every cmd to its argv, a free-form command is 400, user text always after `--`, a refused command shows its message in the page.
- [ ] **T10 config-editor** (scope: `internal/dashserver/**`, `web/**`). `/api/config`, `/api/config/keys`, a form from the key list, Validate (runs `acp config validate` on a temporary copy) and Save through `acp config set`; add and edit routes, profiles, ceilings and pricing. Acceptance: invalid value shows all errors together and writes nothing; saving changes the ruleset generation shown in the header.
- [ ] **T11 deprecate-tui-and-release** (scope: docs, `internal/cli/**`). Parity checklist (every TUI screen has its dashboard counterpart), `acp tui` prints a deprecation line, README, HLD, ADR status to Accepted, CHANGELOG, release 0.14.0 (0.13.0 is the read-only dashboard); removal of `internal/tui` is a later release the owner dates.

Small follow-ups on the built version: the page keeps its state history only since it was opened (it has no store of its own by design); the Config screen shows the port and the ruleset generation only until T10.

Not in version 1: freezing a running worker's process (a stopped process keeps its scope lease and quota slot with no way to tell), remote or multi-user access, authentication beyond the per-run token, editing `config.yml` comments (writes are `config set`, which drops comments).

How workers are run (lessons from this repository, 2026-12-18): the orchestrator writes one brief per ticket; headless Grok (`composer-2.5`) ends its whole run at the first command its allow rules refuse, so every brief starts with the same top block (first command `acp role driver`; never `cd`; no `&&`, `;`, `|` or `2>&1`; one command per call; allowed commands listed) and ends with `acp report --evidence`. The orchestrator reads every diff, runs `gofmt -l`, `go test -race` for the touched packages and `make test`, sends findings back as a feedback brief, and opens the pull request only after the checks pass.

## Web console (ADR 0059, started 2026-12-19)

Design reference (interactive, sample data only): https://claude.ai/artifact/N8kvqwmgXVNongtvGUhRPX. Rebuilds the read-only dashboard of 0.13.0 with the same server and the same four routes; no new backend feature. Each ticket is test first.

- [x] **C0 stack-spike** (151 KB gzip JS, 4 KB gzip CSS for React, React Flow and Tailwind alone; see ADR 0059): scaffold `web/` with Vite, React, TypeScript strict, Tailwind v4, shadcn/ui and `@xyflow/react`; build a page with one canvas and one shadcn component; record gzip size and the binary growth in ADR 0059. Gate: `web/dist` under 400 KB gzip.
- [x] **C1 scaffold** (built 2026-12-19): `web/` project files, lock file, `make web` (build) and `make web-check` (rebuild and diff `web/dist`), CI job, `web/embed.go` embeds `dist`, `dashserver` serves `/assets/*` and the new CSP, tests for both, `.claude/rules/web.md` and AGENTS.md updated.
- [ ] **C2 tokens-shell**: Tailwind theme tokens from the concept (light, dark, system), density switch, app shell (rail, top bar, status pills), command palette.
- [ ] **C3 data-layer**: typed client for `/api/state`, `/api/graph`, `/api/events` (token from the URL, then removed from the address bar), SSE with backoff and the replay filter, fixtures in `testdata/web`.
- [ ] **C4 overview**: bento tiles (right now, needs attention, live agents with sorting and show more, quota, cost, queue, events, steps), tile reorder by handle.
- [ ] **C5 pipeline**: React Flow canvas, time-scaled and dependency layouts, lanes by role or provider with fold, minimap, filters, scroll to pan and Ctrl or pinch to zoom, animated fit, step drawer with history, steps table.
- [ ] **C6 polish-release**: keyboard and screen reader pass, reduced motion, contrast check of both themes, docs (README, HLD, ADR size number), release 0.14.0.
Order: C0, then C1, then C2 and C3, then C4 and C5 in parallel, then C6.
