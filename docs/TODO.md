# TODO

What is left, by who can unblock it. Finished work is in [CHANGELOG.md](../CHANGELOG.md), decisions in [ADR.md](ADR.md), structure in [HLD.md](HLD.md), rules in [AGENTS.md](../AGENTS.md). Delete an item when it is done.

## Waiting on the owner

- [ ] Decide: an orchestrator session that is resumed or forked gets a new identity and can no longer close its own tickets, which then hold their write scope. Proposed: the operator hands them to a named live session, only once the old owner has ended.
- [ ] Add the status line snippet (HLD, under `acp quota`) to `~/.claude/statusline.sh`; until then ACP has no live Claude reading.
- [ ] Update to 0.20.0 where you use the console (`acp update`), then stop a dashboard from before 0.15 by hand once: it recorded no process birth, so ACP will not signal it.
- [ ] Run the real-ACP, screen-reader and macOS pass on the web console.
- [ ] **Codecov upload is off** (ADR 0061). To bring it back, an organization owner allows `codecov/codecov-action@*` in the organization's Actions settings and installs the Codecov GitHub App, then `coverage.yml` is restored from git history (it needs `id-token: write`, no secret).
- [ ] A second ruleset `protect-master` (id 29615511) sits beside `master-protection` and is not in `.github/rulesets/`; keep one: `gh api -X DELETE repos/krafterlabs/agent-control-plane/rulesets/29615511`.
- [ ] Secret scanning and push protection are off: `sh scripts/apply-settings.sh --yes` (includes them).
- [ ] Confirm "Allow GitHub Actions to create and approve pull requests" is on.
- [ ] Decide: `config set` drops YAML comments (ADR 0033); usage readings do not feed quota severity (ADR 0033); pre-release tags sort as text (`rc10` before `rc9`, use `rc.10`).

## Web console (ADR 0059)

Design reference (interactive, sample data only): https://claude.ai/artifact/N8kvqwmgXVNongtvGUhRPX. Rebuilds the read-only dashboard of 0.13.0 with the same server and the same four routes; no new backend feature. Each ticket is test first.

- [ ] Move the remaining `web/src/styles/app.css` styles to Tailwind utilities (ADR 0070), one view per change: shell, header, strip tiles and meters, inbox rows, table, run map, menu, dialog and palette frames.
- [ ] In a real browser, check comfortable density on every view and that Refresh on Usage updates the percentage and its "recorded" time.
- [ ] Run map: some dependency lines pass behind cards.
- [ ] **Console follow-ups** (need ACP backend work, so the console leaves them out): cost, context use, model, working directory and last message per step (T8); Pause, Resume, Undo and the Paused state, which need new commands and an actions endpoint (T9).
- [ ] **Console polish left from review**: `acp send` and `acp close` argument parsing for text that starts with `-`; after a rework the event-based start fallback keeps the first "running" time (only for an older `acp`).
- [ ] **Delegation setup**: independent reviews by Grok, Gemini and Cursor need the folder trusted in Grok (done for one run), `agy` signed in and `cursor-agent` logged in; Claude workers wait while the weekly quota is above its 90% ceiling.
- [ ] **Queue control** (T1, T5): `held` and queue pause in the store and scheduler, `acp pause|resume|queue`, priorities. Pause holds queued work only, never freezes a running process.
- [ ] **`acp tail TICKET`** (T6): last lines of a worker's terminal, cleaned by `safe()`, 200 at most.
- [ ] **`acp config keys --json`** (T3) and the config editor in the page (T10).
- [ ] **`acp state --json` adds `held`, `queue_paused`, `tokens`, `cost`** (T8), after the session join under "Cost per agent".
- [ ] **Actions in the page** (T9): `POST /api/do` with a fixed command table, an explicit "act as orchestrator" switch, a confirm step naming the ticket for force stop.
- [ ] **Retire the TUI** (T11): parity checklist, deprecation line, then removal of `internal/tui` in a release the owner dates.

Out of scope for version 1: freezing a running process (it would keep its scope lease and quota slot), remote or multi-user access, any authentication (ADR 0072).

## Decision records (P4)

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

## Any agent can take

- [ ] **Same consolidation for the `skills` repository** (6 jobs, a two-version Python matrix for a suite that runs in under a second).
- [ ] **Habit:** open pull requests as drafts (the `ci` job skips drafts), push once, then mark ready; many pushes were a large share of the minutes.
- [ ] Parallel e2e tests: with `t.Parallel`, `TestFullFlowWithGenericProvider` failed two of three passes. Find out whether load explains it or reconcile can block a live worker, then parallelize (10 s instead of 31 s).
- [ ] Registry-driven CLI dispatch (ADR 0025) would let `help --json`, dispatch and completion share one table; owner decision on the e2e tests is pending.
- [~] Rules rollout ([ADR 0024](ADR.md#0024-go-structure-and-naming), [ADR 0035](ADR.md#0035-convention-tests-scope-and-the-05-review-fixes)): `buildinfo`, `graph`, `update`, `usage` are migrated. Remaining: `task`, `config`, `store`, `scheduler`, `session`, `terminal`, `provider`, `proc`, `monitor`, `install`, `tui`, `cli`, `app`; one package per pull request, in dependency order.
- [ ] CLI registry and test strategy ([ADR 0025](ADR.md#0025-cli-registry-and-in-process-tests)): the help table exists; the registry that also drives dispatch, role and app mode, and completion does not. Owner decision pending on replacing e2e and PTY tests.

## Needs a tool, an account or a machine

- [ ] **Real Claude install:** run `acp setup -g --plan`, then `acp setup -g` on a machine with `claude`, and confirm `claude plugin list` shows `acp` and `krafterlabs-core` and that `/acp:acp-worker` and `/acp:acp-orchestrator` load. Only fakes have run so far.
- [ ] **Check the CI savings** on the first pull request after this merges: compare its run against run 50392133871 (5 jobs, about 6 billed minutes) and record the numbers in ADR 0063.
- [ ] Still unseen on a real worker: `working` then `idle` from `source: hook`, and Gemini (`agy`) or Cursor as workers.
- [ ] **Needs a logged-in Claude:** capture the idle prompt, a working spinner and the folder-trust dialog as fixtures before any pane hint may say `idle` or `working`.
- [ ] **Unverified providers show `unknown`:** Gemini, Codex and Cursor turn hooks and screens, and generic commands. Each needs its CLI installed here and real captures.
- [ ] **Needs a logged-in Claude:** confirm a pasted message is submitted (the Enter after 200 ms is not swallowed) and that `UserPromptSubmit` fires for it.
- [ ] **herdr backend (blocked):** herdr cannot be installed here. Its CAO backend types commands into a pane shell, which breaks the argv rule (ADR 0016). Find a way to start an argv array with a custom environment, then pass `terminaltest.Contract` (ADR 0040).
- [ ] `waiting_input` stays until the next turn event after a permission is granted, and an interrupted turn stays `working` (`Interrupt` and `StopFailure` hooks are newer than some installed Claude versions).
- [ ] Grok workers: headless `grok` exits at the first command its allow rules do not cover, so the ticket goes Blocked ("terminal lost: not observed after launch"). A broad `--allow Bash` is not acceptable (`--deny` is then ignored), and `cd X && cmd` is refused: tell Grok to run one command per call. Open: a vendor way to ask for approval headless.
- [ ] Grok prints "Hooks loaded with 3 errors": it skips the subagent entries in `~/.cursor/hooks.json` while `[features] cursor_hook_entries` is off. Harmless; the owner's choice.
- [ ] Unattended agy through `acp launch` failed five times: ReadFile was denied despite rules (it needed `printenv` for `ACP_BRIEF_FILE`), a failed launch still shows Running, and the generic adapter has no per-provider environment. Needs a verified adapter.
- [ ] **Antigravity (`agy`) host:** `agy agents` reads `~/.gemini/agents` and `~/.gemini/antigravity-cli/agents`, so the Gemini host already covers agents. Unverified: its skills folder, hooks schema (it loads `hooks.json` under `~/.gemini/`), subagent events and launch flags.
- [ ] Darwin binaries are cross-compiled and format-checked only; CI never runs them natively. A native macOS test run is the owner's step.
- [ ] Nobody has used the dashboard in a real macOS terminal. The macOS amd64 binary is cross-compiled and format-checked only.
- [ ] Install from the published release on a clean machine (needs the repo readable without login).
- [ ] Gemini, Cursor and Codex: agent, skill and hook file formats follow vendor docs (see docs/HLD.md, hosts and roles) and are tested for validity and rollback only; none of those CLIs is installed here. Gemini launch flags (`--approval-mode`, `--prompt-interactive`) are provisional too.
- [ ] Gemini has no documented subagent hook, so ACP records no native subagent events for it. Codex agent files cannot enforce read-only; Cursor's hook timeout unit and `cursor-agent` hook parity are unconfirmed.
- [ ] Cursor already has `cursor-*.md` agent files under `~/.cursor/agents` on this machine (not written by this ACP); check for name clashes before the real-home `make setup`.
- [ ] **Codex bridge** (needs a Codex CLI to verify flags and whether its sandbox lets `acp` write the ledger; Codex works today through a configured `command`).
- [ ] **cmux adapter** (wait for a proven adapter; there is no cmux here).

## Cost and limits

- [ ] Join a ticket to its vendor session ID. Open question: Claude's `sessionId` is in hook payloads, Grok's is in `~/.grok/sessions/<folder>/prompt_history.jsonl`; neither is stored on the ACP session row today. An explorer run on this failed (three times) on shell-policy refusals, so the code still needs reading by hand.
- [ ] `COST` column on the Agents screen, `acp status` and `acp state --json` (`tokens`, `cost`, `source`); `--` when unknown.
- [ ] Find a usage source for Cursor (no usage command, no local data found).
- [ ] Check the Codex rollout `token_count` fields for cost.
- [ ] Cursor: no usage command in `cursor-agent`, and it is not logged in here (`cursor-agent login` is the owner's step), so there is no reading.
- [ ] Gemini CLI (not installed here) and Codex: confirm the readings on a real account. Needs the CLIs.
- [ ] Estimate for providers with no reading (ledger counts over 7 days against an operator `weekly_budget`), labelled as an estimate. Waiting on the owner's answer: may an estimate hold work, or only warn?
- [ ] Show the source (`tool` or `estimate`) and reset time in `acp quota --json` and `acp state --json`.
- [ ] Verify the Codex quota reader against a real Codex session (fixtures only so far).
- [ ] A running agent's folder is read from `/proc`, so on macOS its row shows the process id instead of the folder name.
- [ ] Gemini CLI and Antigravity have no hooks ACP can use, so their sub-agents and busy/idle state are not tracked.

## Not planned

- [ ] **MCP front (rejected for now):** no evidence that agents fail or waste tokens with the CLI and the ACP skills. Revisit with transcripts that show it.

## Accepted limits (revisit if they bite)

- `fake.Replace` is exported because scheduler and session tests in other packages need it; `fake` is a test double.
- `make setup DRY_RUN=1` builds offline; a module missing from the local cache fails it by design.
