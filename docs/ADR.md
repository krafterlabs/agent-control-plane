# Architecture decision records

Five decisions hold every design choice. Each says what is true today, why, what it costs, and how it got there. To change one, edit its **Decision** and **Limits** and add one dated line to its **History**. Do not add a sixth decision unless the owner asks. The old numbers 0001 to 0082 are in the [table at the end](#old-numbers).

| Decision | Covers |
|---|---|
| [ADR-1 Product and code](#adr-1-product-and-code) | Language, layout, conventions, configuration, CLI, tests |
| [ADR-2 Work model and safety](#adr-2-work-model-and-safety) | Ledger, scheduling, identity, roles, providers, quota, messages |
| [ADR-3 Install, setup and update](#adr-3-install-setup-and-update) | Installer, hooks, plugins, update, uninstall |
| [ADR-4 Dashboards](#adr-4-dashboards) | Web console |
| [ADR-5 Delivery](#adr-5-delivery) | Repository, CI, coverage, releases |

## ADR-1 Product and code

Status: Accepted. Two parts are still in progress: the package migration and the CLI registry.

### Decision

**Product**
- ACP is one Go binary and Go only. The only command is `acp`; environment variables are `ACP_*`.
- Nothing in the repository or its tests runs Python (`scripts/no-python.sh` guards this).
- Everything ACP owns is in `~/.acp` (`$ACP_HOME` when set, made absolute), flat: `config.yml`, `roles/`, `acp.db` (with `-wal` and `-shm`), `briefs/`, `install/go/`, `update-check.json`. `XDG_*` moves nothing. A scratch setup home (`--home`, `ACP_INSTALL_HOME`) keeps state in `<home>/.acp/install/go`, or in an existing `<home>/.local/state/acp/install/go`. The `acp` binary and the files setup writes into other tools' folders stay where they are.
- A relative `XDG_CONFIG_HOME` or `XDG_STATE_HOME` is ignored, as the XDG specification requires.

**Migration from the old folders** (`~/.config/acp`, `~/.local/state/acp`, or the same under an absolute `XDG_*`)
- Tried only at the start of commands that change ACP data: `role`, `launch` without `--preview`, `report`, `close`, `send`, `rework`, `tick`, `config init|set|edit`, `roles add|edit`, `quota record`, and `setup` without `--home`, `--plan` or `--dry-run`. Never by `hook` or read-only commands, which keep using the old folders until then.
- Runs only when `~/.acp` is absent and an old folder exists, and never under `ACP_HOME` or `ACP_INSTALL_HOME`. A symlinked old folder is resolved and its target copied.
- Copies into a `~/.acp-migrate-*` sibling: the ledger first (`acp.db` and `-wal`, re-copied until size and mtime hold still, never opened in place; `-shm` is rebuilt), checked with `PRAGMA quick_check`. It refuses while any ticket holds capacity (`task.State.HoldsCapacity`: reserved, running, reported, uncertain, blocked). Then the config and state trees, with modes kept; symlinks are recreated, and a relative target that leaves its tree becomes the absolute path it named.
- A byte comparison follows, including what every link resolves to. If the old ledger changed meanwhile the copy is dropped; otherwise one `rename` makes it `~/.acp`. A lost race removes its own copy and uses the winner's. Any failure removes the copy, prints the reason on stderr and carries on with the old folders. Old folders are never changed or deleted.

**Layers and conventions**
- Foundation (`internal/constants`, `internal/types`, `internal/utils`, one file per domain, importing only downward), backend, front ends and composition (`internal/app`). Import directions and layout are in [AGENTS.md](../AGENTS.md) and [HLD.md](HLD.md).
- Every `const`, lookup table and sentinel error is SCREAMING_SNAKE_CASE in `constants`; env names, config keys and hook events are literals only there. Plain-data types and interfaces are in `types`, except service types with unexported state. The default config is `configs/default.yml`, embedded by `configs/embed.go`.
- Exported declarations come first. No comments in Go files. Interfaces only at seams with a current consumer. Files split by job, not line count; soft ceilings (400 lines, 60 lines per function) are only reported by `TestSizeReport`. Every file with functions has a sibling test.
- Color comes from one state-label table, and `NO_COLOR` removes all of it.
- `internal/archtest` enforces this. Import directions and the literal rule apply everywhere; layout rules apply to the foundation packages and to packages with a `.migrated` file, so the build stays green while packages move one at a time, in dependency order, ending with removal of the aliases and markers. Migrated: `buildinfo`, `graph`, `update`, `usage`, `dashserver`, `web`. A move is: add alias, switch importers, delete alias.
- Residual service types: `dashserver.execRunner`, `dashserver.streamProc` and `dashserver.watchHub` (one shared `acp watch` for every dashboard tab). A migrated package that keeps one lists it here and in `RESIDUAL_SERVICE_TYPES` in `internal/archtest`.
- Name collisions take a domain prefix (`Graph*`, `Update*`, `Usage*`, `BuildInfo`). `cli.Exit*` alias `constants.EXIT_*`, so there is one table of exit codes.
- One `utils.WriteFileAtomic` (temp file in the same folder, write, chmod, fsync, rename, fsync the folder; EINVAL or ENOTSUP from a folder fsync is not an error) is used by `config`, `install` and `update`. Install state folders are 0700.

**Configuration**
- `config.yml` is read with Viper (`KeyDelimiter("::")`, so keys like `gpt-5.1` keep their dots). Defaults load first and the user file merges on top: named maps merge field by field at any depth, lists replace.
- Decoding is strict (`UnmarshalExact`, no weak typing, unknown and mixed-case keys rejected). `AutomaticEnv` is never used, so `ACP_TICKET` and friends cannot become config. One user-editable file holds the routing and complexity rules.
- `acp config set KEY VALUE` rewrites the file from the parsed map, validated before an atomic 0600 write. A key path splits on `.`, or on `::` when it has one (`models::gpt-5.1`). `acp config show --effective` prints the merged ruleset with real key names (`Ruleset.EffectiveYAML`) and round-trips through `Parse`.

**Wiring, CLI and graph**
- google/wire builds the component graph in `internal/app`; mocks come from `go.uber.org/mock`. Both are pinned `go tool` directives; `make generate` runs them and `make check-generated` fails on stale output.
- The CLI uses stdlib `flag`, no cobra or kong. One table in `internal/cli` (name, group, arguments, description, usage, example) renders the grouped help, `acp help COMMAND`, `acp COMMAND -h` and the top-level names for completion. Flags and defaults come from each command's own flag set. Help goes to stdout with exit 0, usage errors to stderr with exit 2, and an unknown command points to `acp help`. `acp view` is gone.
- Planned: the same table also holds aliases, required role, app mode, flag binder and handler; one boot path opens the app, resolves the caller and enforces the role; exit codes (0, 1, 2, 3) become typed errors.
- `graph.Build` is the only place that computes dependency layers. The dashboard receives `Ticket.Layer` in its snapshot. `Build` strips control characters from names, roles and providers with `utils.Safe`, so text, layers, Mermaid, DOT and JSON carry no escapes. DOT escapes backslash and quote once.

**Tests**
- All test data is in the root `testdata/`, at the path of the package that uses it, reached through a `TESTDATA` constant; `-update` writes goldens there. `TestTestDataLivesInTheRootFolder` and `TestTestDataFoldersMirrorAPackage` enforce it. Tests stay beside the file they test.
- New behavior gets unit tests; no new end-to-end tests. The existing `cmd/acp/e2e_test.go` and `pty_test.go` stay.

### Why

- One static binary is easy to install and roll back, and one language keeps one toolchain.
- The owner wants every ACP file in one folder.
- A rule that no test checks is not kept: `AGENTS.md` once named seven checks that did not exist.
- Strict config that ignores the environment means a worker's environment cannot change routing.
- stdlib `flag` covers the flat commands offline, with no layer that has no user.
- One layering function means the text, Mermaid, DOT, JSON and dashboard graphs cannot disagree.

### Limits and accepted risks

- Imports are longer, and staticcheck ST1012 would flag `ERR_*`; `AGENTS.md` wins.
- The other packages are unmigrated on purpose; 40 legacy files without a sibling test were the backlog at 0.5, not failures.
- Generated files are committed and must be regenerated after changing a provider or a mocked interface. Viper, wire and mockgen work offline only once in the module cache.
- A command without a help table entry fails a test. The table does not drive dispatch yet, and completion offers no flags. The owner's decision on replacing the end-to-end and PTY tests with in-process tests (plus one smoke check of the built binary) is pending; deleting them would drop real-binary, escape-handling and timing coverage. Real tmux stays covered in `internal/terminal/tmux`.
- `config set` drops YAML comments and sorts keys; `config edit` keeps them.
- Real tmux, process ancestry and the built binary are not exercised for new features. Each test reaches `testdata` by a relative path that must change if a package moves.
- An `ACP_HOME` with the old `config/` and `state/` split is not migrated; move its contents up one level by hand. `uninstall.sh` ignores a relative `XDG_*` and still refuses a relative `ACP_HOME`.
- After a migration, a process still on the old paths (an open dashboard, `launch --wait`, an older `acp`, or a short `hook`, `status` or `report` racing the rename) writes to the old ledger, and those writes are not carried over. Closing every ticket first keeps this window to hooks and read-only commands. A refused move is retried, with a fresh ledger copy, by every command until the live tickets end.

### History

- 0001 (2026-12-13): Python core behind a `BackendAdapter` (herdr, tmux, fake); superseded by 0022.
- 0002 (2026-12-14): the tool is `acp`; the `fleet` alias and its module are dropped.
- 0009 (2026-12-14): `acp view` removed, help built from one schema; continued in 0031.
- 0010 (2026-12-14): one user-editable rules file; delivered as `config.yml` by 0020.
- 0012: one Go binary with a Bubble Tea v2 dashboard; its cutover gate superseded by 0022.
- 0020: Viper, wire, mockgen and the conventions.
- 0022 (2026-12-15): Go only; Python, Textual and every compatibility path removed.
- 0023 (2026-12-15): the 0.3.0 scope (dashboard columns, arrow keys, `version --json`, `config` and `roles`, usage collector, graph); delivered. Out of scope then: cost in currency (reversed by 0055), a daemon, default network calls (narrowed by 0047), Windows, graph editing, a writable Config view.
- 0024 (2026-12-15): foundation packages and naming; stepwise, still in progress.
- 0025 (2026-12-15): CLI registry and in-process tests; accepted in reduced form, partly built by 0031.
- 0031 (2026-12-15): help from one table.
- 0033 (2026-12-16): config editing and the effective view (usage collector: ADR-2).
- 0034 (2026-12-16): one layering function.
- 0035 (2026-12-15): the missing `archtest` checks written; four packages migrated (other parts: ADR-2, ADR-3, ADR-5).
- 0037 (2026-12-16): test data in the root `testdata/`; no new end-to-end tests.
- 0044 (2026-12-16): everything in `~/.acp`, replacing the XDG folders.

## ADR-2 Work model and safety

Status: Accepted. Cost per ticket is built for Claude workers.

### Decision

**Ledger**
- One SQLite ledger through `modernc.org/sqlite` (pure Go): WAL, `busy_timeout` 10 s, all writes in `BEGIN IMMEDIATE` transactions, compare-and-set state moves, and reservation, attempt ID and lease written in one transaction that never spans a subprocess. Schema version is in `user_version`; a newer database than the binary is refused. The file and `-wal`/`-shm` are mode 0600.
- The DSN is built with `net/url` from the absolute path, so a path with `?`, `#` or `%` works. Indexes on `events(ticket, ts)` and `deps(on_id)` keep the dashboard snapshot and retention off full scans. Native subagent events are kept 7 days; tickets and the event journal are the audit trail; `retention_days` sets retention.

**Scheduling**
- No daemon. `launch` and `close` reconcile and then run admission; `acp tick` does the same alone.
- Admission order: effective priority (prerequisites inherit the highest consumer priority), arrival, ticket ID. An ineligible ticket never blocks a runnable one.
- Launch is reserve (transaction), spawn (none), record. A launch with unknown outcome is Uncertain and keeps its reservation until absence is proven. A Running ticket whose terminal vanished becomes Blocked, never requeued. Reconcile reads the Running tickets and attempts before the terminal inventory, and blocks only one that was already Running with the same attempt.
- Preview and admission share one route calculation.
- `acp rework` (orchestrator and owner) bumps the ticket generation and requeues only Closed, Failed or Stale tickets; a Reported ticket is still live and must be closed first.
- `acp launch --wait [--timeout D]` (default 30m) polls each second until Reported, Closed, Failed, Dropped, Blocked or Stale, then prints the last report. Exit 0 for Reported or Closed, 1 for the others and a timeout, 3 while still queued. It also ends, with exit 1 and the worker's screen, when the worker waits for input: at once on a newer hook reading, after three polls on a screen guess. The worker keeps running after a timeout.

**Identity and roles**
- A caller is resolved by walking ancestor processes and matching pid plus kernel start time to an enrolled session. Claimed names and environment variables are never trusted. Managed workers are identified by pane birth and attempt ID; external sessions bind to the first non-`sh -c` ancestor (a heuristic).
- Each attempt stores a terminal identity (pane, birth, attempt) that every terminal action re-verifies and refuses on mismatch. A session closes only its own children.
- Launch and close need the orchestrator role, close also needs ownership. A managed worker cannot enroll as orchestrator. Roles are `orchestrator` and `worker` (`driver` is an accepted alias and reads as `worker`).
- A worker that enrolls before its launch is recorded gets the ticket's `run-<ticket>` session, found by the attempt ID stored at reservation (`task.SessionID`, `constants.SESSION_RUN_PREFIX`).
- `acp role worker` from an external agent already enrolled as orchestrator is refused; to change the role, restart the agent.

**What a worker may not do**
- `config set|init|edit`, `roles add|edit`, `setup` (except `--plan` and `--rollback --dry-run`), `update` (except `--check`), installing shell completion and `dashboard --stop` refuse a managed worker: a process at or under a pane of the terminal inventory, or one with `ACP_TICKET` set. An unreadable inventory or ancestor refuses. A missing `tmux` means there are no workers. If the pane list cannot be read, refusal applies only when the caller descends from a `tmux` process, so a broken `tmux` never blocks rollback or uninstall.
- Write scopes are compared as paths anchored at the ticket's working directory, which `launch` records as absolute. When only one side can be anchored they overlap. An unbounded scope overlaps every writer. Leases release only when the owner accepts the result. `review_required` (roles, default none) makes accept wait for a passing review of the current attempt by a second, read-only ticket.
- `launch --worktree` gives a ticket a git worktree and branch under `~/.acp/worktrees/`, so writers of the same files run side by side. ACP never merges or deletes one.
- A Claude worker's session id is its ticket id, so a rework resumes it when the transcript exists. A Codex worker chooses its own id, so ACP records it from the session-start hook and resumes it while its rollout file exists. Gemini starts fresh. Every provider gets the reason it was sent back in the brief.

**Providers, briefs and argv**
- Argv is an array, never a shell string. The only task text in argv is a fixed pointer after `--`. The brief is written to `<state>/briefs/<ticket>.md` (file 0600, folder 0700) and passed as `ACP_BRIEF_FILE`. Briefs are limited to 32 KB and names to 200 bytes; they travel in a file because tmux rejects commands over about 16 KB.
- Claude workers get one allow rule for their brief, `Read(//<absolute path>)`, plus `Bash(acp role *)`, `acp report`, `acp status`, `acp help` and `acp doctor`. The brief rule is omitted when the path is not absolute and clean, is not valid UTF-8, or has whitespace, a control character or one of ``,()*?[]{}\``.
- `read_only` launches in `default` mode with `--disallowedTools Edit Write NotebookEdit` (listed in `RequiredFlags`); `scoped_write` uses acceptEdits.
- Profiles with an unresolved `model_ref` or no launcher are skipped with a reason. `acp doctor` runs a flag canary against each enabled provider CLI. Codex has a built-in launcher: `codex --no-daemon` with a `read-only` or `workspace-write` sandbox and on-request approval; the model is Codex's own default unless a profile names one. Without `--no-daemon` commands would run under Codex's shared background server, outside the pane ACP identifies the worker by. Every default route ends on Codex. A profile with a built-in launcher is skipped when its CLI (`claude`, `gemini` or `codex`) is not installed. Setup adds `~/.codex/rules/acp.rules`, which lets `acp role`, `report`, `status`, `help` and `doctor` run outside that sandbox. Cursor and agy run through a configured `command`.
- The host contract is `internal/terminal/terminaltest.Contract` (a launched terminal is in the inventory with its birth, sent text appears in a read, a forged birth gets `ErrIdentity`, a killed one gets `ErrGone`); the fake and tmux hosts pass it, and any new backend must.
- Consent from `launch --allow` is stored with the ticket and its schedule, so admission honours it.

**Agent roles**
- A role file may list `tools` from a fixed allowlist; a `read` role cannot list `Edit` or `Write`. Omitted, the tools are as before, except Claude's read-only shell is plain `Bash` (`Bash(acp *)` is not a documented form in a tool list). Gemini keeps `run_shell_command(acp)` for read roles.
- The six built-in roles have the sections Use when, Steps, Must not, Report and Done when, in at most 40 lines. Tests check this.

**Names**
- A ticket ID is a UUIDv7 and is internal. The handle is the name: `--name` becomes a lower-case slug (`Fix Bug!` is `fix-bug`), repeats get `-2`, `-3`, and no name uses the role. `status`, `report`, `close`, `rework`, `send` and `launch --after` resolve an exact ID first, then a name, preferring the only live one. `--json` and `ACP_TICKET` keep the ID.

**Untrusted text**
- Every string from a ticket, report or terminal is stripped of escape sequences and control characters on ingestion; single-line fields lose newlines. Unreadable data shows as Unknown with its source; a failed refresh keeps the last good snapshot marked STALE.

**Activity state**
- Live tickets (Running, Reported, Uncertain) are `working`, `idle`, `waiting_input` or `unknown`, shown in `acp state` (`activity`: `state`, `source`, `heuristic`, `since`) and the web console (`~` marks a heuristic).
- The source is the provider's hook events. Setup installs Claude `UserPromptSubmit` (working), `Stop` (idle), `PermissionRequest` (waiting_input) and `PostToolUse` (clears waiting_input); `acp hook claude` records the latest reading in the `activity` table. Hooks end in `|| true` because exit 2 blocks Claude. The hook gives up after 2 seconds and attributes a worker's event only when the caller resolves to the ticket's `run-` session with the current attempt. A session with no ticket is recorded in `agent_activity` by its process: state, time, folder name and tool name only, kept 24 hours.
- With no hook reading, and only for Claude, ACP reads the pane (`Host.Read`: screen plus 40 lines, at most 16 panes, cleaned, capped at 8 KB, never stored or logged). The guess is labelled `heuristic` and can only be `waiting_input` (the `↑/↓ to navigate` footer and a `❯ 1.` choice, from Claude 2.1.348). Activity never moves a ticket's state or kills anything.

**Messages**
- `acp send [--json] TICKET MESSAGE` lets the owning orchestrator redirect a running worker: one line of printable UTF-8, no control or bidi-override characters, at most 4 KB, stored `pending` for the current attempt.
- `acp send`, `acp tick` and `launch --wait` each run a delivery pass: the oldest pending message per ticket, delivered only when `monitor.Delivery` allows it (the ticket is Running or Reported and the hook reading is `idle`); failed when the ticket ended or relaunched. Claiming (`pending` to `sending`) and marking the worker `working` happen in one transaction. Events are `message-queued`, `message-delivered`, `message-failed`. A failed send is never retried; one that failed before reaching the pane puts the worker back to `idle`.
- tmux delivery is a bracketed paste: `load-buffer` from stdin, `paste-buffer -p -d`, Enter after 200 ms. Text never reaches argv. It is prefixed `[acp message from your orchestrator] `.

**Quota and limits**
- One reading per provider and pool (`five_hour`, `seven_day`, `seven_day_sonnet`). A reading is stamped with the tool's time and expires at the window reset; missing or expired is Unknown, never guessed and never blocking. There is no manual input.
- Sources: Claude Code `cachedUsageUtilization` in `~/.claude.json` (or `$CLAUDE_CONFIG_DIR`), refreshed when older than 10 minutes by `claude -p /usage --output-format json --no-session-persistence` (no model call), whose output is parsed. Claude also: `quota/claude-statusline.json` in the ACP home, a copy of the status line's `rate_limits` (regular file, at most 64 KiB, under 10 minutes by modification time); the newer reading wins per window. Codex: `rate_limits` on the newest `token_count` event in `$CODEX_HOME/sessions/**/rollout-*.jsonl`, from the newest 14 day folders, older only when those have none. Antigravity (adapter `gemini`, off by default): `agy -p /quota --output-format json`. Grok (`quota_source: grok`): `grok usage --json` (`usedPercent`, `resetsAt`, `period: weekly`), stored in `seven_day`; partial or other periods are ignored. Cursor: none (`cursor-agent` has no usage command, checked 2026-12-18).
- `acp quota`, `tick`, `launch` and the dashboard refresh, at most once per 10 minutes across processes (a stamp in `~/.acp/quota`), with a 20 second timeout; a failure keeps the old reading.
- `providers.<name>.quota_ceiling_pct` holds against the highest of the `five_hour` and `seven_day` readings. `profiles.<name>.weekly_ceiling_pct` (0 means none; 70 by default on the four Claude profiles) skips a profile once the `seven_day` reading reaches it, with the reason `weekly quota N% at or above ceiling M%`. The Sonnet week holds only profiles whose model name contains `sonnet`, under their weekly and provider ceilings, and is left out of the provider's highest reading.
- `max_sessions` counts only the tickets ACP holds (reserved, running, reported, uncertain, blocked), not agents opened by hand.

**Routing**
- A role has a route per size band (`small`, `normal`, `complex`); a route is an ordered list of profiles (provider, model, effort, access). The first eligible profile wins, so a route is a fallback chain. A plain list covers all three bands. A role with no route of its own takes `default_read` when it only reads and `default` otherwise, so a role you add can launch at once without a read role getting write access. Orchestrators delegate build, fix, docs and research work with `acp launch`.

**Cost and usage**
- The usage collector (`usage.enabled`, default off) reads local Claude and Gemini transcripts only: lines in the last 24 hours (by line timestamp, else file time), a Claude message id counted once, tokens only unless `window_tokens` is set, then a percent. Recomputed at most once a minute (`USAGE_REFRESH`), shown in the Config view, not fed to quota severity.
- Cost per ticket (built for Claude): read what the tool wrote, never ask a model or the network. A Claude worker's session ID is its ticket ID, so ACP reads `~/.claude/projects/*/<ticket>.jsonl` and `<ticket>/subagents/*.jsonl` (`sessionId`, `message.model`, `message.usage`), each model priced on its own, and re-reads a session only when its files change (`cost-cache.json` in the ACP home). Subagent file layout not verified against a real account. Codex: rollout `token_count`, cost fields unchecked. Grok `usage SESSION_ID` prints tokens and model. A headless Grok run leaves only `~/.grok/sessions/<folder>/prompt_history.jsonl` (no tokens). Cursor, Gemini and Antigravity: unknown, never estimated from prompt length.
- Currency comes only from the operator's `pricing:` table (per million tokens for input, output, cache write, cache read); ACP ships no prices, and one unpriced model leaves the whole ticket unpriced. Display is one `COST` column: `--` unknown, tokens when unpriced, `~` before an API-price equivalent. `--json` carries `tokens` (`input`, `output`, `cache_write`, `cache_read`), `cost` (number or null) and `source` (`transcript` or `unknown`).

**State report and sleep**
- `acp state --json` has `running_agents` (live sessions with no ticket, the dashboard's "N agents running", built by `agentSessions`) and `power` (`on_battery`, `known`, `keep_awake`, `warn`, `detail`).
- `keep_awake: ask | yes | no` (default `ask`; `acp setup -g` on a terminal asks once, Enter means yes, never without a terminal or with `--json`). With `yes` a worker runs under `caffeinate -i --` (macOS) or `systemd-inhibit --what=idle:sleep --who=acp --no-ask-password --` (Linux). The inhibitor is the worker's parent, so nothing is tracked or left behind. On Linux a fixed `/bin/sh` script probes `idle:sleep`, then `idle`, each for at most 5 seconds, in the worker's own pane, and runs the worker unwrapped if both are refused; worker arguments are positional parameters. `acp doctor`, `launch` (one stderr hint on battery) and the web console report it.

### Why

- A ledger with compare-and-set moves lets short commands cooperate without a daemon.
- Process evidence cannot be forged by the agent being identified; a reused address or a name can.
- A worker that could write config could run any command at the next launch, because `providers.<name>.command` replaces the argv.
- Brief text in argv or the environment leaks to every process listing.
- Comparing scope strings missed one file written two ways and blocked unrelated repositories.
- A subagent runs inside its parent's process, so one following worker instructions turned the orchestrator into a worker.
- Counting every agent process kept tickets queued whenever terminal windows were open.
- A sleeping laptop pauses workers; polkit refused sleep blocks over SSH and prompted for a password, which killed workers.
- Messages wait for an idle turn so they never answer a dialog meant for a human and are never delivered twice.
- A worker does not need delegation text, an orchestrator does not need ticket text, and agents had more tools than their job needs.
- Ticket names are what every row shows; hex or UUID prefixes cannot be read or typed.

### Limits and accepted risks

- **Nothing runs between commands.** A crashed worker is noticed at the next launch, close or tick; unclosed finished tickets block later tickets on overlapping paths.
- **Identity is a heuristic.** An external agent that restarts must enroll again; two agents under one parent share an identity; identity tests pass only outside a sandbox. A worker that daemonizes under a session subreaper (such as `systemd --user`) could enroll it as orchestrator (unverified).
- **Role rules.** Managed sessions can still be re-enrolled from `orchestrator` to `worker`. A native subagent can do what its parent may. A subagent that enrolls first as `worker` does not stop the parent enrolling as orchestrator. An orchestrator cannot make itself a worker from the CLI.
- **The worker guard is not a sandbox.** It covers `acp` commands only. A worker with shell access can edit files, leave the process tree (`setsid`, double fork) or use another terminal server with `ACP_TICKET` cleared. A Claude read-only agent can run any shell command its permission mode allows. Orchestrator and researcher roles keep `access: write` without edit tools so Cursor and Codex do not treat them as read-only.
- **Scopes.** Paths are compared as text (symlinks unresolved). A worktree inside a repository still sits under it. Tickets recorded without a working directory block anchored scopes until closed.
- **Permissions.** A state path with an excluded character still gets a prompt for the brief. A ticket routed to an `orchestrator` role that skips `acp role worker` stops on `launch`, `close`, `send` and `watch`. Allow rules and flags follow vendor docs and were not verified on a live worker. Gemini flags are provisional.
- **Stopping a worker** waits for each pane's process group, with SIGKILL after 2 seconds. A subprocess that moved to its own group (`setsid`, shell job control) escapes and may keep writing after its scope is freed. So does one left behind by a pane that had already exited, or whose `acp close` was interrupted or failed: the next close finds no terminal and succeeds.
- **Briefs** sit in the ledger in plain text, secrets included. The brief file is removed at close but may linger after a failed launch.
- **Activity.** Only Claude reports hooks; others show `unknown`. Existing installs need `acp setup -g`. Hooks fire in every Claude session, costing one short process per turn and per tool call (about 8 ms). Not run with a logged-in Claude. `waiting_input` stays until a tool finishes or the next turn event (a denied or failed tool fires neither, so it waits for the turn to end; a second call of the same tool finishing clears it early); an interrupted turn stays `working` (`Interrupt`, v2.1.335+, and `StopFailure` are left out because an older Claude shows a dialog for an unknown hook event). A `claude` started inside a worker counts as the worker. A second `--wait` on an unanswered prompt runs to timeout. `--wait` prints evidence only for Reported or Closed, since report events carry no attempt.
- **Messages.** An idle worker waits until the orchestrator acts. A process killed mid-delivery leaves `sending` for good, not retried. The bracketed paste and 200 ms Enter are unverified with a logged-in Claude; a swallowed Enter shows only as `working`. Workers without turn hooks never receive messages.
- **Quota.** None of the formats is a documented interface; a change shows as a missing or old reading. `claude -p /usage` is human text. The Codex reader is tested on fixtures only; a session resumed from a folder older than 14 days is not seen. Status line age is the file's, so an idle session can make old figures look new; while it is fresh `/usage` is skipped. A model name without `sonnet` escapes the Sonnet week. `acp watch` quota events compare the overall week only. ACP makes no request itself and reads no credentials, but the tools it starts do.
- **Ceilings** are per model but compared against the provider's one weekly figure; a vendor cap on one model is not seen. No reading means no limit. Running work is not stopped; only new admissions are held (stop a worker with `acp stop`). `max_sessions` does not limit account-wide load.
- **Usage and cost.** Percent is only as good as `window_tokens`; vendor plan limits are not read; Gemini transcripts are unverified. The cost estimate trusts the operator's prices and the transcript format.
- **Names.** Old `T…` tickets keep their IDs and possibly empty or repeated names. Parsers of human output must use `--json`. `running_agents` is a new field, so `schema` stays 1; older versions need the script to count processes.
- **Keep awake.** Sleep only pauses tmux sessions (network calls may fail in the gap); shutdown or a dead battery ends them. `caffeinate -i` does not stop lid-close sleep on battery, and ACP never runs `sudo pmset`. Battery state comes from `pmset -g batt` or `/sys/class/power_supply`, else unknown. `state` and `doctor` probe the caller's session, not the worker's. Without `timeout` the probes fail and the worker runs unwrapped. Tested with a stand-in `systemd-inhibit`, not polkit across two logins.
- **Not built:** a herdr backend (herdr cannot be installed here and types a shell string, `pane run`, which the argv rule forbids), auto-relaunch, pane text as the source of ticket state, and pausing a running process.

### History

- 0006 (2026-12-13): delegate through `acp launch`; a guard hook once denied native subagents in orchestrator sessions.
- 0007 (2026-12-13): `acp handoff` replaces `/compact`; superseded by 0022, nothing replaces it.
- 0011 (2026-12-13): trust process evidence; rebuilt in Go by 0015.
- 0013: one SQLite ledger.
- 0014: command-driven scheduling.
- 0015: process-evidence identity and roles; amended by 0080.
- 0016: argv safety; amended by 0043 and 0076.
- 0018: untrusted text in the dashboard.
- 0019: quota readings and rework safety; manual recording superseded by 0047.
- 0033 (2026-12-16): usage collector.
- 0035 (2026-12-15): reconcile race and early worker enrollment fixed.
- 0036 (2026-12-16): activity state and blocking launch; 0.6.2 added ending on input.
- 0040 (2026-12-16): `acp send` and the terminal contract.
- 0043 (2026-12-16): Claude workers read their brief and can report; allow rules amended by 0076.
- 0047: quota read from each tool; amended by 0070, 0073, 0077.
- 0048: `max_sessions` counts only ACP workers.
- 0050, 0052: ID prefixes (0050) superseded by names and UUIDv7 (0052).
- 0053: `running_agents`.
- 0055 (2026-12-18): cost per agent, partly built.
- 2026-12-25: cost per ticket built for Claude; a cache keyed on file size and time replaces the once-a-minute read.
- 0056 (2026-12-18): weekly ceiling per model.
- 0069 (2026-12-21): keep awake; amended by 0074 and 0079.
- 0073 (2026-12-21): status line quota and the Sonnet week.
- 0074 (2026-12-21): sleep block only as far as allowed (cross-site rule: ADR-4).
- 0075 (2026-12-21): worker role and tool list per agent (skills: ADR-3).
- 0076 (2026-12-21): workers cannot change ACP; scopes follow the working directory.
- 0077 (2026-12-22): Codex reads the newest day folders first.
- 0078 (2026-12-22): workers cannot stop the dashboard.
- 0079 (2026-12-22): sleep block probed in the worker's pane.
- 0080 (2026-12-22): an orchestrator is not demoted.
- 2026-12-23: Codex got a built-in launcher and became the last candidate of every default route.
- 2026-12-23: `routes.default` and `routes.default_read`, the list form of a route and the `general` role were added, so every role can launch.
- 2026-12-23: the `orchestrator` job role was removed: it had no route, and the session role and `acp-orchestrator` skill already cover it.
- 2026-12-23: an agent you start yourself enrolls as orchestrator at session start (Claude Code `SessionStart` hook; `default_role: none` turns it off). It can then launch and close without `acp role`; so can its native subagents, which share its session.
- 2026-12-24: `default_role` defaults to `ask` (`acp setup -g` asks once). `acp launch --provider` pins a ticket to one provider; the ledger gains a column, so an older `acp` cannot open a ledger a newer one has opened.
- 2026-12-24: a profile is skipped when its built-in CLI is not installed; before, only Codex was checked.
- 2026-12-24: built-in roles are implementer, researcher, code-reviewer, arc-reviewer, ui-designer and general; `reviewer`, `designer`, `writer` and `explorer` removed.
- 2026-12-24: a role can be removed and restored (a `NAME.off` marker in the roles folder); nothing is deleted from the binary or the user's own files.
- 2026-12-25: Codex rework resumes the recorded session.
- 2026-12-26: activity is also recorded for sessions with no ticket, and a finished tool clears "asking".
- 2026-12-27: `--allow` consent is stored with the ticket.
- 2026-12-27: stopping a worker waits for its process group and kills it if it ignores the hangup.

## ADR-3 Install, setup and update

Status: Accepted.

### Decision

**Writing the real home**
- `acp setup -g` (`--global`) is the only way to write the real home: agents, ACP skills and hooks for every supported host. `--plan` previews, `--rollback` undoes. `--apply` without `-g` or `--home DIR` refuses; `-g` with `--home` is a usage error. `-g` honours `ACP_INSTALL_HOME`, so tests and `make setup DRY_RUN=1` write to a scratch folder. `make setup` builds and runs `acp setup -g`. Agents never run it against the real home unless the owner asks in the session.
- A live (`-g`) install writes Claude Code's files to an absolute `CLAUDE_CONFIG_DIR` when it is set; `--home` installs ignore it.

**Installer**
- State is in `<state>/install/go/` (manifest, generation backups, journal, lock). Plan never writes. Apply backs up, journals, writes atomically and updates the manifest; an interrupted apply is recovered from exact backups; a no-op does not bump the generation. One exclusive lock per state folder.
- Conflicts (unowned file, edited owned file, symlinked root, invalid JSON) stop before any write. Hooks merge into host settings by marker; rollback re-merges so others' edits survive, and refuses on drift.
- Setup and update are idempotent: owned files are compared by SHA-256; ACP finds its hooks by the program name `acp` followed by `hook` whatever the path, removes every copy (also from a shared group), writes one entry per event and keeps every other key and hook.
- The Setup screen reads installed files per host (`install.Layout.Apps`) and only reports, naming the command to run.
- Setup keeps no backup of an `acp` binary it already owns, so a rollback does not downgrade it: an older release cannot open a ledger a newer one upgraded.

**Skills and plugins**
- Two skills: `acp-worker` (do a ticket) and `acp-orchestrator` (delegate). Setup removes the `acp-driver` files it owns and empty folders.
- For the real home, after apply, ACP runs `claude plugin marketplace add krafterlabs/skills` and installs `acp` (the skills) and `krafterlabs-core` (the band above the prompt) with `claude plugin install NAME@krafterlabs` (argv arrays, 60 second timeout each). `--home` and `--plan` never run them (`--plan` prints `would run: ...`), `--no-marketplace` skips them, `--rollback` uninstalls, best effort.
- With the marketplace in use (real home, `claude` on `PATH`, not skipped), setup does not write its own skills for Claude and removes an old copy it wrote; an edited copy stays and is reported. If the `acp` plugin cannot be installed, setup applies again with the embedded skills and warns.
- Gemini, Cursor and Codex get the embedded skills in `.agents/skills`. Agent files and hooks are embedded for every host, written per `acp` version. ACP embeds no plugin.

**Releases, install and update**
- `install.sh` is POSIX sh: https download, sha256 check before extracting, atomic install to `~/.local/bin`, never runs `acp setup`.
- There is no background replacement of the binary. `acp update --check` reports current and latest and writes only a cache in the state folder for `acp doctor`. `acp update` downloads `acp_<version>_<os>_<arch>.tar.gz` and `checksums.txt` from GitHub Releases, verifies SHA-256, keeps `.acp.prev` and replaces atomically. It skips when offline or on a `"dev"` build, refuses while workers run unless `--force`, refuses any redirect from https to another scheme, and sends only a generic client name and version.
- When Homebrew manages `acp` (`Cellar/acp` under a standard prefix), `acp update` runs `brew update` and `brew upgrade krafterlabs/tap/acp`, then that binary's `acp setup -g`, so the copy in `~/.local/bin` follows. A custom Homebrew prefix is not detected.
- After replacing the binary, `acp update` runs the new binary's `acp setup -g` when the home was installed by `setup -g`; if that fails it warns and the update stands.
- `ACP_UPDATE_LATEST_URL`, `ACP_UPDATE_BASE_URL` and `ACP_UPDATE_BIN` redirect download and target for tests and mirrors: operator environment only, https (http only to localhost). Pre-release tags order before their release (`v0.4.0-rc1` < `v0.4.0`).

**Uninstall and completion**
- `uninstall.sh` (POSIX sh, also a release asset, no network) prints a plan, asks, needs `--yes` without a terminal and changes nothing with `--dry-run`. It allow-lists every path (never `/`, `$HOME`, `..` or symlinks), runs `acp setup -g --rollback --generation 0`, stops only the `tmux -L acp` server, removes the binary and keeps config and state unless `--purge`. A missing binary exits 1 with "nothing to roll back". `--purge` removes `~/.acp` and old folders; under `ACP_HOME` only ACP's entries (then the folder if empty), refusing when it holds neither `acp.db` nor `config.yml` (old layout: `state/acp.db`, `config/config.yml`).
- Rollback exempts `.local/bin/acp` from drift checks and removes or restores it only while its hash matches what setup recorded, because `install.sh` replaces it. `setup -g` refreshes an updated binary, and rollback at generation 0 is a no-op.
- `install.sh` and `uninstall.sh` run everything from a `main` function called on the last line, so a cut download runs nothing (`scripts/test-truncation.sh`).
- `acp completion SHELL` installs when stdout is a terminal, otherwise (or with `--print`) prints. zsh and bash get the script under the state root plus one marked rc block; fish gets `fish/completions/acp.fish`. Uninstall removes files and terminated blocks and leaves a fish file without ACP's header.
- `uninstall.sh --purge` refuses while any worker worktree exists, because it may hold uncommitted work.

### Why

- One manifest-driven writer with backups makes every change to the home reversible.
- The Claude marketplace already installs, versions and removes plugins, so a second copy would drift, and Claude-only TypeScript UI does not belong in a Go binary's release cycle.
- Embedded skills and roles must work offline and for every host.
- Replacing a binary silently would change behavior under running workers.

### Limits and accepted risks

- Installed hooks call `acp hook ...`, so `~/.local/bin` must be on `PATH` (doctor reports it). `flock` ties the installer to Unix; Windows is out of scope.
- The plugin step needs the network; a failure is a warning with the command to run, never a different exit code or an undone install. Plugin and `acp` are versioned separately; the plugins rely on `acp state --json` and `acp quota status --json`, so changing that output needs a plugin version bump.
- The skill text exists both here and in `plugins/acp` of the skills repository; change both. An edited `acp-driver` copy stops setup with a conflict.
- With the marketplace, Claude counts as set up when its agent files are present.
- Checksums come from the same release as the archive: integrity, not authenticity; `gh attestation verify` stays manual.
- Update must handle a non-writable or cross-filesystem `~/.local/bin`.
- `completion` edits a shell rc file without asking and prints every path changed. After moving to `~/.acp`, run it again.
- Antigravity reads agents from `~/.gemini/agents`, which the Gemini host writes; its skill and hook locations are unverified.

### History

- 0005 (2026-12-14): `make setup` is the only live writer; amended by 0027.
- 0008 (2026-12-13): one permission policy rendered per tool; superseded by 0022.
- 0017: manifest installer; its Python coexistence clause superseded by 0022.
- 0027 (2026-12-15): `acp setup -g`; `ACP_SETUP_LIVE` removed.
- 0028 (2026-12-15): opt-in self-update (an `update.check_interval` key was removed in 0.4.0).
- 0032 (2026-12-15): uninstall script and binary-aware rollback.
- 0035 (2026-12-15): redirect checks and truncation-safe scripts.
- 0045 (2026-12-16): completion installs itself.
- 0054: the band shipped with setup as `acp-band`; superseded by 0058.
- 0058: the band moved to the skills repository.
- 0060: setup installs the plugins; 0062 moved Claude's skill there.
- 0067 (2026-12-21): idempotent setup and update.
- 0075 (2026-12-21): `acp-driver` split into two skills.
- 2026-12-23: Homebrew is the main install; `acp update` upgrades through it.
- 2026-12-27: `CLAUDE_CONFIG_DIR` is honoured, binary backups are gone, and purge refuses while worktrees exist.

## ADR-4 Dashboards

Status: Accepted. The web console reads; `--actions` lets its owner act from it.

### Decision

**Web server**
- `acp dashboard [--port N] [--open]` serves the console on `127.0.0.1` only; port from `dashboard.port` (default 6900) or the flag.
- The server never opens the ledger and holds no rules. It runs only `acp ... --json` (`state`, `status`, `graph`, `quota`, `config`, and `watch` as server-sent events). When the page needs something the CLI cannot say, the CLI gains it first. Code: `internal/dashserver`, `web/`, `internal/cli/cmd_dashboard.go`.
- No token; the URL is plain. Host is checked on every request (DNS rebinding); `/api` rejects a foreign or `null` Origin and any `Sec-Fetch-Site` other than `same-origin` or `none` (a missing header passes, for curl and `--ensure`); every POST needs a matching Origin. No CORS header. `script-src 'self'`, `style-src 'self' 'unsafe-inline'`, no external requests. `/` and `/assets/` need the Host check only. An old `?t=` link loads and drops the query.
- The page renders server text as text, after the server strips it as `safe()` does.

**Actions**
- `acp dashboard --actions` needs an interactive terminal, refuses a managed worker, and does not combine with `--open` or `--ensure`. It first stops a background dashboard holding the same port. It prints a link ending in `#code=` followed by 128 random bits. The code is never written to disk or put on a command line; the page moves it from the address bar into the tab's `sessionStorage`.
- Reading needs no token, so a ticket's brief and report, which can hold anything, are served only by `POST /api/detail` with the actions code.
- `POST /api/do` needs a matching Origin and the code in `X-Acp-Code`. It runs one of six fixed commands (accept, fail, stop, rework, send, launch) with validated ids; a brief travels in a 0600 file that is removed afterwards.
- The page acts through `--operator`, which `close`, `rework`, `send` and `launch` accept only when the caller's parent is the running actions dashboard (`dashboard.json` pid and birth). It acts as the ticket's owner and records an `operator-<command>` event. Tickets launched from the page belong to `operator`.

**Background start**
- The running dashboard writes `<state>/dashboard.json` (`pid`, `port`, `url`, `build`, `birth`; 0600 in a 0700 folder) and removes it on exit. `--ensure [--open] [--json]` reuses a live dashboard only from the same build (version plus page hash); otherwise it stops it (SIGTERM, 3 s) and starts a detached one (own session, worker environment removed, waits up to 5 s), never through a shell. If the port is held by a process with no state file, it fails and says how to stop it. `setup -g` restarts a running dashboard after replacing the binary or on a build mismatch. `--stop` stops it.

**Console**
- React, TypeScript strict, Vite, Radix (dialog, dropdown menu) and cmdk at run time. Tailwind 4.3.5 (exact pins) imports theme and utilities only, never preflight; `tailwind.css` maps design tokens to utilities; shared components are in `components/ui`; `app.css` moves to utilities a view at a time, with its element reset in `@layer base`. Icons are inline SVG in `components/icons.tsx`; the Ledger is a plain `<table>`. `tsconfig` sets `noUnusedLocals` and `noUnusedParameters`.
- Design: the pack in `docs/design/web-console/` (`tokens.json`, DESIGN.md, UX-SPEC.md), layout as `preview.html`: a sidebar (full, rail, drawer), a top bar with title, status sentence and palette button, one filter bar, an inbox grouped by state, a Pipeline run map, a Ledger, Usage, one inspector, a command palette and a shortcut list. Color, type, space, radius and motion come only from `web/src/tokens/tokens.json`; `scripts/gen-tokens.mjs` writes `tokens.css`, and a test fails on drift or a contrast pair below its ratio.
- Every length is rem (hairlines 0.0625rem), checked by `rem-only.test.ts`; run-map geometry computed in JavaScript is px. The `@media (max-width: 899px)` mirrors `BREAKPOINT_RAIL`. Compact density is 2rem rows with sm text, comfortable 2.5rem with md (`--row-h`, `--text`, `--label`, `density.test.ts`).
- The page dims after 30 s without data. Quota alerts name the line crossed and link to Usage. It asks for quota once a minute and from a Refresh button (`POST /api/quota`, which runs `acp quota --json`). Preferences (theme, density, sidebar, filter, sort, group, folded groups, notifications) are in `localStorage`; no data is kept. Browser notifications (on by default, asked on the first Notify click) fire once when a step starts to need you or is blocked, never on first load.
- Run map: HTML cards over an SVG layer with a small pure viewport module (fit, zoom at the cursor, pan, minimap). Time scale is `min(24 px per minute, canvas width / run length)`. A link whose target starts left of its source is vertical. Fit never goes below 80% in either direction: a taller run starts at the top, a wider one opens at its latest end. Stretches over two hours with no step running are cut and marked with a dotted line. A link that would cross a card goes through the empty gaps between rows instead; if no free column exists it keeps its curve. Arrow keys on a card move along dependencies, else to the nearest card; on the canvas they pan. Cards show the step name and provider mark, and drop to two lines.
- `npm --prefix web run dev` proxies `/api` to a running dashboard (`ACP_DASHBOARD_URL`); open `http://localhost:5173/`. The proxy rewrites Origin only for the dev page's own requests.

**Build**
- `web/dist` is git-ignored; only `web/dist/.gitkeep` and `web/fallback.html` are tracked (`//go:embed all:dist` needs the folder). `make web` (`npm ci` when the lock file changed, then build) precedes `make build`, `test`, `cover`, `setup`, the CI `verify` step and GoReleaser. `npm audit` runs in CI. Budget: under 400 KB gzip and 1.2 MB of binary growth, checked by a test (about 140 KB: JS 134, CSS 6).

**Data rules for the page**
- The Settings page writes `config.yml` through `acp config set` and `acp config unset` (profiles only), one key per request, from an allowlist of keys in the server, and adds or removes roles through `acp roles`. Provider `command` and `adapter` are not on it and `command` is not sent to the page: whoever held the link could otherwise run any program.
- It shows only what `acp ... --json` provides. Row actions open a dialog with the exact command (`acp close ID`, `acp close ID --failed --reason TEXT`, `acp rework ID`, `acp send ID TEXT`); there is no Undo. With `--actions` the dialog runs the action instead, and the page adds Stop, Pause and Resume for queued work, pausing the whole queue, and a New ticket form.
- Design states: reported is Needs you; blocked, uncertain and failed are Blocked; running; queued and reserved are Queued, or Paused when held; closed, dropped and stale are Done.
- Tickets carry `started_at` (reserved) and `ended_at` (closed, failed or dropped; the ledger's `closed_at`). Without `started_at`, a start or end comes from a state event seen since the page opened; `activity.since` is never a start. A step with no time is dashed and labelled "time unknown", after what it waited on. Queued steps sit after the now line. A blocked or reported step counts as running until now.
- Cost, context use, model, brief file, working directory, last message and changed files have no source and are left out. Quota rows carry `ceiling_pct` when set; without it the page warns from 70% and claims no ceiling.

**No terminal dashboard**
- `acp tui` was removed (2026-12-22). The web console is the only dashboard. CLI color comes from one table (`STATE_LABELS`).
- `acp close TICKET --failed|--dropped --reason TEXT --operator` keeps the one thing only it could do: the operator frees a ticket whose orchestrator is gone. It needs an interactive terminal, refuses a managed worker and can never accept work (only the actions dashboard can, for the owner).
- A resumed or forked orchestrator is a new session and owns nothing. `acp handover` lets the operator move tickets to it, only when the old owner has ended (a session ACP cannot check counts as not ended). Acceptance stays with the owner.

### Why

- The console should be one list that carries its own actions, and the CLI as the only API keeps the band, scripts and page on one implementation.
- A token travelled in the URL, broke reloads and direct visits, and was removed by the owner.
- Without a token any page could make the server run `acp`, hence the fetch-metadata and Origin checks.
- A custom canvas beats a graph library for a time axis with a few dozen cards. The design pack already defines every token.
- A committed bundle made large diffs and hash conflicts, and could be stale.
- rem follows the browser's font size; Tailwind is what the owner prefers to write.
- After a setup, the old dashboard kept serving the old page.
- Two dashboards meant two implementations of every screen; the owner had the terminal one removed before the console reached full parity.

### Limits and accepted risks

- **No authentication.** Any local user or process that reaches the port can read the API and, forging Host and Origin, call the quota refresh. A browser without `Sec-Fetch-Site` can be made to send a GET it cannot read. Actions need the code, so reaching the port is not enough.
- **Actions are not a sandbox.** A process running as the same user can read the terminal that printed the link, or forge `dashboard.json` to pass as the dashboard. A worker under `acp` is still refused by the managed-worker guard.
- **Planned, not built** (see TODO): agent detail with terminal tail, events and config screens, and `tail` and `config get --json` in the CLI first.
- **Pause holds queued work only.** Freezing a running process could strand a lease and quota slot.
- Re-running the binary per request is slower than reading the store; events are pushed, not polled.
- `dashboard --ensure` replaces a dashboard of another build and a worker may run it. A dashboard from before 0.15 recorded no process birth; stop it once by hand.
- The quota line `claude -p /usage` is human text; a format change falls back to the file.
- A checkout without `make web` compiles and serves `web/fallback.html`; `go install ...@latest` gives that page too. `make build` needs Node (`web/.nvmrc`); `go build` and `go vet` do not. `go test ./web` skips bundle checks without `dist/index.html` and fails when `CI` is set. The offline `make setup DRY_RUN=1` check covers Go modules only.
- Run map: distance is not elapsed time across a cut; a tall run is not all on screen; a very wide run shrinks. Tickets closed before `closed_at` existed carry the migration time, a stale ticket has no end, and a reworked ticket has no times until reserved again.
- The process scan that counts `running_agents` in `acp state --json` can be turned off with `ACP_AGENT_SCAN=off`. `internal/proc` reports most read failures as gone. Nothing gives a running unmanaged agent a role any more, and there is no screen for setup or config until the console gets one.

### History

- 0003 (2026-12-13): the TUI was its own Python package; superseded by 0022.
- 0004: native lazygit-style TUI (proposed); settled by 0012.
- 0042 (2026-12-16): sessions and tickets as a tree.
- 0046: one list with named screens; 0049, 0050, 0051 refine the graph and details.
- 0057 (2026-12-18): local web dashboard, CLI as its only API; supersedes 0004 and 0046 at parity. The plan was one hand-written file of at most 48 KB with a per-run token; amended by 0059 and 0072.
- 0059: React app built with Vite, shadcn/ui, Tailwind and React Flow; stack amended by 0065 to 0070. 0.14.0 still served the old page.
- 0064: `--ensure`; amended by 0067 and 0072.
- 0065: design pack and inbox; React Flow and the legacy page removed.
- 0066: `web/dist` built, never committed.
- 0067: plain CSS on tokens, rem units, build-aware dashboard.
- 0068: TUI tests frozen.
- 0070 (2026-12-21): Tailwind back, shared components, rem only; quota Refresh.
- 0072 (2026-12-21): token removed.
- 0074 (2026-12-21): cross-site requests refused.
- 0081 (2026-12-22): run map stays readable.
- 0082 (2026-12-22): idle time cut from the run map.
- 2026-12-22: terminal dashboard removed; `close --operator` added.
- 2026-12-25: `handover` added for tickets whose orchestrator has ended.
- 2026-12-24: actions in the page behind a one-time code (`--actions`).
- 2026-12-24: settings page; the dashboard configures ACP through `acp config`.
- 2026-12-25: appearance settings, roles and profiles on the settings page.
- 2026-12-26: a ticket's brief and report need the actions code; a waiting worker counts as needing you; other agent sessions are listed.
- 2026-12-27: the page no longer reads the graph; launch times come from `started_at` in the state.
- 2026-12-28: the text now says the page has Pause and Resume for queued work; the page says ticket and Queued, not step and Waiting.

## ADR-5 Delivery

Status: Accepted.

### Decision

**Repository**
- `master` is protected by `.github/rulesets/master.json`: pull request required, squash only, up-to-date branch, `ci-ok` required, one approval from a person, stale approvals dismissed, last push approved, linear history, no force push or deletion. Repository admins may bypass on a pull request, because a sole owner cannot approve their own. `scripts/apply-settings.sh` sets squash-only merging, branch deletion, Actions permissions and Dependabot security updates; `scripts/apply-ruleset.sh --yes` applies the ruleset.
- The repository was recreated with one clean first commit; that commit is the only direct push.

**Local checks**
- `.githooks/pre-commit` runs gofmt on staged Go files and `no-python.sh`; `pre-push` runs `scripts/verify.sh fast` (fmt, vet, check-generated, build, unit). Both skip docs-only changes, never run `acp setup` and never write outside the repository; `make hooks` turns them on (`core.hooksPath`).
- `make verify` (`make ci`) runs the named stages from one table in `scripts/verify.sh`, stops at the first failure and prints PASS or FAIL with seconds. `make ship` verifies and pushes the current branch, never master, dirty or forced.

**CI**
- Two jobs. `ci` (2-core, `ubuntu-latest`, 15 minute timeout) runs the conflict marker check, path filter, Go, release and web steps. `ci-ok` (1-core, `ubuntu-slim`) gives the verdict. No workflow approves pull requests.
- Runs on non-draft pull requests only; no run on push to `master`; a nightly run and manual runs add `cmd-race` (`go test -race -count=3 ./cmd/...`). Superseded runs are cancelled. No macOS or Windows runner.
- The Go gate is a deny-list: it skips only `README.md`, `CHANGELOG.md`, `AGENTS.md`, `CLAUDE.md`, `docs/**`, `.claude/**`, `.cursor/**`, `LICENSE`, `CODEOWNERS` and `dependabot.yml`. `vuln`, `scripts` and `setup-dry-run` are not gated.
- Caching is the built-in caching of `setup-go` and `setup-node`. `actions/checkout` uses `persist-credentials: false`.
- Every action is pinned to a full commit SHA with the version in a comment, and the repository setting requires it. Third-party actions must be on the organization's allowed list (`dorny/paths-filter`, `goreleaser/goreleaser-action`, `raven-actions/actionlint`). `scripts/test-ci.sh` fails when these rules are undone.

**Coverage**
- The `race` stage writes `bin/cover.out` (`-covermode=atomic`); `scripts/cover-check.sh` sums it without `*mock/` and `wire_gen.go` and fails below the `target` in `codecov.yml` (77%; 85.7% when set). There is no coverage upload.
- The test rig builds `acp` once (`TestMain`); the dashboard test driver drops commands that have not returned within 50 ms (only timers). End-to-end tests run sequentially.

**Releases**
- Static binaries (`CGO_ENABLED=0`) for linux and darwin, amd64 and arm64, with `checksums.txt`, `install.sh`, `uninstall.sh` and provenance, built by GoReleaser (pinned v2.20.6). The release job does not restore the Go cache. There is no `VERSION` file.
- `release.yml` runs on a push to `master` that changes `CHANGELOG.md`, on a `v*` tag, and by hand (from another branch it releases nothing). Its `version` job (1-core) takes the newest dated `## [X.Y.Z] - date` heading (`scripts/release-version.sh`): an existing tag stops; a version that is not `X.Y.Z` or is below the latest tag fails; else it tags the merged commit through the REST API (`contents: write` in those two jobs only, no stored credentials) and the `release` job builds it. The `release` concurrency group never cancels a run.
- When the newest version is already tagged and `[Unreleased]` has entries, the run warns in its summary (`scripts/release-pending.sh`) and still succeeds.
- Every merge with a user-visible change releases it: `ci` fails while `[Unreleased]` has entries, and `make release-cut` (`scripts/release-cut.sh`) moves them under the next version, a patch when they are only fixes, else a minor.
- Installed copies update themselves: the Claude Code band runs `acp update` once a day (ADR-3), and `acp setup -g` turns on marketplace auto-update unless the operator has set it.
- The release text is that CHANGELOG section plus install and update lines (`scripts/release-notes.sh`), never commit subjects.

### Why

- An approval should come from a person. On a one-owner repository the owner uses the admin bypass once CI is green.
- Each job bills a rounded-up minute: five jobs cost about 6 minutes for 130 seconds of work (December 2026: 375 Linux and 362 slim minutes). The merge run repeated the pull request on the same tree. Both repositories are public, so the real cost is waiting and free-tier headroom.
- `ubuntu-slim` took 6m10s for vet (5s on 2 cores) and never finished race within 15 minutes, so tests stay on 2 cores.
- A token-created tag starts no workflow, so tagging and building are jobs in one workflow. The version is cut in the pull request because no bot may push to `master`, and a bot-opened pull request starts no checks.
- A deny-list cannot skip tests by accident when an embedded Markdown file changes.
- A hand-built cache is code to own.

### Limits and accepted risks

- The admin bypass also skips the required check, so the owner confirms `ci-ok` is green before merging. The owner applies the ruleset.
- Old commit hashes, pull requests and issues are gone.
- Hooks are opt-in per clone; race and cmd-race stay out of the fast set.
- A flaky timing test can first fail on `master` or the nightly run. Push once, as a draft, then mark ready.
- The Go build cache is keyed on `go.sum` alone, so it refreshes only when dependencies change.
- SHA pins do not move by themselves; Dependabot proposes updates. The owner chose SHAs over major tags (2026-12-27).
- A workflow with a disallowed action fails with `startup_failure` and no jobs. Coverage history and comments need an organization owner to allow `codecov/codecov-action`.
- Running end-to-end tests with `t.Parallel` cut them to 10 s but `TestFullFlowWithGenericProvider` failed two of three passes; they stay sequential until that is understood.
- Darwin binaries are not run natively in CI. Releasing needs a public repository for one-line install, attestations and rulesets on this plan. A rollback means deleting the release and tag and tagging a higher version.
- If GoReleaser fails after the tag exists, run the workflow by hand on the `vX.Y.Z` tag.
- The release warning appears only when `release.yml` runs.
- Rejected: a self-hosted runner (forks could run code on it), larger runners, and CI only after merge.

### History

- 0021: tag-driven releases, `install.sh`, one CI job; amended by 0041 and 0063.
- 0026 (2026-12-15): bot approval; removed 2026-12-27.
- 0029 (2026-12-15): hooks and the verify pipeline.
- 0030 (2026-12-15): clean history, protected master.
- 0035 (2026-12-15): release hardening; 0035 (2026-12-18): tags, not SHAs.
- 0038 (2026-12-16): lean pull request CI; amended by 0063.
- 0039 (2026-12-16): coverage floor and Codecov upload in `coverage.yml`; upload removed by 0061.
- 0041 (2026-12-16): a new CHANGELOG version cuts the release.
- 0061: Codecov removed, floor kept.
- 0063: two jobs, no merge run, built-in caching.
- 0071 (2026-12-21): warn about unreleased entries.
- 2026-12-22: the owner asked for automatic releases and updates: entries must be cut before merge, and a major version is still chosen by hand.
- 2026-12-23: `homebrew-tap` is the one repository meant to stay public; releases also publish the binaries there.
- 2026-12-23: agent sessions in this repo get a Graphify code graph through project hooks (`.claude/hooks/graphify.sh`, pinned, installed only in cloud sessions, silent when missing); the graph is not committed. It is a developer tool, not part of `acp`.

## Old numbers

| Old | Now in | Section |
|---|---|---|
| 0001 | ADR-1 | Product |
| 0002 | ADR-1 | Product |
| 0003 | ADR-4 | Terminal dashboard |
| 0004 | ADR-4 | Terminal dashboard |
| 0005 | ADR-3 | Writing the real home |
| 0006 | ADR-2 | Routing |
| 0007 | ADR-2 | History |
| 0008 | ADR-3 | History |
| 0009 | ADR-1 | CLI |
| 0010 | ADR-1 | Configuration |
| 0011 | ADR-2 | Identity and roles |
| 0012 | ADR-1, ADR-4 | Product; Terminal dashboard |
| 0013 | ADR-2 | Ledger |
| 0014 | ADR-2 | Scheduling |
| 0015 | ADR-2 | Identity and roles |
| 0016 | ADR-2 | Providers, briefs and argv |
| 0017 | ADR-3 | Installer |
| 0018 | ADR-2 | Untrusted text |
| 0019 | ADR-2 | Quota and limits; Scheduling |
| 0020 | ADR-1 | Configuration; Wiring |
| 0021 | ADR-5 | Releases |
| 0022 | ADR-1 | Product |
| 0023 | ADR-1 | History |
| 0024 | ADR-1 | Layers and conventions |
| 0025 | ADR-1 | CLI |
| 0026 | ADR-5 | CI |
| 0027 | ADR-3 | Writing the real home |
| 0028 | ADR-3 | Releases, install and update |
| 0029 | ADR-5 | Local checks |
| 0030 | ADR-5 | Repository |
| 0031 | ADR-1 | CLI |
| 0032 | ADR-3 | Uninstall and completion |
| 0033 | ADR-1, ADR-2 | Configuration; Cost and usage |
| 0034 | ADR-1 | Graph |
| 0035 | ADR-1, ADR-2, ADR-3, ADR-5 | Conventions; Scheduling; Update; CI |
| 0036 | ADR-2 | Activity state |
| 0037 | ADR-1 | Tests |
| 0038 | ADR-5 | CI |
| 0039 | ADR-5 | Coverage |
| 0040 | ADR-2 | Messages |
| 0041 | ADR-5 | Releases |
| 0042 | ADR-4 | Terminal dashboard |
| 0043 | ADR-2 | Providers, briefs and argv |
| 0044 | ADR-1 | Product; Migration |
| 0045 | ADR-3 | Uninstall and completion |
| 0046 | ADR-4 | Terminal dashboard |
| 0047 | ADR-2 | Quota and limits |
| 0048 | ADR-2 | Quota and limits |
| 0049 | ADR-4 | Terminal dashboard |
| 0050 | ADR-4 | Terminal dashboard |
| 0051 | ADR-4 | Terminal dashboard |
| 0052 | ADR-2 | Names |
| 0053 | ADR-2 | State report and sleep |
| 0054 | ADR-3 | History |
| 0055 | ADR-2 | Cost and usage |
| 0056 | ADR-2 | Quota and limits; Routing |
| 0057 | ADR-4 | Web server |
| 0058 | ADR-3 | Skills and plugins |
| 0059 | ADR-4 | Console; Build |
| 0060 | ADR-3 | Skills and plugins |
| 0061 | ADR-5 | Coverage |
| 0062 | ADR-3 | Skills and plugins |
| 0063 | ADR-5 | CI |
| 0064 | ADR-4 | Background start |
| 0065 | ADR-4 | Console; Data rules |
| 0066 | ADR-4 | Build |
| 0067 | ADR-3, ADR-4 | Installer; Console |
| 0068 | ADR-4 | Terminal dashboard |
| 0069 | ADR-2 | State report and sleep |
| 0070 | ADR-4 | Console |
| 0071 | ADR-5 | Releases |
| 0072 | ADR-4 | Web server |
| 0073 | ADR-2 | Quota and limits |
| 0074 | ADR-2, ADR-4 | Sleep; Web server |
| 0075 | ADR-2, ADR-3 | Agent roles; Skills and plugins |
| 0076 | ADR-2 | What a worker may not do |
| 0077 | ADR-2 | Quota and limits |
| 0078 | ADR-2 | What a worker may not do |
| 0079 | ADR-2 | State report and sleep |
| 0080 | ADR-2 | Identity and roles |
| 0081 | ADR-4 | Console |
| 0082 | ADR-4 | Console |
