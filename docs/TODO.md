# TODO

What is left, by who can unblock it. Updated 2026-12-16. Finished work is in [CHANGELOG.md](../CHANGELOG.md); decisions are in [ADR.md](ADR.md); structure is in [HLD.md](HLD.md). 0.3.0 is the first release of the clean history; this file lists what is done in it and what remains.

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

## Handoff

For the next agent or person (Gemini, Claude or a human). Read [AGENTS.md](../AGENTS.md) first; it is the source of truth for rules.

State: the tree is complete and verified but not yet published. The previous repository still has the old history, which contains a personal email address and AI trailers; it is replaced by one clean commit. The bootstrap order is in "Waiting on the owner" below. Do not push to the old repository.

Do next, in this order:

1. Owner turns on GitHub "Keep my email addresses private" and "Block command line pushes that expose my email", then deletes the old repository (agents cannot: the token has no delete scope).
2. Create the empty public repository, push the single clean commit with the noreply identity (`42277796+0xStackRover@users.noreply.github.com`) and no `Co-Authored-By` trailer, run `scripts/apply-settings.sh --yes`, then `scripts/apply-ruleset.sh --yes`. Merge with `gh pr merge N --squash --delete-branch --author-email <noreply address>` so no personal address enters the history.
3. Confirm the first CI run is green, tag `v0.3.0`, watch the first tag-driven release (GoReleaser, attestation, `install.sh` and `uninstall.sh` assets), then run the install command and `acp version`.
4. Open pull requests for the items under Remaining, one concern per PR.

Gotchas:

- `TestFullFlowWithGenericProvider` (`cmd/acp`) failed once under load and then passed 15 repeats under `-race`; the cause is not found. If it fails in CI, fix the timing in the test, do not retry blindly.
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

Open, found in the review and not fixed here (each small):

- [ ] `config set` drops YAML comments (ADR 0033 records it). A node-level edit would keep them.
- [ ] `config edit` and `roles edit` discard the operator's edit when validation fails; reopen the editor with the error instead.
- [ ] `update` accepts any `ACP_UPDATE_*_URL`, including plain http. Require https except for loopback.
- [ ] Gemini usage reads whole files with no size cap, and a Claude line over 4 MiB stops that file's scan silently.
- [ ] `doctor` and the dashboard build the install `Layout` in two places; one helper.
- [ ] `AssetHookSet` returns nil on a bad embed, which would install no hooks; the test guards it today, an init-time failure would be safer.
- [ ] Usage readings do not feed quota severity. Decide whether they should.

## Remaining

Scope decision: [ADR 0023](ADR.md#0023-acp-03-scope) (accepted in a reduced form). Sizes S, M, L.

- [x] TUI color coding, stage meter and elapsed time: one meaning per color across panes (state table and severity bands), a `[##---] running` meter with the state word kept, an Agents summary line, elapsed time per ticket and started and updated times in the detail pane, a color legend in the `?` help. The view must not read the clock.
- [x] Verify `uninstall.sh` against a real install on a scratch home, not only the fake `acp` used in its tests.

- [x] Graph, config commands, usage and versions (items C, D, E, F, G below).
- [~] Rules rollout ([ADR 0024](ADR.md#0024-go-structure-and-naming)): `configs/default.yml` + `configs/embed.go` and `internal/constants`, `types`, `utils` scaffold plus new 0.4 packages (`buildinfo`, `usage`, `graph`, `update`) added; stepwise migration of remaining legacy packages still pending.
- [ ] CLI registry and test strategy ([ADR 0025](ADR.md#0025-cli-registry-and-in-process-tests)): the help table exists; the registry that also drives dispatch, role and app mode, and completion does not. Owner decision pending on replacing e2e and PTY tests.
- [x] Hooks as assets: hook definitions live in embedded `internal/install/assets/hooks.json` loaded via `AssetHookSet`.
- [x] Skills and agents metadata: `acp_version` stamp in installed skill/agent files and `manifest.json`, plus optional `version` and `tags` in role frontmatter.
- [x] TUI graph view: dependency graph (`g`) and read-only config (`c`) views in the dashboard.
- [ ] Unattended agy through `acp launch` (five attempts failed). Findings: under `acp launch` agy was denied ReadFile even with read_file rules (the worker needed `printenv` to see `ACP_BRIEF_FILE`); a failed launch still shows the ticket as Running; the generic adapter has no per-provider environment; `acp launch -h` was broken (fixed in 0.3.0). Needs a verified agy adapter before it can run unattended.

| Item | Ticket | What | Size | After |
|---|---|---|---|---|
| prep | T0 | Dispatch stubs for `graph`, `config`, `roles`; empty snapshot fields `Routes`, `Installed`, `Usage`, `Versions` | S | none |
| F | T1, T2 | `buildinfo`, `version --json`, host CLI versions, doctor, header; then the install stamp (`acp_version` in installed files) | M | T0; T1 |
| D | T3, T4 | `acp config` (path, show, validate, edit, init, set) and `acp roles` (list, add, edit, path); read-only Config view | L | T0 |
| E | T5 | Claude and Gemini usage, opt-in collector feeding severity | L | T0, T3 |
| C | T6, T7 | `acp graph` (text, `--mermaid`, `--dot`, `--json`, `--layers`) and the dashboard Graph and Config views | L | T1, T5, T3 |
| G | T8 | Human `acp state`, doctor and rollback hints, completion | S to M | T7 |

Milestones: rc1 prep, T1, T3, T4; rc2 T2 and T5 (Gemini collector present but unverified, needs a real Claude fixture); final T6, T7 (gate: `/ponytail-review` clean in Must and Should, PTY captures reviewed). Later: `tick --watch`, ticket history command, cost estimates, update-check polish. Config schema changes (`usage`, `update`) change `Generation()`: regenerate goldens once per ticket after confirming the diff is only the generation line, in the order T3 then T5.

Open questions for the owner:

1. Usage percent needs a limit the vendor files do not give: accept an operator-set `window_tokens` (tokens only otherwise), or is there a plan-limit source?
2. Is the Claude statusline hook an acceptable extra usage source (one line added to the user's Claude settings by setup), or transcripts only?
3. Should usage default to off (proposed) or on for Claude, since it only reads local files?
4. `config set` and comments: preserve YAML comments with a node-level edit (more code) or document that `set` rewrites the file?
5. The stamp key in agent front matter for Gemini and Cursor is unverified: block on a real CLI test, or ship hash-based detection first?
6. Is an update check wanted at all, given "no network"? If yes, which URL (GitHub releases API)?
7. Cost in currency needs a price table that goes stale: include it, or tokens and percent only?

## Auto update

Done ([ADR 0028](ADR.md#0028-opt-in-self-update-with-checksum-verification)): `acp update [--check] [--force] [--json]` verifies SHA-256 against `checksums.txt`, keeps `.acp.prev`, refuses while workers are live without `--force`, and `acp doctor` reports a newer cached release. Open: a real release has never been installed through it (needs the first tag), and `update` writes the check cache under `--check` by design.

## Waiting on the owner

The new repository is bootstrapped once, in this order. None of these scripts has been run.

1. Create the empty repository on GitHub (public, so standard runners and attestations are free) and push the first commit to `master`. Pushing the very first commit is the only direct push to `master`.
2. Run `scripts/apply-settings.sh --yes`: squash merge only, delete branch on merge, Actions allowed, read-only workflow token, Actions may approve pull requests, Dependabot security updates.
3. Run `scripts/apply-ruleset.sh --yes`: pull request required, `ci-ok` required, one approval from the bot, stale approvals dismissed on push, last push approved, linear history, no force push or deletion, no bypass.
4. Open pull requests from branches from then on; `make ship` verifies and pushes the branch. A new commit discards the approval and the bot approves again once `ci-ok` passes.
5. Tag `v0.3.0` to cut the first release.

- [ ] **Run `acp setup -g` on your own machine.** It is the owner's step; agents never run it against the real home.

## Verification gaps

- [ ] **Antigravity (`agy`) host.** Verified read-only with a scratch HOME: `agy agents` lists markdown agents with `name` and `description` front matter from `~/.gemini/agents` (and `~/.gemini/antigravity-cli/agents`), not from `~/.claude/agents`, `~/.cursor/agents` or `~/.config/agy`. So the existing Gemini host already installs agents that agy reads, and gemini stays. Not verified: where agy reads skills (`~/.agents/skills` is unconfirmed), the hooks file schema and subagent hook events (agy loads `hooks.json` files from `~/.gemini/` and `~/.gemini/config/`, but the format is undocumented here), and the CLI flags for launch. Verify with a real agy session before adding an `agy` host or hook entries.
- [ ] First tag-driven release: the release workflow (GoReleaser, attestation step) and the CI bot approval have not run on the new repository yet.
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

- [ ] Coverage is 77% or more in every package with logic; `internal/app` is covered only through `cli` and `cmd/acp`, and the interactive `cmdTUI` loop needs a real terminal.

## CLI review

Done in 0.3.0: grouped top-level help with descriptions and aliases, per-command help blocks for every command (`-h` and `help X`, exit 0), unknown commands point to `acp help`, and `hook` is documented. Still open, from reviewing `internal/cli` against [ADR 0025](ADR.md#0025-cli-registry-and-in-process-tests):

- [x] `parse()` stops reordering at `--` and treats negative numeric positionals as values when no matching flag exists.
- [x] `quota` defaults to `status`, lists flags on `acp quota -h`, uses separate flag sets for `record` and `status`, and rejects extra positional args on `status`.
- [x] `tui`, `doctor`, `tick`, `state`, `setup`, `version`, `graph`, `completion`, and `update` reject extra positional arguments with exit 2.
- [x] `role` prints `rework` in orchestrator capabilities; `state` supports human output without `--json`.
- [x] `report`, `close` and `rework` document `$ACP_TICKET` default in `help.go`.

## Done in 0.2.0

Hook payloads are fuzzed, `SetClock` removed; Python removed and guarded by `scripts/no-python.sh`; CI and releases build with GoReleaser (official actions, Go module and build caching); all code comments removed from scripts, Makefile and workflows (Go already enforced by archtest); agents, skill and hooks for Claude, Gemini, Cursor and Codex with operator-added roles; foreign capacity; retention; hooks call the installed binary with an upgrade test; tmux lookup outside a minimal `PATH`; brief sweep by directory (the race does not exist, transactions are `BEGIN IMMEDIATE`); fail-closed orchestrator enrollment; rework owner guard; path-filtered CI with two jobs; LICENSE and CODEOWNERS.
