# TODO

What is left, by who can unblock it. Finished work is in [CHANGELOG.md](../CHANGELOG.md), decisions in [ADR.md](ADR.md), structure in [HLD.md](HLD.md), rules in [AGENTS.md](../AGENTS.md). Delete an item when it is done.

## Parity with Paperclip

In order. Done already: dashboard actions and settings, a worktree per ticket, second-agent review, resume on rework (Claude), hard stops on time and quota.

- [ ] **Recurring tickets:** a stored ticket that is submitted on a schedule, run by the scheduler pass.
- [ ] **Goals:** group tickets under a goal and show its progress.
- [ ] **Budgets in money:** needs cost per ticket first (under "Cost and limits").
- [ ] **Verified Codex, Gemini and Cursor workers:** needs signed-in CLIs.
- [ ] **Decide:** remote or phone access, multiple users, secrets and plugins. ADR-4 keeps the dashboard local with one user; these would reverse it.

## Waiting on the owner

- [ ] Decide: an orchestrator session that is resumed or forked gets a new identity and can no longer close its own tickets, which then hold their write scope. Proposed: the operator hands them to a named live session, only once the old owner has ended.
- [ ] Add the status line snippet (HLD, under `acp quota`) to `~/.claude/statusline.sh`; until then ACP has no live Claude reading.
- [ ] Update to the latest release where you use the console (`acp update` or `brew upgrade acp`), then stop a dashboard from before 0.15 by hand once: it recorded no process birth, so ACP will not signal it.
- [ ] Run the real-ACP, screen-reader and macOS pass on the web console.
- [ ] **Codecov upload is off** (ADR-5). To bring it back, an organization owner allows `codecov/codecov-action@*` in the organization's Actions settings and installs the Codecov GitHub App, then `coverage.yml` is restored from git history (it needs `id-token: write`, no secret).
- [ ] A second ruleset `protect-master` (id 29615511) sits beside `master-protection` and is not in `.github/rulesets/`; keep one: `gh api -X DELETE repos/krafterlabs/agent-control-plane/rulesets/29615511`.
- [ ] Secret scanning and push protection are off: `sh scripts/apply-settings.sh --yes` (includes them).
- [ ] Confirm "Allow GitHub Actions to create and approve pull requests" is on.
- [ ] Decide: `config set` drops YAML comments (ADR-1); usage readings do not feed quota severity (ADR-2); pre-release tags sort as text (`rc10` before `rc9`, use `rc.10`).

## Web console (ADR-4)

Design reference (interactive, sample data only): https://claude.ai/artifact/N8kvqwmgXVNongtvGUhRPX. Rebuilds the read-only dashboard of 0.13.0 with the same server and the same four routes; no new backend feature. Each ticket is test first.

- [ ] Move the remaining `web/src/styles/app.css` styles to Tailwind utilities (ADR-4), one view per change: shell, header, strip tiles and meters, inbox rows, table, run map, menu, dialog and palette frames.
- [ ] In a real browser with a live quota reading, check that Refresh on Usage updates the percentage and its "recorded" time.
- [ ] **Console follow-ups** (need ACP backend work, so the console leaves them out): cost, context use, model, working directory and last message per step (T8); Pause, Resume, Undo and the Paused state, which need new commands (T9).
- [ ] **Console polish left from review**: after a rework the event-based start fallback keeps the first "running" time (only for an older `acp`).
- [ ] **Delegation setup**: independent reviews by Grok, Gemini and Cursor need the folder trusted in Grok (done for one run), `agy` signed in and `cursor-agent` logged in; Claude workers wait while the weekly quota is above its 90% ceiling.
- [ ] **Queue control** (T1, T5): `held` and queue pause in the store and scheduler, `acp pause|resume|queue`, priorities. Pause holds queued work only, never freezes a running process.
- [ ] **`acp state --json` adds `held`, `queue_paused`, `tokens`, `cost`** (T8), after the session join under "Cost per agent".

Out of scope for version 1: freezing a running process (it would keep its scope lease and quota slot), remote or multi-user access, user accounts (ADR-4).

## Any agent can take

- [ ] **Resume on rework for Codex:** `codex resume` needs the id Codex chose; capture it from the hook payload. Gemini is unchecked.
- [ ] **Same consolidation for the `skills` repository** (6 jobs, a two-version Python matrix for a suite that runs in under a second).
- [ ] **Habit:** open pull requests as drafts (the `ci` job skips drafts), push once, then mark ready; many pushes were a large share of the minutes.
- [ ] Parallel e2e tests: with `t.Parallel`, `TestFullFlowWithGenericProvider` failed two of three passes. Find out whether load explains it or reconcile can block a live worker, then parallelize (10 s instead of 31 s).
- [ ] Registry-driven CLI dispatch (ADR-1) would let `help --json`, dispatch and completion share one table; owner decision on the e2e tests is pending.
- [~] Rules rollout ([ADR-1](ADR.md#adr-1-product-and-code)): `buildinfo`, `graph`, `update`, `usage` are migrated. Remaining: `task`, `config`, `store`, `scheduler`, `session`, `terminal`, `provider`, `proc`, `monitor`, `install`, `cli`, `app`; one package per pull request, in dependency order.
- [ ] CLI registry and test strategy ([ADR-1](ADR.md#adr-1-product-and-code)): the help table exists; the registry that also drives dispatch, role and app mode, and completion does not. Owner decision pending on replacing e2e and PTY tests.

## Code review follow-ups (2026-12-23)

- [ ] **Second terminal backend:** the managed-worker guard fails closed only under `tmux` (`session/guard.go` `underTmux`). A new adapter must answer for this before it ships, or a failed inventory lets a worker through.
- [ ] **Business logic in `cli`:** dashboard process control, marketplace install and quota refresh belong in backend packages; `cli` should parse and print. Do it at the `cli` migration step.
- [ ] **Test seams:** `cli` swaps package variables (dashboard, quota, brew, watch, guard). Pass them in as dependencies at the same step.
- [ ] **Adding a provider** touches `provider.build`, `required`, `ForeignNames`, `HostVersions`, `agentNames` and config `efforts`. Give each adapter one table entry.
- [ ] **One name per fact:** role, access and adapter literals outside `constants`; `sortedKeys` in both `config` and `install`; `config.contains` next to `slices.Contains`.
- [ ] **Long functions:** split `cmdSetup` (204 lines) first; `TestSizeReport` lists the rest. `cmdRework` sits in `cli/quota.go`.
- [ ] **Unused until cost tracking:** `usage.Cost`, `Priced`, `ClaudeSession`, `GrokSession`.

## Needs a tool, an account or a machine

- [ ] **Real Claude install:** run `acp setup -g --plan`, then `acp setup -g` on a machine with `claude`, and confirm `claude plugin list` shows `acp` and `krafterlabs-core` and that `/acp:acp-worker` and `/acp:acp-orchestrator` load. Only fakes have run so far.
- [ ] **Check the CI savings** on the first pull request after this merges: compare its run against run 50392133871 (5 jobs, about 6 billed minutes) and record the numbers in ADR-5.
- [ ] Still unseen on a real worker: `working` then `idle` from `source: hook`, and Gemini (`agy`) or Cursor as workers.
- [ ] **Needs a logged-in Claude:** capture the idle prompt, a working spinner and the folder-trust dialog as fixtures before any pane hint may say `idle` or `working`.
- [ ] **Folder trust stops a new worker:** Codex 0.180.0 and Gemini CLI 0.74.1 ask to trust a folder they have not seen, and the worker waits there. Codex remembers the repository, worktrees included; Gemini asks again for each worktree. ACP reports the activity as `unknown`, so `launch --wait` runs to its timeout.
- [ ] **Unverified providers show `unknown`:** Gemini, Codex and Cursor turn hooks and screens, and generic commands. Each needs its CLI installed here and real captures.
- [ ] **Needs a logged-in Claude:** confirm a pasted message is submitted (the Enter after 200 ms is not swallowed) and that `UserPromptSubmit` fires for it.
- [ ] **herdr backend (blocked):** herdr cannot be installed here. Its CAO backend types commands into a pane shell, which breaks the argv rule (ADR-2). Find a way to start an argv array with a custom environment, then pass `terminaltest.Contract` (ADR-2).
- [ ] `waiting_input` stays until the next turn event after a permission is granted, and an interrupted turn stays `working` (`Interrupt` and `StopFailure` hooks are newer than some installed Claude versions).
- [ ] Grok workers: headless `grok` exits at the first command its allow rules do not cover, so the ticket goes Blocked ("terminal lost: not observed after launch"). A broad `--allow Bash` is not acceptable (`--deny` is then ignored), and `cd X && cmd` is refused: tell Grok to run one command per call. Open: a vendor way to ask for approval headless.
- [ ] Grok prints "Hooks loaded with 3 errors": it skips the subagent entries in `~/.cursor/hooks.json` while `[features] cursor_hook_entries` is off. Harmless; the owner's choice.
- [ ] Unattended agy through `acp launch` failed five times: ReadFile was denied despite rules (it needed `printenv` for `ACP_BRIEF_FILE`), a failed launch still shows Running, and the generic adapter has no per-provider environment. Needs a verified adapter.
- [ ] **Antigravity (`agy`) host:** `agy agents` reads `~/.gemini/agents` and `~/.gemini/antigravity-cli/agents`, so the Gemini host already covers agents. Unverified: its skills folder, hooks schema (it loads `hooks.json` under `~/.gemini/`), subagent events and launch flags.
- [ ] Darwin binaries are cross-compiled and format-checked only; CI never runs them natively. A native macOS test run is the owner's step.
- [ ] Install from the published release on a clean machine (needs the repo readable without login).
- [ ] Gemini, Cursor and Codex: agent, skill and hook file formats follow vendor docs (see docs/HLD.md, hosts and roles) and are tested for validity and rollback only; none of those CLIs is installed here. Gemini launch flags (`--approval-mode`, `--prompt-interactive`) are provisional too.
- [ ] Gemini has no documented subagent hook, so ACP records no native subagent events for it. Codex agent files cannot enforce read-only; Cursor's hook timeout unit and `cursor-agent` hook parity are unconfirmed.
- [ ] Cursor already has `cursor-*.md` agent files under `~/.cursor/agents` on this machine (not written by this ACP); check for name clashes before the real-home `make setup`.
- [ ] **Codex bridge** (needs a Codex CLI to verify flags and whether its sandbox lets `acp` write the ledger; Codex works today through a configured `command`).
- [ ] **cmux adapter** (wait for a proven adapter; there is no cmux here).

## Cost and limits

- [ ] Join a ticket to its vendor session ID. Open question: Claude's `sessionId` is in hook payloads, Grok's is in `~/.grok/sessions/<folder>/prompt_history.jsonl`; neither is stored on the ACP session row today. An explorer run on this failed (three times) on shell-policy refusals, so the code still needs reading by hand.
- [ ] Cost per step in the web console, `acp status` and `acp state --json` (`tokens`, `cost`, `source`); `--` when unknown.
- [ ] Find a usage source for Cursor (no usage command, no local data found).
- [ ] Check the Codex rollout `token_count` fields for cost.
- [ ] Cursor: no usage command in `cursor-agent`, and it is not logged in here (`cursor-agent login` is the owner's step), so there is no reading.
- [ ] Gemini CLI (not installed here) and Codex: confirm the readings on a real account. Needs the CLIs.
- [ ] Estimate for providers with no reading (ledger counts over 7 days against an operator `weekly_budget`), labelled as an estimate. Waiting on the owner's answer: may an estimate hold work, or only warn?
- [ ] Show the source (`tool` or `estimate`) and reset time in `acp quota --json` and `acp state --json`.
- [ ] Verify the Codex quota reader against a real Codex session (fixtures only so far).
- [ ] Gemini CLI and Antigravity have no hooks ACP can use, so their sub-agents and busy/idle state are not tracked.

## Not planned

- [ ] **MCP front (rejected for now):** no evidence that agents fail or waste tokens with the CLI and the ACP skills. Revisit with transcripts that show it.

## Accepted limits (revisit if they bite)

- `fake.Replace` is exported because scheduler and session tests in other packages need it; `fake` is a test double.
- `make setup DRY_RUN=1` builds offline; a module missing from the local cache fails it by design.
