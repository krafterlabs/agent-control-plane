# TODO

What is left, by who can unblock it. Updated 2026-12-16 (0.5.0 release: #3, #4, #5; 0.5.1: #6, #7). Finished work is in [CHANGELOG.md](../CHANGELOG.md); decisions are in [ADR.md](ADR.md); structure is in [HLD.md](HLD.md). 0.3.0 is the first release of the clean history; this file lists what is done in it and what remains.

## Done in 0.3.0

- Dashboard provider, model, effort and state word; arrow keys walk Agents then Queue, also in filter mode.
- Default `review` profile launchable (Claude Opus, medium, read-only); Codex review is a `model_ref` override.
- `acp setup -g` for every supported host, `--plan` and `--rollback`; no `ACP_SETUP_LIVE`.
- CLI help redesign: one table drives `acp -h`, `acp help X` and `acp X -h` (exit 0, stdout), unknown commands point to `acp help`.
- Tag-driven GoReleaser release, one Linux CI job mirroring `make verify`, path filters, CI bot approval, squash-only protected `master` (scripts, not yet applied).
- Faster `install.sh` with progress and next steps.
- Git hooks (`make hooks`), `make verify`, `make ship`, `make cover`.
- Docs trimmed to ADR, HLD and TODO; README is a short entry point.
- `uninstall.sh` (plan, confirmation, `--dry-run`, `--purge`) and two rollback fixes: generation 0 is a no-op, an updated `acp` binary no longer blocks rollback ([ADR 0032](ADR.md#0032-uninstall-script-and-binary-aware-rollback)).
- `make verify` passed all 13 stages on the final tree.

## Agent activity and CAO review

Decisions are in [ADR 0036](ADR.md#0036-agent-activity-state-and-blocking-launch). Ideas came from AWS CLI Agent Orchestrator (CAO); each was kept only if it fixed a concrete ACP failure.

Done (tests first):

- [x] Activity state per live ticket (`working`, `idle`, `waiting_input`, `unknown`) in `acp state` (human and `--json`) and the dashboard, from Claude `UserPromptSubmit`, `Stop` and `PermissionRequest` hooks attributed by process evidence and attempt; ledger schema v6 (`activity` table, upgrade from v5 tested, pruned with its ticket).
- [x] Pane hint when no hook reading exists: Claude input dialogs only (`waiting_input`, labelled heuristic), from two real Claude 2.1.348 captures in `testdata/internal/provider/claude`; pane text is cleaned, capped at 8 KB and never stored.
- [x] `acp launch --wait [--timeout D]`, covered by unit tests in `internal/cli/launch_wait_test.go` (the end-to-end tests first written for it were removed, ADR 0037).
- [x] All test data moved to the root `testdata/`, mirroring package paths, with archtest guards ([ADR 0037](ADR.md#0037-test-data-lives-in-the-root-testdata-folder)).
- [x] Lean pull-request CI: drafts skipped, `cmd-race` only after merge, bookkeeping jobs on 1-core `ubuntu-slim` (the test job stays on 2 cores) ([ADR 0038](ADR.md#0038-lean-pull-request-ci)).
- [x] Coverage floor (77%, from `codecov.yml`) in CI and Codecov upload over OIDC; faster dashboard and e2e tests; two redundant e2e tests removed ([ADR 0039](ADR.md#0039-coverage-floor-and-codecov)).
- [ ] **Owner:** install the Codecov GitHub App on this repository (https://github.com/apps/codecov, choose only `agent-control-plane`). No secret is needed: the upload uses OIDC. If the organization limits which actions may run, also allow `codecov/codecov-action@*` (Settings, Actions, General); with it in `ci.yml` the CI workflow failed to start, and `coverage.yml` failed to start the same way on the 0.5.0 merge (ADR 0039).
- [ ] Parallel e2e tests: with `t.Parallel` in the rig, `TestFullFlowWithGenericProvider` failed two of three passes (worker never reported; once "terminal lost: not observed after launch"). Find out whether load alone explains it or whether reconcile can block a live worker, then parallelize (10 s instead of 31 s).

Open, by who unblocks them:

- [x] Verified 2026-12-16 on a logged-in Claude 2.1.349, in an isolated `ACP_HOME` and tmux socket: an orchestrator launched an implementer with `--wait`, the worker wrote its file and reported, and the orchestrator closed the ticket with no human input (34s). A worker needing an unapproved command reported `waiting_input` from `source: hook` and `--wait` returned its prompt (16s).
- [ ] Still unseen on a real worker: `working` then `idle` from `source: hook`, and Gemini (`agy`) or Cursor as workers.
- [ ] **Needs a logged-in Claude:** capture the idle prompt, a working spinner and the folder-trust dialog as fixtures before any pane hint may say `idle` or `working`.
- [ ] **Unverified providers show `unknown`:** Gemini, Codex and Cursor turn hooks and screens, and generic commands. Each needs its CLI installed here and real captures.
- [x] `acp send TICKET MESSAGE`: stored per attempt, delivered only at a hook-verified idle turn, one per turn, as a bracketed paste whose text never reaches argv; never retried ([ADR 0040](ADR.md#0040-acp-send-delivers-at-an-idle-turn)).
- [ ] **Needs a logged-in Claude:** confirm a pasted message is submitted (the Enter after 200 ms is not swallowed) and that `UserPromptSubmit` fires for it.
- [ ] **herdr backend (blocked on a real herdr):** herdr is not installable in the build environment (its site is not reachable). CAO's backend starts agents by typing a command into a pane shell (`herdr pane run`), which breaks the argv rule (ADR 0016); verify a herdr way to start an argv array with a custom environment first, then make the adapter pass `internal/terminal/terminaltest.Contract`, which the fake and tmux hosts already run (ADR 0040).
- [ ] **MCP front (rejected for now):** no evidence that agents fail or waste tokens with the CLI and the `acp-driver` skill. Revisit with transcripts that show it.
- [ ] `waiting_input` stays until the next turn event after a permission is granted, and an interrupted turn stays `working` (`Interrupt` and `StopFailure` hooks are newer than some installed Claude versions).

## Dashboard (0.6.0)

Done: one-list layout, named screens, status filters, app and role columns, unassigned agents, role assignment, sub-agents in the tree, per-app Setup screen ([ADR 0046](ADR.md#0046-the-dashboard-is-one-list-with-named-screens)).

Open:

- [x] Quota is read automatically from Claude Code, Codex and Antigravity (ADR 0047); manual recording is removed.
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

Fixed, each with a test that failed first:

- [x] `acp graph` printed escape sequences from ticket names (text, layers, DOT). Names, roles and providers are cleaned in `graph.Build` with the new `utils.Safe` (moved from `cli`).
- [x] DOT labels were escaped twice, so Graphviz showed a literal `\n`. One escaper now.
- [x] `acp config set models.gpt-5.1 ...` failed because the key split on every dot. `::` is accepted as the separator.
- [x] `acp config show --effective` printed Go field names (`Providers`), not config keys, so the output was not valid config. `Ruleset.EffectiveYAML` writes the `mapstructure` names and round-trips through `Parse`.
- [x] The dashboard rescanned `~/.claude/projects` and `~/.gemini/tmp` on every 2 second snapshot. Cached for a minute.
- [x] The usage collector counted whole files touched in the window, and counted repeated Claude messages again. It now counts lines in the window, once per message id.
- [x] `update.Newer("v0.4.0-rc1", "v0.4.0")` was false. Pre-releases order before their release.
- [x] `update.check_interval` was validated but read by nothing. Removed (route goldens: generation line only).
- [x] The dashboard graph repeated `graph.Build`'s layering. It now uses `Ticket.Layer`; the sanitizer had to copy the new field.
- [x] `acp roles edit ../x` opened the editor before rejecting the name; it now fails first. Duplicate access and source mapping in `roles list` merged.
- [x] `ACP_UPDATE_*` environment names are constants; a dead error branch in `cmdUpdate` removed; CHANGELOG no longer claims usage feeds severity.

Also fixed in the second pass (tests first):

- [x] `config edit` and `roles edit` lost the operator's edit when validation failed; the temp file is kept and its path is in the error.
- [x] A Claude transcript line over 4 MiB stopped that file's scan; long lines are skipped. Gemini files over 8 MiB are skipped.
- [x] `ACP_UPDATE_*_URL` accepted plain http; now https or loopback only.
- [x] `AssetHookSet` returned nil on a bad embed (no hooks installed); it panics at start-up instead.
- [x] `doctor`, the dashboard and `setup` built the install layout three ways (only doctor honoured `ACP_INSTALL_HOME`); one helper (`resolveLayout`).

Open, recorded decisions for the owner (not defects):

- [ ] `config set` drops YAML comments (ADR 0033). A node-level edit would keep them; say if it is worth the code.
- [ ] Usage readings do not feed quota severity (ADR 0033). Say if they should.
- [ ] Pre-release ordering compares identifiers as text, so `rc10` sorts before `rc9`; use `rc.10` style tags.
- [x] The new 0.4 packages (`buildinfo`, `usage`, `graph`, `update`) are migrated (0.5 review).

## 0.5 review

Whole-codebase review by Claude on 2026-12-15 against AGENTS.md, every lens (security, Go practice, config and names, external interfaces, TUI and CLI, data, layout, tests, CI and release, docs). Each finding had a concrete trigger, reproduced on this tree; each fix started with a test that failed. Decisions: [ADR 0035](ADR.md#0035-convention-tests-scope-and-the-05-review-fixes). Baseline: `make test` failed once on `TestFullFlowWithGenericProvider`; flake check, `go test -race -count=3 ./cmd/...` and `make setup DRY_RUN=1` passed.

Plan, by rank (correctness and data loss, security, load, missing tests, speed, leanness), one batch per package group:

1. archtest and foundation: add the seven checks AGENTS.md names; split `constants`; migrate the 0.4 packages.
2. scheduler, session, store: reconcile race, worker session race, indexes, DSN escaping.
3. utils, config, install, update: one atomic write with fsync; redirect policy.
4. tui, app: clock in `View`, notice sanitizing, XDG paths.
5. scripts, CI, docs.

Fixed (test that failed first in brackets):

- [x] Must, correctness: a worker that ran `acp role driver` before its launch was recorded got session `run-<attempt>`, so its `acp report` was refused and the ticket stayed Running; this was the `TestFullFlowWithGenericProvider` flake. `internal/session/caller.go` [`TestWorkerEnrollingBeforeItsLaunchIsRecordedGetsTheTicketSession`].
- [x] Must, correctness: `Reconcile` took the inventory before reading Running tickets, so a ticket launched by a concurrent `launch` or `tick` was moved to Blocked ("terminal lost"). `internal/scheduler/reconcile.go` [`TestReconcileDoesNotBlockATicketLaunchedAfterItsInventory`].
- [x] Must, rules: AGENTS.md cited seven archtests that did not exist, so import directions, constant placement and naming, literal env names and sibling tests were unchecked. `internal/archtest/layout_test.go` [the tests themselves failed on `ACP_HOME`, `ACP_BACKEND`, `ACP_TMUX_SOCKET`, `ACP_TICKET` literals; a probe file proved each check fires].
- [x] Should, data: a state path with `?`, `#` or `%` opened a different SQLite file. `internal/store/store.go` [`TestOpenKeepsPathsWithURIMetacharacters`].
- [x] Should, security: `acp update` followed an https to http redirect. `internal/update/update.go` [`TestRedirectsNeverDowngradeFromHTTPS`].
- [x] Should, load: every 2 second snapshot, ticket log and retention prune scanned all of `events`; dependency pruning scanned `deps`. Migration 5 [`TestEventQueriesUseIndexes`].
- [x] Should, data: four atomic-write copies, none fsynced; install state dirs were 0755. `internal/utils/fs.go` [`TestWriteFileAtomicReplacesWithModeAndLeavesNoTemp`, `TestWriteFileAtomicCleansUpWhenRenameFails`; durability itself cannot be unit-tested].
- [x] Should, TUI: `View` read the clock (`age()`), so two renders of one model could differ. `internal/tui/model.go` [`TestViewNeverReadsTheClock`].
- [x] Should, security: an action error was shown in the footer unsanitized. [`TestActionErrorNoticeIsCleaned`].
- [x] Should, data: relative `XDG_*_HOME` was used relative to the cwd; a relative `ACP_HOME` gave hooks a different ledger. `internal/app/app.go` [`TestResolvePathsTable`, `TestRelativeACPHomeBecomesAbsolute`].
- [x] Should, security: a truncated `curl | sh` of `install.sh` or `uninstall.sh` ran a partial script. [`scripts/test-truncation.sh`].
- [x] Should, from the independent review: the DSN fix broke relative ledger paths (`file://rel.db` is read as a URI authority). `Open` makes the path absolute first [`TestOpenAcceptsARelativePath`]. Also fixed (Nice): reconcile keys the pre-read by attempt; the `run-` prefix is one constant used by `task`, `session` and `tui`; directory fsync tolerates EINVAL and ENOTSUP.
- [x] Nice: `install.sh` printed `(vX, pinnedvX)` [`scripts/test-install.sh`]; SC2015 in `scripts/test-install.sh`; an `OperatorClose` event error was dropped; staticcheck S1011 and SA4000; dead `types.EnvFunc`; duplicate exit-code constants.
- [x] CI and release: `persist-credentials: false`, no Go cache in the release job, GoReleaser pinned to v2.20.6, CI runs `cmd-race` and `setup-dry-run`; `apply-settings.sh` enables secret scanning and push protection.
- [x] Docs: ADR contents statuses and missing 0033 and 0034 rows; HLD said `graph`, `usage`, `buildinfo` and the foundation were planned, listed old dashboard keys and `acp version` without `--json`; README said the owner reports; AGENTS.md and the rules named files and tables that do not exist.

Not fixed, with the reason and who unblocks it:

- [ ] Pin third-party actions to commit SHAs (GitHub hardening guide). Resolving the SHAs needs read access to the action repositories, outside this session's scope. Owner, or an agent with that access.
- [ ] A worker that double-forks so its parent becomes a session subreaper (`systemd --user`) might enroll that process as orchestrator. Heuristic identity limit (ADR 0015); needs a probe on a desktop Linux session. Owner.
- [ ] `govulncheck` could not reach `vuln.go.dev` from this environment. Owner or CI (add a `govulncheck` step if wanted).
- [x] The `acp state --json` field `advisor` and the stored native-event kind have their own constants (`STATE_FIELD_ADVISOR`, `NATIVE_KIND_ADVISOR`), so renaming `constants.HOOK_EVENT_ADVISOR` renames neither [`TestAdvisorKindAndFieldKeepTheirValues`].
- [ ] `uninstall.sh` refuses a relative `ACP_HOME` ("must be absolute") while `acp` makes it absolute. Refusing is safe (nothing is deleted); align if it bites. The XDG half is moot since ADR 0044: `XDG_*` only locates an old install, and both `acp` and `uninstall.sh` ignore a relative value. Any agent (Nice).
- [ ] staticcheck ST1012 wants `ErrFoo` names; AGENTS.md mandates `ERR_*`. Kept AGENTS.md; noted as a proposed rule decision in the pull request.
- [x] `internal/app` unit coverage raised to 85.9% [`internal/app/providers_test.go`].
- [ ] Per-package coverage under 77% (total is 85.7% and CI enforces the 77% floor on the total, ADR 0039): `internal/buildinfo` (67%). Any agent.
- [ ] Split backlog from `TestSizeReport`: 20 functions over 60 lines (largest `cmdSetup`, `cmdDoctor`, `Apply`, `cmdLaunch`). Split by job only when touched.

Owner actions (repository settings; not run by agents):

- [ ] A second ruleset `protect-master` (id 29615511) targets the default branch beside `master-protection` and is not in `.github/rulesets/`. Keep one: `gh api -X DELETE repos/krafterlabs/agent-control-plane/rulesets/29615511`.
- [ ] Secret scanning and push protection are off on this public repository: `sh scripts/apply-settings.sh --yes` (now includes them).
- [ ] Confirm "Allow GitHub Actions to create and approve pull requests" is on (the Actions settings API is not readable from here): `gh api repos/krafterlabs/agent-control-plane/actions/permissions/workflow`.

## Remaining

Scope decision: [ADR 0023](ADR.md#0023-acp-03-scope) (accepted in a reduced form). Sizes S, M, L.

- [x] TUI color coding, stage meter and elapsed time: one meaning per color across panes (state table and severity bands), a `[##---] running` meter with the state word kept, an Agents summary line, elapsed time per ticket and started and updated times in the detail pane, a color legend in the `?` help. The view must not read the clock.
- [x] Verify `uninstall.sh` against a real install on a scratch home, not only the fake `acp` used in its tests.

- [x] Graph, config commands, usage and versions (items C, D, E, F, G below).
- [~] Rules rollout ([ADR 0024](ADR.md#0024-go-structure-and-naming), [ADR 0035](ADR.md#0035-convention-tests-scope-and-the-05-review-fixes)): foundation packages split by domain; `buildinfo`, `graph`, `update`, `usage` migrated and checked by every archtest. Remaining: `task`, `config`, `store`, `scheduler`, `session`, `terminal`, `provider`, `proc`, `monitor`, `install`, `tui`, `cli`, `app` (40 files without a sibling test are part of that backlog). Unblocked by: any agent, one package per pull request, in dependency order.
- [ ] CLI registry and test strategy ([ADR 0025](ADR.md#0025-cli-registry-and-in-process-tests)): the help table exists; the registry that also drives dispatch, role and app mode, and completion does not. Owner decision pending on replacing e2e and PTY tests.
- [x] Hooks as assets: hook definitions live in embedded `internal/install/assets/hooks.json` loaded via `AssetHookSet`.
- [x] Skills and agents metadata: `acp_version` stamp in installed skill/agent files and `manifest.json`, plus optional `version` and `tags` in role frontmatter.
- [x] TUI graph view: dependency graph (`g`) and read-only config (`c`) views in the dashboard.
- [ ] Unattended agy through `acp launch` (five attempts failed). Findings: under `acp launch` agy was denied ReadFile even with read_file rules (the worker needed `printenv` to see `ACP_BRIEF_FILE`); a failed launch still shows the ticket as Running; the generic adapter has no per-provider environment; `acp launch -h` was broken (fixed in 0.3.0). Needs a verified agy adapter before it can run unattended.

All rows below are done in 0.4.0 (kept as the record of the plan).

| Item | Ticket | What | Size | After |
|---|---|---|---|---|
| prep | T0 | Dispatch stubs for `graph`, `config`, `roles`; empty snapshot fields `Routes`, `Installed`, `Usage`, `Versions` | S | none |
| F | T1, T2 | `buildinfo`, `version --json`, host CLI versions, doctor, header; then the install stamp (`acp_version` in installed files) | M | T0; T1 |
| D | T3, T4 | `acp config` (path, show, validate, edit, init, set) and `acp roles` (list, add, edit, path); read-only Config view | L | T0 |
| E | T5 | Claude and Gemini usage, opt-in collector feeding severity | L | T0, T3 |
| C | T6, T7 | `acp graph` (text, `--mermaid`, `--dot`, `--json`, `--layers`) and the dashboard Graph and Config views | L | T1, T5, T3 |
| G | T8 | Human `acp state`, doctor and rollback hints, completion | S to M | T7 |

Milestones: rc1 prep, T1, T3, T4; rc2 T2 and T5 (Gemini collector present but unverified, needs a real Claude fixture); final T6, T7 (gate: `/ponytail-review` clean in Must and Should, PTY captures reviewed). Later: `tick --watch`, ticket history command, cost estimates, update-check polish. Config schema changes (`usage`, `update`) change `Generation()`: regenerate goldens once per ticket after confirming the diff is only the generation line, in the order T3 then T5.

Open questions, as answered by the shipped code (override any by saying so):

1. Usage percent: tokens only, plus an operator-set `window_tokens` for a percent ([ADR 0033](ADR.md#0033-config-editing-effective-view-and-usage-collector)).
2. Claude statusline hook as a usage source: not used; transcripts only.
3. Usage default: off.
4. `config set` and comments: `set` rewrites the file; `config edit` keeps comments ([ADR 0033](ADR.md#0033-config-editing-effective-view-and-usage-collector)).
5. Stamp key in Gemini and Cursor agent front matter: shipped as `acp_version`; unverified against real CLIs (see Verification gaps).
6. Update check: shipped as an explicit `acp update --check`, no background check, no config key ([ADR 0028](ADR.md#0028-opt-in-self-update-with-checksum-verification)).
7. Cost in currency: not included; tokens and percent only.

## Auto update

Done ([ADR 0028](ADR.md#0028-opt-in-self-update-with-checksum-verification)): `acp update [--check] [--force] [--json]` verifies SHA-256 against `checksums.txt`, keeps `.acp.prev`, refuses while workers are live without `--force`, and `acp doctor` reports a newer cached release. Open: a real release has never been installed through it (needs the first tag), and `update` writes the check cache under `--check` by design.

## Waiting on the owner

The repository exists and a ruleset is active (checked 2026-12-16). Confirm `scripts/apply-settings.sh` was run too; the first tag-driven release has not run.

1. Open pull requests from branches; `make ship` verifies and pushes the branch. A new commit discards the approval and the bot approves again once `ci-ok` passes.
2. Tag `v0.4.0` after the pull request merges to cut the release.

- [ ] **Run `acp setup -g` on your own machine.** It is the owner's step; agents never run it against the real home.

## Verification gaps

- [ ] **Antigravity (`agy`) host.** Verified read-only with a scratch HOME: `agy agents` lists markdown agents with `name` and `description` front matter from `~/.gemini/agents` (and `~/.gemini/antigravity-cli/agents`), not from `~/.claude/agents`, `~/.cursor/agents` or `~/.config/agy`. So the existing Gemini host already installs agents that agy reads, and gemini stays. Not verified: where agy reads skills (`~/.agents/skills` is unconfirmed), the hooks file schema and subagent hook events (agy loads `hooks.json` files from `~/.gemini/` and `~/.gemini/config/`, but the format is undocumented here), and the CLI flags for launch. Verify with a real agy session before adding an `agy` host or hook entries.
- [x] First tag-driven release: v0.4.0 was published by the release workflow (GoReleaser and attestation), and the CI bot approval runs on every pull request. From 0.5.0 a merge with a new CHANGELOG version creates the tag (ADR 0041).
- [ ] Darwin binaries are cross-compiled and format-checked only; CI never runs them natively. A native macOS test run is the owner's step.
- [ ] Nobody has used the dashboard in a real macOS terminal. The macOS amd64 binary is cross-compiled and format-checked only.
- [ ] Launch a real `claude` worker through `acp launch` end to end (the flag canary passes against claude 2.1.347; no full launch has been run).
- [ ] Install from the published release on a clean machine (needs the repo readable without login).
- [ ] Gemini, Cursor and Codex: agent, skill and hook file formats follow vendor docs (see docs/HLD.md, hosts and roles) and are tested for validity and rollback only; none of those CLIs is installed here. Gemini launch flags (`--approval-mode`, `--prompt-interactive`) are provisional too.
- [ ] Gemini has no documented subagent hook, so ACP records no native subagent events for it. Codex agent files cannot enforce read-only; Cursor's hook timeout unit and `cursor-agent` hook parity are unconfirmed.
- [ ] Cursor already has `cursor-*.md` agent files under `~/.cursor/agents` on this machine (not written by this ACP); check for name clashes before the real-home `make setup`.
- [ ] Foreign-capacity process scan is covered by unit tests with fake process tables only; it has not been exercised against real Claude or Gemini sessions or on macOS.

## Blocked on tools that are not available here

- [ ] **Codex bridge** (needs a Codex CLI to verify flags and whether its sandbox lets `acp` write the ledger; Codex works today through a configured `command`).
- [ ] **cmux adapter** (wait for a proven adapter; there is no cmux here).

## Accepted limits (revisit if they bite)

- `fake.Replace` is exported because scheduler and session tests in other packages need it; `fake` is a test double.
- `make setup DRY_RUN=1` builds offline; a module missing from the local cache fails it by design.

- External agent identity is heuristic ([ADR 0015](ADR.md#0015-identity-from-process-evidence-roles)).
- Brief text shows in the vendor CLI's process list while a worker runs ([ADR 0016](ADR.md#0016-provider-adapters-build-argv-safely)).
- Foreign capacity matches the `claude`, `gemini` and `codex` executables by name, so a renamed wrapper or a generic-command provider is not counted.

## Small cleanups

- [ ] Coverage is 77% or more in every package with logic (see the per-package item under "0.5 review"); `internal/app` is at 85.9% from its own unit tests, and the interactive `cmdTUI` loop needs a real terminal.

## CLI review

Done in 0.3.0: grouped top-level help with descriptions and aliases, per-command help blocks for every command (`-h` and `help X`, exit 0), unknown commands point to `acp help`, and `hook` is documented. Still open, from reviewing `internal/cli` against [ADR 0025](ADR.md#0025-cli-registry-and-in-process-tests):

- [x] `parse()` stops reordering at `--` and treats negative numeric positionals as values when no matching flag exists.
- [x] `quota` defaults to `status`, lists flags on `acp quota -h`, uses separate flag sets for `record` and `status`, and rejects extra positional args on `status`.
- [x] `tui`, `doctor`, `tick`, `state`, `setup`, `version`, `graph`, `completion`, and `update` reject extra positional arguments with exit 2.
- [x] `role` prints `rework` in orchestrator capabilities; `state` supports human output without `--json`.
- [x] `report`, `close` and `rework` document `$ACP_TICKET` default in `help.go`.

## Done in 0.2.0

Hook payloads are fuzzed, `SetClock` removed; Python removed and guarded by `scripts/no-python.sh`; CI and releases build with GoReleaser (official actions, Go module and build caching); all code comments removed from scripts, Makefile and workflows (Go already enforced by archtest); agents, skill and hooks for Claude, Gemini, Cursor and Codex with operator-added roles; foreign capacity; retention; hooks call the installed binary with an upgrade test; tmux lookup outside a minimal `PATH`; brief sweep by directory (the race does not exist, transactions are `BEGIN IMMEDIATE`); fail-closed orchestrator enrollment; rework owner guard; path-filtered CI with two jobs; LICENSE and CODEOWNERS.
