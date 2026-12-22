# Architecture decision records

Every design decision in one place, compressed. Each entry has a number, title, status, the decision and its consequence. Statuses: Accepted, Proposed (written, awaiting owner approval; "implemented" means the code already follows it), Superseded.

## Contents

| # | Title | Status |
|---|---|---|
| [0001](#0001-python-core-behind-a-backend-adapter) | Python core behind a backend adapter | Superseded by 0022 |
| [0002](#0002-name-the-tool-acp-drop-the-fleet-alias) | Name the tool `acp`; drop `fleet` | Accepted |
| [0003](#0003-the-tui-is-its-own-package) | The TUI is its own package | Superseded by 0022 |
| [0004](#0004-native-fast-lazygit-style-tui) | Native lazygit-style TUI | Proposed, settled by 0012 |
| [0005](#0005-make-setup-is-the-only-live-writer) | `make setup` is the only live writer | Accepted |
| [0006](#0006-orchestrators-delegate-through-acp-launch) | Orchestrators delegate through `acp launch` | Accepted |
| [0007](#0007-acp-handoff-replaces-compact) | `acp handoff` replaces `/compact` | Superseded by 0022 |
| [0008](#0008-one-shared-permission-policy-rendered-per-tool) | One shared permission policy | Superseded by 0022 |
| [0009](#0009-remove-acp-view-group-help-from-one-schema) | Remove `acp view`; grouped help | Accepted |
| [0010](#0010-one-user-editable-rules-file) | One user-editable rules file | Proposed, amended by 0020 |
| [0011](#0011-trust-process-evidence-not-a-reused-address) | Trust process evidence, not addresses | Accepted |
| [0012](#0012-one-go-binary-with-a-bubble-tea-v2-dashboard) | One Go binary, Bubble Tea v2 dashboard | Accepted |
| [0013](#0013-one-sqlite-ledger) | One SQLite ledger | Accepted |
| [0014](#0014-command-driven-scheduling) | Command-driven scheduling | Accepted |
| [0015](#0015-identity-from-process-evidence-roles) | Process-evidence identity and roles | Accepted |
| [0016](#0016-provider-adapters-build-argv-safely) | Provider adapters and argv safety | Accepted |
| [0017](#0017-manifest-driven-installer) | Manifest-driven installer | Accepted |
| [0018](#0018-untrusted-text-in-the-dashboard) | Untrusted text in the dashboard | Accepted |
| [0019](#0019-quota-readings-and-rework-safety) | Quota readings and rework safety | Accepted |
| [0020](#0020-viper-config-wire-mockgen-conventions) | Viper config, wire, mockgen, conventions | Accepted |
| [0021](#0021-releases-and-install) | Releases and install | Accepted |
| [0022](#0022-go-only) | Go only; Python removed | Accepted |
| [0023](#0023-acp-03-scope) | ACP 0.3 scope | Accepted (reduced) |
| [0024](#0024-go-structure-and-naming) | Go structure and naming | Accepted (reduced) |
| [0025](#0025-cli-registry-and-in-process-tests) | CLI registry and in-process tests | Accepted (reduced); test replacement pending |
| [0026](#0026-bot-approval-after-ci) | Bot approval after CI | Accepted |
| [0027](#0027-one-command-setup-with--g) | One-command setup with `-g` | Accepted |
| [0028](#0028-opt-in-self-update-with-checksum-verification) | Opt-in self-update with checksum verification | Accepted (reduced) |
| [0029](#0029-git-hooks-and-the-verify-pipeline) | Git hooks and the verify pipeline | Accepted |
| [0030](#0030-repository-recreated-with-a-clean-history-and-a-protected-master) | Clean-history repository and protected master | Accepted |
| [0031](#0031-cli-help-comes-from-one-table) | CLI help comes from one table | Accepted |
| [0032](#0032-uninstall-script-and-binary-aware-rollback) | Uninstall script and binary-aware rollback | Accepted |
| [0033](#0033-config-editing-effective-view-and-usage-collector) | Config editing, effective view and usage collector | Accepted |
| [0034](#0034-dependency-graph-has-one-layering-function) | Dependency graph has one layering function | Accepted |
| [0035](#0035-convention-tests-scope-and-the-05-review-fixes) | Convention tests scope and the 0.5 review fixes | Accepted |
| [0036](#0036-agent-activity-state-and-blocking-launch) | Agent activity state and blocking launch | Accepted |
| [0037](#0037-test-data-lives-in-the-root-testdata-folder) | Test data lives in the root `testdata/` folder; no new end-to-end tests | Accepted |
| [0038](#0038-lean-pull-request-ci) | Lean pull-request CI; the flake check runs after merge | Accepted |
| [0039](#0039-coverage-floor-and-codecov) | Coverage floor and Codecov; faster, leaner tests | Accepted |
| [0040](#0040-acp-send-delivers-at-an-idle-turn) | `acp send` delivers at an idle turn; shared terminal contract | Accepted |
| [0041](#0041-a-merge-with-a-new-changelog-version-cuts-the-release) | A merge with a new CHANGELOG version cuts the release | Accepted |
| [0042](#0042-the-agents-pane-is-a-tree-of-sessions-and-tickets) | The Agents pane is a tree of sessions and tickets | Accepted |
| [0043](#0043-claude-workers-can-read-their-brief-and-report) | Claude workers can read their brief; read-only workers can report | Accepted |
| [0044](#0044-everything-acp-owns-lives-in-acp) | Everything ACP owns lives in `~/.acp` | Accepted |
| [0045](#0045-acp-completion-installs-when-run-on-a-terminal) | `acp completion` installs when run on a terminal | Accepted |
| [0046](#0046-the-dashboard-is-one-list-with-named-screens) | The dashboard is one list with named screens | Accepted |
| [0047](#0047-quota-is-read-from-each-agent-tool) | Quota is read from each agent tool | Accepted |
| [0048](#0048-maxsessions-counts-only-acp-workers) | max_sessions counts only ACP workers | Accepted |
| [0049](#0049-the-graph-screen-shows-one-orchestrator-at-a-time) | The Graph screen shows one orchestrator at a time | Accepted |
| [0050](#0050-graph-columns-id-prefixes-and-the-ready-state) | Graph columns, ID prefixes and the READY state | Accepted |
| [0051](#0051-the-status-tab-shows-the-task-and-the-report) | The Status tab shows the task and the report | Accepted |
| [0052](#0052-ticket-ids-are-internal-tickets-are-addressed-by-name) | Ticket IDs are internal; tickets are addressed by name | Accepted |
| [0053](#0053-acp-state---json-reports-the-running-agents) | `acp state --json` reports the running agents | Accepted |
| [0054](#0054-the-acp-band-ships-with-setup-as-a-claude-code-plugin) | The ACP band ships with setup as a Claude Code plugin | Superseded by 0058 |
| [0055](#0055-cost-per-agent-is-read-from-the-agents-own-session) | Cost per agent is read from the agent's own session | Accepted, partly built |
| [0056](#0056-a-weekly-ceiling-per-model-routes-are-the-quality-of-service-model) | A weekly ceiling per model; routes are the quality-of-service model | Accepted |
| [0057](#0057-a-local-web-dashboard-on-port-6900-replaces-the-tui-the-cli-is-its-only-api) | A local web dashboard on port 6900 replaces the TUI; the CLI is its only API | Accepted (read-only version built), amended by 0072 |
| [0058](#0058-the-claude-code-band-moves-to-the-skills-repo) | The Claude Code band moves to the skills repo | Accepted |
| [0059](#0059-the-dashboard-page-becomes-a-react-app-built-with-vite-shadcnui-and-react-flow) | The dashboard page becomes a React app built with Vite, shadcn/ui and React Flow | Accepted |
| [0060](#0060-acp-setup-installs-the-krafterlabs-plugins-from-the-skills-marketplace) | `acp setup` installs the Krafterlabs plugins from the skills marketplace | Accepted |
| [0061](#0061-the-codecov-upload-is-removed-the-coverage-floor-stays) | The Codecov upload is removed; the coverage floor stays | Accepted |
| [0062](#0062-for-claude-the-acp-driver-skill-comes-from-the-marketplace) | For Claude, the acp-driver skill comes from the marketplace | Accepted |
| [0063](#0063-ci-is-two-jobs-with-no-merge-run-and-built-in-caching) | CI is two jobs, with no merge run and built-in caching | Accepted |
| [0064](#0064-acp-dashboard---ensure-starts-the-dashboard-in-the-background) | `acp dashboard --ensure` starts the dashboard in the background | Accepted, amended by 0067, 0072 |
| [0065](#0065-the-web-console-follows-the-graphite-and-indigo-design-pack-as-an-inbox-over-the-read-only-api) | The web console follows the Graphite and Indigo design pack, as an inbox over the read-only API | Accepted |
| [0066](#0066-the-web-console-is-built-never-committed-supersedes-the-committed-webdist-of-adr-0059) | The web console is built, never committed | Accepted |
| [0067](#0067-the-web-console-is-light-rem-units-plain-css-on-tokens-and-a-dashboard-that-follows-its-build) | The web console is light: rem units, plain CSS on tokens, and a dashboard that follows its build; setup and update are idempotent | Accepted |
| [0068](#0068-the-tui-tests-are-frozen-and-skipped) | The TUI tests are frozen and skipped | Accepted |
| [0069](#0069-workers-can-keep-the-computer-awake) | Workers can keep the computer awake | Accepted, amended by 0074 |
| [0070](#0070-tailwind-shared-components-and-rem-only-lengths) | Tailwind, shared components and rem-only lengths | Accepted, amended by 0072 |
| [0071](#0071-a-release-run-warns-about-unreleased-entries) | A release run warns about unreleased entries | Accepted |
| [0072](#0072-the-web-dashboard-has-no-token) | The web dashboard has no token | Accepted |
| [0073](#0073-claude-quota-from-a-status-line-copy-and-a-sonnet-week) | Claude quota from a status line copy, and a Sonnet week | Accepted |
| [0074](#0074-cross-site-requests-are-refused-and-sleep-is-blocked-only-as-far-as-allowed) | Cross-site requests are refused and sleep is blocked only as far as allowed | Accepted, amended by 0079 |
| [0075](#0075-two-acp-skills-the-worker-role-and-a-tool-list-per-agent) | Two ACP skills, the worker role and a tool list per agent | Accepted |
| [0076](#0076-workers-cannot-change-acp-and-write-scopes-follow-the-working-directory) | Workers cannot change ACP, and write scopes follow the working directory | Accepted, amended by 0078 |
| [0078](#0078-workers-cannot-stop-the-dashboard) | Workers cannot stop the dashboard | Accepted |
| [0079](#0079-the-sleep-block-is-probed-in-the-workers-pane) | The sleep block is probed in the worker's pane | Accepted |
| [0080](#0080-an-orchestrator-is-not-demoted-by-acp-role-worker) | An orchestrator is not demoted by `acp role worker` | Accepted |
| [0081](#0081-the-run-map-stays-readable-rather-than-showing-every-row) | The run map stays readable rather than showing every row | Accepted |
| [0082](#0082-the-run-map-leaves-idle-time-out) | The run map leaves idle time out | Accepted |

## 0001 Python core behind a backend adapter

Status: Superseded by 0022 (was Accepted 2026-12-13).

Decision: stay on Python for the core (scheduler, quota, hooks, handoff) and reach the terminal multiplexer only through a `BackendAdapter` with herdr, tmux and fake backends. A Go port was deferred, and outside routers were rejected.
Consequence: the terminal host was replaceable and every backend had to implement the same identity checks. Removed with the Python code.

## 0002 Name the tool `acp`; drop the `fleet` alias

Status: Accepted (2026-12-14).

Decision: the only command is `acp`. The `fleet` script and compatibility module are gone, environment variables are `ACP_*`, and state lives under `~/.config/acp` and `~/.cache/acp`, with old `fleet` folders migrated and never overwritten.
Consequence: running sessions kept old hooks until restarted. A test asserted that no rendered file mentioned `fleet`.

## 0003 The TUI is its own package

Status: Superseded by 0022 (was Accepted 2026-12-13; its Textual part was already superseded by 0004).

Decision: the dashboard lived in a separate `acp-tui` package so its heavy dependency stayed out of the core, reading the same snapshot as `acp state --json`.
Consequence: replaced by the Go `internal/tui` package (0012).

## 0004 Native, fast, lazygit-style TUI

Status: Proposed; settled by 0012 (the research it required was never run).

Decision: replace the Textual TUI with a native binary in Rust or Go, keeping `acp state --json` as the data contract so the UI is replaceable without touching the engine.
Consequence: a second toolchain would enter the repo. 0012 picked Go and made this moot.

## 0005 `make setup` is the only live writer

Status: Accepted (2026-12-14).

Decision: `make setup` is the single sanctioned writer of live files. It backs up first and never deletes, moves unowned files aside, repoints only ACP-owned hook entries so reruns are idempotent, and supports `DRY_RUN=1` and a scratch `ACP_INSTALL_HOME`. The user runs it; agents never do.
Consequence: sandboxed sessions cannot run it, and text rewrites follow stow symlinks into dotfiles, so the backup may be the only copy. The Python installer is gone but the rule stands (see 0017).

## 0006 Orchestrators delegate through `acp launch`

Status: Accepted (2026-12-13).

Decision: an orchestrator delegates build, fix, docs and research work with `acp launch <role>/<kind> --brief <file>`, and ACP picks the tool and model from the config. A guard hook denied native subagents in orchestrator sessions; direct work is an explicit exception.
Consequence: write leases release only when the owner accepts the result, so unclosed finished sessions block later tickets on overlapping paths.

## 0007 `acp handoff` replaces `/compact`

Status: Superseded by 0022 (was Accepted 2026-12-13).

Decision: a structured checkpoint (goal, decisions, files, next step) plus a context watcher that ran handoff, clear and resume past a per-tool threshold.
Consequence: needed per-tool context readers that broke on log format changes. The Python implementation and its page were removed; nothing replaces it yet.

## 0008 One shared permission policy rendered per tool

Status: Superseded by 0022 (was Accepted 2026-12-13).

Decision: one policy file rendered into each tool's format, with an explicit lossy warning where a tool cannot express a rule, and a pre-tool gate evaluating the same policy.
Consequence: every new tool needed a renderer with golden and negative tests. Removed with the Python code; the Go installer now writes per-host agent and hook files instead (0017).

## 0009 Remove `acp view`; group help from one schema

Status: Accepted (2026-12-14).

Decision: delete `acp view` so `acp tui` is the only dashboard, and build `acp -h` from one schema of command groups with examples in the epilog. Tests pin the schema, not the text.
Consequence: viewer-only tests were deleted and routing coverage kept. The Go CLI keeps grouped help (0025).

## 0010 One user-editable rules file

Status: Proposed (2026-12-14); amended by 0020, where the file became `config.yml` and was built.

Decision: routing and complexity rules live in one file the user edits.
Consequence: needed loader and scheduler changes with tests and a migration note. Delivered through 0020.

## 0011 Trust process evidence, not a reused address

Status: Accepted (2026-12-13).

Decision: caller identity is bound to trusted process evidence, not to a claimed name. Each started attempt stores a terminal identity that lifecycle actions verify through the backend before closing or sending, and ACP refuses on mismatch.
Consequence: sandboxed sessions cannot see other processes, so identity tests pass only on the host. A session may close only its own children. Rebuilt in Go by 0015.

## 0012 One Go binary with a Bubble Tea v2 dashboard

Status: Accepted. Its cutover gate is superseded by 0022.

Decision: one module and one `acp` binary with packages under `internal/`. The dashboard uses Bubble Tea v2, Bubbles v2 and Lip Gloss v2 in a lazygit-style layout (numbered panes, tabbed detail, key bar) with a single root model whose `View` does no I/O. It reads through consumer-declared `Source` and `Actions` interfaces.
Consequence: frames are plain strings and tests compare them directly. Render cost measured at p95 2.2 ms for 1000 tickets because only visible rows are drawn.

## 0013 One SQLite ledger

Status: Accepted.

Decision: `modernc.org/sqlite` (pure Go), WAL, `busy_timeout` 10 s, all writes in `BEGIN IMMEDIATE` transactions, compare-and-set state moves, and a reservation, attempt ID and lease written in one transaction (never spanning a subprocess). Schema version in `user_version`; a database newer than the binary is refused. The file and its `-wal`/`-shm` are mode 0600.
Consequence: native subagent events are kept 7 days; tickets and the event journal are the audit trail. Migration 5 (0.5 review, ADR 0035) indexes `events(ticket, ts)` and `deps(on_id)` so the 2 second dashboard snapshot and retention no longer scan whole tables. The DSN is built with `net/url` from the absolute path, so a state path containing `?`, `#` or `%` opens the right file and a relative path still works. Brief text sits in the ledger, so a brief with secrets is stored in plain text. Retention was added later (`retention_days`).

## 0014 Command-driven scheduling

Status: Accepted.

Decision: `launch` and `close` reconcile and then run an admission pass; `acp tick` runs the same pass alone (cron or a loop). Admission order is effective priority (prerequisites inherit the highest consumer priority), arrival, then ticket ID, and an ineligible ticket never blocks runnable ones. Launch is reserve (transaction), spawn (none), record. A launch with unknown outcome is Uncertain and keeps its reservation until absence is proven. A Running ticket whose terminal vanished becomes Blocked, never requeued. Preview and admission share one route calculation.
Consequence: nothing runs between commands, so a crashed worker is noticed at the next launch, close or tick. Profiles routed to an unconfigured provider stay queued with a reason.

## 0015 Identity from process evidence; roles

Status: Accepted. Builds on 0011.

Decision: a caller is resolved by walking ancestor processes and matching pid plus kernel start time to an enrolled session. Managed workers are identified by pane birth and attempt ID; external sessions bind to the first non-`sh -c` ancestor (a heuristic, documented as one). Launch and close need the orchestrator role, close also needs ownership, and a managed worker cannot enroll as orchestrator. Every terminal action re-verifies pane, birth and attempt.
Consequence: an external agent that restarts must enroll again, and two agents on one parent share an identity.

## 0016 Provider adapters build argv safely

Status: Accepted.

Decision: argv is an array, never a shell string. The only task text in argv is a fixed pointer after `--`; the brief is written to `<state>/briefs/<ticket>.md` (file 0600, dir 0700) and its path passed as `ACP_BRIEF_FILE`. Claude workers get `--allowedTools "Bash(acp *)"`; `read_only` maps to plan mode and `scoped_write` to acceptEdits (amended by 0043). Profiles with an unresolved `model_ref` or no launcher are skipped with a reason in preview and admission alike. `acp doctor` runs a flag canary against each enabled provider CLI.
Consequence: codex, cursor and agy run through a configured `command` until a verified adapter exists, and Gemini flags are provisional. The brief file is removed at close but may linger after a failed launch.

## 0017 Manifest-driven installer

Status: Accepted. Keeps 0005; its Python coexistence clause is superseded by 0022.

Decision: state lives in `<state>/acp/install/go/` (manifest, generation backups, journal, lock). Plan never writes; apply backs up, journals, writes atomically and updates the manifest; an interrupted apply is recovered from exact backups; a no-op does not bump the generation. Conflicts (unowned file, edited owned file, symlinked root, invalid JSON) stop before any write. Hooks merge into host settings by marker, and rollback re-merges so others' edits survive and refuses on drift. One exclusive lock per state directory. `setup --apply` without `--home` is refused unless `-g` is given (ADR 0027).
Consequence: installed hooks call `acp hook ...`, so `~/.local/bin` must be on `PATH` (doctor reports it). `flock` ties the installer to Unix; Windows is out of scope.

## 0018 Untrusted text in the dashboard

Status: Accepted.

Decision: every string from a snapshot or detail is stripped of escape sequences and control characters on ingestion, single-line fields lose newlines, and CLI status output drops control characters. Unreadable data shows as Unknown with its source. A failed refresh keeps the last good snapshot marked STALE.
Consequence: legitimately colored output in the Output tab is shown without color.

## 0019 Quota readings and rework safety

Status: Accepted.

Decision: one quota reading is stored per provider and pool (the source is ADR 0047); readings expire and an expired or missing one is Unknown, never guessed and never blocking. `acp rework` (orchestrator and owner) bumps the ticket generation and requeues only Closed, Failed or Stale tickets; a Reported ticket is still live and must be closed first. Brief text is limited to 32 KB and names to 200 bytes; briefs travel in a private file because tmux rejects commands over about 16 KB.
Consequence: until a reading exists every quota ceiling is inert.

## 0020 Viper config, wire, mockgen, conventions

Status: Accepted. Amends 0010.

Decision: `config.yml` is read with Viper (`KeyDelimiter("::")` so keys like `gpt-5.1` keep dots), defaults loaded first and the user file merged on top: named maps merge field by field at any depth, lists replace. Decode is strict (`UnmarshalExact`, no weak typing), mixed-case keys are rejected, and `AutomaticEnv` is never used so `ACP_TICKET` and friends cannot become config. The component graph is built by google/wire in `internal/app`; mocks come from `go.uber.org/mock`. Both generators are pinned `go tool` directives, `make generate` runs them and `make check-generated` fails on stale output. Conventions: exported declarations first, types and constants in fixed places, no comments in Go files, interfaces only at existing seams, split by job not line count. Color comes from one state-label table, and `NO_COLOR` removes all of it.
Consequence: three new direct dependencies (viper, wire, mockgen) work offline once in the module cache. Generated files are committed and must be regenerated after changing a provider or mocked interface.

## 0021 Releases and install

Status: Accepted.

Decision: releases are static pure-Go binaries (`CGO_ENABLED=0`) for linux and darwin on amd64 and arm64, plus `checksums.txt` and `install.sh`, on GitHub Releases. Pushing a tag `v*` runs one GoReleaser job that builds, attests provenance and publishes; there is no `VERSION` file. (Amended by 0041: a merge with a new CHANGELOG version creates the tag.) CI is a single Linux job with community actions at major versions (macOS is cross-compiled), and `master` takes pull requests only with one required check, `ci-ok`. `install.sh` is POSIX sh, downloads over https, verifies the sha256 before extracting, installs atomically to `~/.local/bin` and never runs `acp setup`.
Consequence: checksums protect against corruption, not a compromised release. Darwin binaries are not run natively in CI. A private repository cannot serve the one-line install, create attestations or enforce rulesets on this plan. A rollback means deleting the release and tag and tagging a higher version.

## 0022 Go only

Status: Accepted (2026-12-15).

Decision: ACP is one Go binary. Python, Textual and every legacy compatibility path are removed, and nothing in the repo or its tests runs Python (`scripts/no-python.sh` guards this). `acp setup` no longer refuses on an old installer's files. Identity tests use a Go helper process.
Consequence: someone with an old Python install must remove it themselves; ACP neither touches nor detects it. History in earlier ADRs stays as written.

## 0023 ACP 0.3 scope

Status: Accepted in a reduced form (2026-12-15).

Decision: 0.3.0 delivers, in order: A and B (in flight: dashboard provider/model/effort/state word; launchable default `review` profile), H (arrow keys), a shared prep ticket, F (`acp version --json`, host CLI versions, install stamp, optional update note), D (`acp config` and `acp roles`, strict validation before atomic 0600 writes), E (opt-in usage collector for Claude, Gemini unverified), C (`acp graph` and a dashboard Graph view from one pure model), then docs and release. Out of scope: cost in currency, a daemon, default network calls, Windows, graph editing, a write-capable Config view.
Consequence: config gains `usage` and `update` keys, so `Generation()` changes and route goldens are regenerated once per schema ticket. Gemini usage, stamp acceptance on Gemini and Cursor, and SS3 arrow handling stay unverified until a real CLI or terminal run.

## 0024 Go structure and naming

Status: Accepted in a reduced form (2026-12-15).

Decision: shared constants, types and helpers move into three flat foundation packages (`internal/constants`, `internal/types`, `internal/utils`), one file per domain, importing only downward. Every `const`, lookup table and sentinel error is SCREAMING_SNAKE_CASE and lives in `constants`; env names, config keys and hook events appear as literals only there. Plain-data types and interfaces live in `types`, except service types with unexported state. The default config moves to `configs/default.yml` with `configs/embed.go`. Files are split by job, with soft ceilings (400 lines, 60 lines per function) reported by an advisory test, and every file with functions gets a sibling test. A package opts into the checks with a `.migrated` marker, so the build stays green during a stepwise migration (config first, scaffold, then packages in dependency order, finishing with `buildinfo` and removing aliases and markers).
Consequence: imports get longer and godoc linters would object to underscores (staticcheck ST1012 flags `ERR_*`; AGENTS.md wins). Residual service types: `dashserver.execRunner`, `dashserver.streamProc` and `dashserver.watchHub` (one shared `acp watch` for every dashboard tab); a migrated package that keeps one lists it here and in `RESIDUAL_SERVICE_TYPES` in `internal/archtest`. Migrated so far (0.5 review): `buildinfo`, `graph`, `update`, `usage`. Cross-cutting refactors become add alias, switch importers, delete alias. Resolved conflicts: methods stay with service types (Go rule), the interface-with-consumer principle survives as "declare only for a current consumer", and name collisions take a domain prefix.

## 0025 CLI registry and in-process tests

Status: Accepted in a reduced form (2026-12-15).

Decision: keep stdlib `flag` (no cobra or kong; 13 flat commands, offline build, no layer without a user). Add a command table in `internal/cli`, one file per command and one line per command, holding name, aliases, group, summary, usage, required role, app mode, flag binder and handler. One boot path opens the app, resolves the caller and enforces the role before the handler runs. Help, `acp help CMD` and `acp completion bash|zsh|fish` are generated from the table. Exit codes (0, 1, 2, 3) become typed errors. End-to-end and PTY tests are replaced by in-process tests with golden files, plus one smoke check of the built binary in CI.
Consequence: adding a command is one file and one table line. Deleting the e2e and PTY tests drops real-binary, escape-handling and timing coverage at CLI level; real tmux stays covered in `internal/terminal/tmux`, the rest is accepted risk. The owner decision is pending.

## 0026 Bot approval after CI

Status: Accepted (2026-12-15).

Decision: `master` requires one approving review, dismisses it on any new push and requires approval of the last push. The `approve` job in `ci.yml` approves a pull request as the GitHub Actions bot only when `ci-ok` succeeded, the PR is from this repository, not a draft and not from Dependabot. It uses the `gh` CLI with `GITHUB_TOKEN`.
Consequence: a green CI run is the review gate, and a new commit re-runs CI and the approval. The owner must enable "Allow GitHub Actions to create and approve pull requests" in the repository settings and apply the ruleset with `scripts/apply-ruleset.sh --yes`. The bot is not a human review.

## 0027 One-command setup with `-g`

Status: Accepted (2026-12-15). Amends 0005 and 0017.

Decision: `acp setup -g` (long form `--global`) installs agents, the driver skill and hooks for every supported host into the real home; `--plan` previews and `--rollback` undoes, both with `-g`. The `ACP_SETUP_LIVE` variable is gone. `acp setup --apply` without `-g` or `--home DIR` refuses and names both. `-g` with `--home` is a usage error. `-g` honours `ACP_INSTALL_HOME`, so tests and `make setup DRY_RUN=1` write only to a scratch directory. `make setup` just builds and runs `acp setup -g`.
Consequence: one command replaces the make-only path. Agents must not run `acp setup -g` against the real home unless the owner asks in the session. Antigravity (`agy`) reads agents from `~/.gemini/agents`, which the Gemini host already writes; its skill and hook locations are unverified (see TODO.md).

## 0028 Opt-in self-update with checksum verification

Status: Accepted in a reduced form (2026-12-15).

Decision: never silently replace the binary in the background. Add `acp update --check` (prints current and latest version with no writes), `acp update` (downloads `acp_<version>_<os>_<arch>.tar.gz` and `checksums.txt` over HTTPS from GitHub Releases matching `.goreleaser.yaml`, verifies SHA-256, backs up the current binary to `.acp.prev` beside it, and atomically replaces the executable in its directory), and a non-installing stale-version report in `acp doctor`. `acp update --check` caches the last result in the state directory for `acp doctor`; there is no background check and no config key (a `update.check_interval` key was added first and removed in the 0.4.0 review because nothing read it). Skip gracefully when offline or on `"dev"` builds, and send only a generic client name and current version with no secrets or personal data.
Consequence: replacement must handle non-writable `~/.local/bin` or cross-filesystem errors, warn or block without `--force` when live workers are running (hooks invoke `$HOME/.local/bin/acp`), and leave `gh attestation verify` manual unless provenance verification is added later.

## 0029 Git hooks and the verify pipeline

Status: Accepted (2026-12-15).

Decision: `.githooks/pre-commit` runs gofmt on staged Go files and `scripts/no-python.sh`; `.githooks/pre-push` runs `scripts/verify.sh fast` (fmt, vet, check-generated, build, unit tests). Both skip when only markdown or docs changed, never run `acp setup`, and never write outside the repo. `make hooks` sets `core.hooksPath`. `make verify` runs ordered named stages from one table in `scripts/verify.sh`, stops at the first failure and prints PASS or FAIL with seconds per stage; `make ci` is an alias. CI keeps one `test` job whose steps mirror the stages. `make ship` verifies and pushes the current branch (never master, never dirty, never forced).
Consequence: local checks match CI, and a push that would fail CI fails earlier. Hooks are opt-in per clone. The race and cmd-race stages stay out of the fast set to keep pushes quick.

## 0030 Repository recreated with a clean history and a protected master

Status: Accepted (2026-12-15).

Decision: the repository is recreated with one clean first commit instead of rewriting history in place. `master` is then protected by a ruleset (`.github/rulesets/master.json`): pull request required, squash merge only, `ci-ok` required, one approval from the CI bot (ADR 0026), stale approvals dismissed on push, last push approved, linear history, no force push or deletion, no bypass. `scripts/apply-settings.sh` sets squash-only merging, branch deletion, Actions permissions and Dependabot security updates. The bootstrap order is in TODO.md.
Consequence: old commit hashes, pull requests and issues are gone. The first commit is the only direct push to `master`; every later change goes through a pull request.

## 0031 CLI help comes from one table

Status: Accepted (2026-12-15). Partly implements 0025.

Decision: one table in `internal/cli` (name, group, arguments, description, usage, example) renders the grouped top-level help, `acp help COMMAND` and `acp COMMAND -h`. Flags and defaults are read from each command's own flag set, so they cannot drift. Help goes to stdout with exit 0; usage errors stay on stderr with exit 2, and an unknown command points to `acp help`.
Consequence: a command without a table entry fails a test. The table also lists commands for `acp completion` (top-level names only, no flags). It does not yet drive dispatch (0025 remains open).

## 0032 Uninstall script and binary-aware rollback

Status: Accepted (2026-12-15).

Decision: `uninstall.sh` (POSIX sh, repo root, also a release asset, no network) prints a plan first and asks for confirmation, requires `--yes` when stdin is not a terminal, and makes no change with `--dry-run`. It validates every path against an allow-list (binary, `.acp.*` leftovers, the config and state directories; never `/`, `$HOME`, `..` or symlinks), delegates host cleanup to `acp setup -g --rollback --generation 0`, stops only the `tmux -L acp` server, removes the binary, and keeps config and state unless `--purge` is given. A missing binary exits 1 with "nothing to roll back". Rollback itself treats `.local/bin/acp` specially: it is exempt from drift checks, removed or restored only while its hash still matches what setup recorded, and otherwise left alone and reported, because `install.sh` replaces it. `acp setup -g` also refreshes an updated binary instead of reporting a conflict, and rolling back at generation 0 is a successful no-op.
Consequence: uninstall and rollback no longer fight over the binary: rollback cleans hosts, the script removes the binary. Hook and config files still keep drift protection.

Accepted limits (0.4.0 review): the checksum file comes from the same release as the archive, so it proves integrity, not authenticity; `gh attestation verify` stays manual. `ACP_UPDATE_LATEST_URL`, `ACP_UPDATE_BASE_URL` and `ACP_UPDATE_BIN` redirect the download and the target for tests and mirrors; they are operator environment, never worker input, and must be https (http only to localhost). Pre-release tags order before their release (`v0.4.0-rc1` < `v0.4.0`).

## 0033 Config editing, effective view and usage collector

Status: Accepted (2026-12-16), from the 0.4.0 review.

Decision: `acp config set KEY VALUE` rewrites `config.yml` from the parsed map, so YAML comments are not kept and keys are sorted; the result is validated before an atomic 0600 write. A key path splits on `.`, or on `::` when it contains one, so `models::gpt-5.1` reaches a name with a dot (the same delimiter the loader uses). `acp config show --effective` prints the merged ruleset with the real config key names (`Ruleset.EffectiveYAML`) and round-trips through `Parse`. The usage collector (`usage.enabled`, default off) reads local Claude and Gemini transcripts only, counts lines inside the last 24 hours (by line timestamp when present, else by file time), counts a Claude message id once, and reports tokens only unless the operator sets `window_tokens`, then a percent. The dashboard recomputes it at most once a minute (`USAGE_REFRESH`), not on every 2 second snapshot. Usage is shown in the Config view; it does not feed quota severity.
Consequence: operators who keep comments should edit the file with `acp config edit`. Percent is as good as the operator's `window_tokens`; vendor plan limits are not read. Transcript formats are unverified against real Gemini files.

## 0034 Dependency graph has one layering function

Status: Accepted (2026-12-16), from the 0.4.0 review.

Decision: `graph.Build` is the only place that computes dependency layers. The dashboard receives `Ticket.Layer` in its snapshot instead of repeating the algorithm, because `tui` imports foundation only. `Build` strips control characters from names, roles and providers with `utils.Safe`, so text, layers, Mermaid, DOT and JSON never carry terminal escapes from ticket text. DOT output escapes backslash and quote once.
Consequence: a new snapshot field must also be copied in `tui` sanitizing (a test covers `Layer`).

## 0035 Convention tests scope and the 0.5 review fixes

Status: Accepted (2026-12-15), from the 0.5 whole-codebase review.

Decision:
- AGENTS.md named seven `internal/archtest` checks that did not exist (`TestImportDirections`, `TestConstantsLiveInConstantsPackage`, `TestTypesLiveInTypesPackage`, `TestConstantsAreScreamingSnake`, `TestStringKeysAreConstants`, `TestEveryGoFileHasSiblingTest`, `TestSizeReport`). They now exist. Import directions and the env-name, config-key and hook-event literal rule apply to the whole repository; the layout rules (constants, types, SCREAMING_SNAKE, sibling tests) apply to the foundation packages and to packages with a `.migrated` marker, as the stepwise migration in 0024 intends. 40 legacy files without a sibling test are the migration backlog, not failures. `TestSizeReport` only logs.
- `buildinfo`, `graph`, `update` and `usage`, which AGENTS.md said were born migrated, are migrated: their types are in `internal/types/<domain>.go` (prefixed `Graph*`, `Update*`, `Usage*`, `BuildInfo`), their constants in `internal/constants/<domain>.go`. `internal/constants` is split by domain (`env.go`, `exit.go`, `hook_events.go`, `update.go`, `usage.go`). The unused `types.EnvFunc` is gone. `cli.Exit*` alias `constants.EXIT_*`, so there is one table of exit codes. Other packages stay unmigrated: moving them is mechanical churn with no defect behind it.
- Reconcile reads the Running tickets (and their attempts) before it takes the terminal inventory and only blocks a ticket that was already Running, with the same attempt, then. A ticket launched by a concurrent `launch` or `tick` while the inventory ran was wrongly blocked before.
- A worker that runs `acp role driver` before its launch is recorded gets the ticket's session `run-<ticket>`, found by the attempt ID stored at reservation. Before, it got `run-<attempt>`, and `acp report` was refused for its own ticket. This was the cause of the `TestFullFlowWithGenericProvider` flake. `task.SessionID` builds the name from `constants.SESSION_RUN_PREFIX`, which `session` and the dashboard also use.
- One `utils.WriteFileAtomic` (temp file in the same directory, write, chmod, fsync, rename, fsync the directory; a filesystem that rejects directory fsync with EINVAL or ENOTSUP is not an error) replaces four copies in `config`, `install` and `update`, none of which synced. Install state directories are created 0700.
- `acp update` refuses any redirect from https to another scheme and checks every redirect target with the same https-or-loopback rule, also for a caller-supplied client.
- The dashboard `View` no longer reads the clock: the age shown comes from the last tick or snapshot time held in the model. Action error notices are sanitized like every other string.
- A relative `XDG_CONFIG_HOME` or `XDG_STATE_HOME` is ignored, as the XDG Base Directory spec requires; a relative `ACP_HOME` is made absolute so hooks running elsewhere open the same ledger.
- `install.sh` and `uninstall.sh` run everything from a `main` function called on the last line, so a download cut short by the network runs nothing (`scripts/test-truncation.sh`).
- CI and release: `actions/checkout` runs with `persist-credentials: false`; the release job does not restore the Go cache (a cache written by another ref could reach a release build); GoReleaser is pinned to v2.20.6 instead of `~> v2`; CI runs the `cmd-race` and `setup-dry-run` stages so it matches `make verify`.

Consequence: a convention named in AGENTS.md is now enforced, and adding a `.migrated` file opts a package into all of it. Actions stay on major tags (0021) and are kept at the latest major: the owner decided on 2026-12-18 not to pin commit SHAs, accepting that a moved tag changes what CI runs (GitHub's hardening guide recommends SHAs). A worker that daemonizes itself so that its parent becomes a session subreaper (for example `systemd --user`) could enroll that subreaper as an orchestrator; this is part of the heuristic identity limit of 0015 and is unverified on a desktop session.

## 0036 Agent activity state and blocking launch

Status: Accepted (2026-12-16, merged in #4), from the review of CLI Agent Orchestrator (CAO) ideas.

Decision: every live ticket (Running, Reported, Uncertain) carries an activity state, `working`, `idle`, `waiting_input` or `unknown`, shown in `acp state` (human and `--json`, field `activity` with `state`, `source`, `heuristic`, `since`) and in the dashboard (word and color from one `activityLabels` table, `~` marks a heuristic, hidden in Agents rows narrower than 44 columns, always in the detail pane). The source of truth is the provider's own hook events: `acp setup` installs Claude `UserPromptSubmit` (turn-start, working), `Stop` (turn-end, idle) and `PermissionRequest` (needs-input, waiting_input), and `acp hook claude turn-*` records the latest reading per ticket in a new `activity` table (schema v6). The installed turn hooks end in `|| true`, because exit 2 blocks a prompt or a permission in Claude and an older `acp` answers an unknown event with exit 2. The hook exits at once when `ACP_TICKET` is unset, gives up after 2 seconds, and otherwise attributes the event only through process evidence: the caller must resolve to the ticket's `run-` session with the ticket's current attempt, so the environment never chooses the ticket and a stale attempt is ignored. Only when no hook reading exists for the current attempt, and only for an adapter that has a hint (Claude today), does ACP read the pane (`Host.Read`: the visible screen plus 40 lines of scrollback, at most 16 panes per snapshot), strip escapes and control characters, cap it at 8 KB, never store or log it, and ask the provider adapter for a hint. That hint is labelled `heuristic` and can only be `waiting_input`, from two real Claude 2.1.348 captures (the `↑/↓ to navigate` footer and a `❯ 1.` numbered choice); idle and working are never guessed from text. Activity never moves a ticket's state and never triggers a kill. `acp launch --wait [--timeout D]` (default 30m) polls the ledger, running reconcile and admission each second like `acp tick`, until the ticket is Reported, Closed, Failed, Dropped, Blocked or Stale, then prints the last report; exit 0 for Reported or Closed, 1 for the others and for a timeout, 3 when the ticket is still queued at the timeout. The worker keeps running after a timeout.
Consequence: a stuck worker (an onboarding, login, trust or permission dialog) is visible without opening its pane, and an orchestrator can run sequential steps without a polling loop. Existing installs need `acp setup -g` again to get the turn hooks; until then Claude workers show the pane hint or `unknown`. The hooks fire in every Claude session on the machine, at a cost of one short `acp` process per prompt and per turn end that does nothing without `ACP_TICKET`.

Accepted limits: the hook path is covered by unit tests in `internal/cli` that resolve the caller through process evidence, but was not run with a logged-in Claude worker (no Claude login here); event names and payloads follow the vendor hook reference. `waiting_input` stays until the next turn event after a permission is granted, and an interrupted turn (Esc) stays `working`; the `Interrupt` (v2.1.335+) and `StopFailure` events were left out because a Claude older than an event opens a warning dialog for an unknown hook event (vendor hook reference, `PreSkillShellCommand` note), which would stall an unattended worker; `UserPromptSubmit`, `Stop` and `PermissionRequest` carry no minimum version in that reference. A `claude` started inside the worker (for example from its Bash tool) inherits the worker's process ancestry, so its turns count as the worker's. `--wait` prints evidence only for a Reported or Closed ticket, because report events carry no attempt. Gemini, Codex, Cursor and generic commands show `unknown`: their turn hooks and screens are unverified here. Not adopted from CAO: a daemon or event bus, pane text as the source of ticket state, auto-relaunch, and, at the time, message delivery into a running pane (`acp send`, since built under 0040), which CAO needs paste framing, submit confirmation, per-terminal locks and dialog guards to make safe (its `docs/inbox-delivery.md`); that waits for activity readings proven on real workers. A herdr backend waits for a herdr install to test against; CAO starts herdr agents by typing a command into a pane shell (`pane run`), which ADR 0016's argv rule forbids, so an adapter must first find a way to start a process with an argv array.

Addition (0.6.2): `acp launch --wait` also ends when the worker is waiting for input: at once on a hook reading newer than the wait, and after three consecutive polls on a reading guessed from screen text. It exits 1 and prints the worker's screen. Worker permissions are unchanged: ACP surfaces the question and a human answers it. Limit: a second wait started while the first prompt is still unanswered sees only a reading older than itself and runs to its timeout.

## 0037 Test data lives in the root testdata folder

Status: Accepted (2026-12-16), owner decision.

Decision: all test data (fixtures, golden files, PTY captures, hook payloads) lives under one `testdata/` folder at the repository root, at the path of the package that uses it: `testdata/cmd/acp/`, `testdata/internal/cli/`, `testdata/internal/config/`, `testdata/internal/provider/claude/`, `testdata/internal/tui/`. A test reaches its folder through a `TESTDATA` constant holding the relative path from the package (`../../testdata/internal/tui`); `-update` writes goldens there. `internal/archtest` fails on a `testdata` directory anywhere else (`TestTestDataLivesInTheRootFolder`) and on a file whose folder does not mirror an existing package path (`TestTestDataFoldersMirrorAPackage`). This supersedes the "`testdata/` beside the code" part of the sibling-test rule in AGENTS.md section 8; tests themselves still sit beside the file they test, because Go needs them in the package. New behavior is covered by unit tests in its package; no new end-to-end tests are added. The two end-to-end tests written for 0036 (`cmd/acp/activity_e2e_test.go`, `cmd/acp/launch_wait_e2e_test.go`) were removed; their cases are in `internal/cli/hook_activity_test.go` and `internal/cli/launch_wait_test.go`. The existing `cmd/acp/e2e_test.go` and `pty_test.go` stay.

Consequence: one place to find and review test data, and a fixture is never shipped by accident beside code. The cost is a relative path in each test that must change if a package moves (the mirror check catches a missed move). The root folder keeps the name `testdata`, so `go build`, `go vet` and `./...` patterns still ignore it. Real tmux, process ancestry and the built binary are no longer exercised for new features; the existing e2e and PTY tests still cover launch, report, close, rework and the dashboard keys.

## 0038 Lean pull-request CI

Status: Accepted (2026-12-16), owner request to cut Actions cost.

Decision: on a pull request, CI runs only for non-draft pull requests (`opened`, `synchronize`, `reopened`, `ready_for_review`) and leaves out `cmd-race`, the `go test -race -count=3 ./cmd/...` flake check, which took 2m08s of a 3m52s run. Every other stage still runs on each push to a pull request: fmt, vet, check-generated, tidy, build, `race` (all packages once, `cmd/acp` included), scripts and setup-dry-run, plus GoReleaser and actionlint when release files change. A push to `master` and a manual run add `cmd-race`. The three bookkeeping jobs (`changes`, `ci-ok`, `approve`) run on `ubuntu-slim`, the 1-vCPU hosted Linux runner (a container, 15-minute job limit, $0.002 a minute against $0.006 for the 2-core `ubuntu-latest`); each is billed as a whole minute, so they cost a third as much there. The test job stays on `ubuntu-latest` and times out at 15 minutes: on `ubuntu-slim` it was measured at vet 6m10s (5s on 2 cores), race 4m54s (49s) and hit the 15-minute limit before finishing, so a 1-core test run costs more in total, not less. Superseded runs on a branch are cancelled, docs-only changes skip the test job, and no macOS or Windows runner is used. The release workflow stays on `ubuntu-latest`: it runs once per tag and GoReleaser cross-builds six archives. `scripts/test-ci.sh` (in `make test-scripts`) fails if these rules are undone. This narrows the part of 0035 that made CI run `cmd-race` on every pull request.

Consequence: a pull-request run drops from about 4 minutes to under 2 minutes of 2-core time plus three 1-core bookkeeping minutes. CI still runs on pull requests, because the `master-protection` ruleset requires the `ci-ok` check and an approval that the `approve` job gives only after `ci-ok` passes; running CI only after merge would leave every pull request unmergeable unless the owner removed both rules, and broken code would reach `master` before anything ran. A flaky timing test can now first fail on `master`; the fix is a pull request, as for any other failure. The repository is public, so standard GitHub-hosted runner minutes are free and do not draw on the plan's included usage (GitHub Actions billing docs); the saving matters if the repository goes private, where the Free plan's included $12 a month buys about 2,000 Linux minutes and macOS costs about 10 times as much per minute. Rejected: a self-hosted runner (free minutes, but on a public repository any fork pull request could run code on the owner's machine, and the owner would maintain it), larger runners (more cores cost more per minute), and running CI only after merge (above).

## 0039 Coverage floor and Codecov

Status: Accepted (2026-12-16), owner request for coverage reporting and leaner tests.

Decision: the `race` stage of `scripts/verify.sh` also writes a statement coverage profile (`-covermode=atomic`, `bin/cover.out`), so coverage costs no extra test run. A new `cover` stage, `scripts/cover-check.sh`, sums it without generated code (`*mock/` packages, `wire_gen.go`) and fails below the floor, which it reads from the project `target` in `codecov.yml`: one number for both. The floor is 77%, the target set by the 0.5 review; coverage was 85.7% when it was set. A separate workflow, `coverage.yml`, runs only on pushes to `master` (and by hand): it measures `./internal/...` without `-race`, applies the same floor, and uploads with `codecov/codecov-action@v7` (major tag, as 0021 pins every action) using GitHub OIDC (`id-token: write` on that job only), so there is no stored token, and `fail_ci_if_error: false` keeps a Codecov outage from failing it. The upload first sat in `ci.yml`, and that workflow then failed to start at all (GitHub reported `startup_failure` with no jobs), so `ci-ok` never reported and nothing could merge. The cause was not visible from here (the Actions policy API is not reachable); an action outside the repository's allowed list is the likely one. Keeping the third-party upload out of `ci.yml` means it can never block a merge again; `scripts/test-ci.sh` fails if `ci.yml` mentions Codecov. Codecov's own statuses are advisory; the ruleset requires only `ci-ok`. The README carries the CI and coverage badges.

Test speed and redundancy: the dashboard test driver ran every Bubble Tea command to completion, including the text cursor's 530 ms blink timer, once per typed key; it now drops a command that has not returned within 50 ms, which only timers do (`internal/tui` 26 s to 11 s under `-race`). The end-to-end rig built the `acp` binary once per test; `TestMain` builds it once (`cmd/acp` 45 s to 31 s, the three-pass flake check 130 s to 91 s, and a sixth of the CPU time). `TestPreviewWritesNothing` and `TestSetupPlanApplyRollbackOnScratchHome` were removed from `cmd/acp`: `TestPreviewWritesNothingInProcess`, `TestSetupApplyIsIdempotentAndRollsBack` and `TestSetupGlobalWritesOnlyTheResolvedHome` in `internal/cli` check the same behavior and more. The other end-to-end tests stay: they are the only check of role enforcement through real process ancestry and of the binary's exit codes.

Consequence: coverage is visible on every push to `master` and cannot drop below the floor without a red `ci-ok`. The owner installs the Codecov GitHub App on the repository once and, if the Actions policy restricts actions, allows `codecov/codecov-action@*` (TODO.md); until then `coverage.yml` may fail on `master`, which blocks nothing. Running the end-to-end tests in parallel (`t.Parallel` in the rig) cut them to 10 s but made `TestFullFlowWithGenericProvider` fail in two of three passes: the generic worker never reported, and once its terminal was reported lost right after launch. They stay sequential until that is understood (TODO.md).

## 0040 acp send delivers at an idle turn

Status: Accepted (2026-12-16), owner request to build every CAO candidate that passed review.

Decision: `acp send [--json] TICKET MESSAGE` lets the ticket's owning orchestrator redirect a running worker without killing it. The message is validated (one line of printable UTF-8, no control or bidi-override characters, at most 4 KB) and stored in a new `messages` table (schema v7, pruned with its ticket) as `pending` for the ticket's current attempt. There is no daemon: `acp send`, `acp tick` and the `acp launch --wait` loop each run one delivery pass. A pass takes, per ticket, the oldest pending message and asks the pure rule `monitor.Delivery`: deliver only when the ticket is Running or Reported and the last hook reading for this attempt is `idle`; fail the message when the ticket has ended or been relaunched; otherwise wait. Pane hints never allow delivery. Claiming the message (`pending` to `sending`, compare-and-set) and marking the worker `working` (event `message`) happen in one transaction, so concurrent passes cannot deliver twice and a second message waits for the next idle turn. The terminal write happens outside the transaction; the result is recorded as `delivered` or `failed` with ticket events `message-queued`, `message-delivered` and `message-failed`. A failed send, including a timeout where the text may have reached the pane, is never retried. A send that failed before the text could reach the pane puts the worker back to `idle` (with the claim time, so a newer hook reading wins), so the next message is not held behind a turn that never started; a timeout keeps it `working`.

The tmux host now sends text as a bracketed paste: `load-buffer` reads the text from stdin into a buffer named for the attempt, `paste-buffer -p -d` pastes and deletes it (a failed paste deletes the buffer too), and Enter follows after 200 ms. Text never reaches tmux argv (`TestSendTextTravelsOnStdinAsABracketedPaste`). Delivered text is prefixed `[acp message from your orchestrator] ` so the worker can tell it from a human.

`internal/terminal/terminaltest.Contract` holds the host contract (a launched terminal appears in the inventory with its birth, sent text appears in a read, a forged birth gets `ErrIdentity`, a killed terminal is not alive and gets `ErrGone`), and both the fake and the tmux host run it. A herdr adapter must pass the same function.

Consequence: CAO's delivery failures are covered by design and tests: a message never answers a dialog meant for a human (#896), because `waiting_input` and pane guesses never allow delivery; a message is never delivered twice (#406), because of the claim and the no-retry rule; a swallowed Enter (#78) leaves the worker shown as `working` with the text in its input box, and further messages wait. Accepted limits: delivery waits for the next `acp send`, `acp tick` or `--wait` pass, so an idle worker can wait until the orchestrator acts; a process killed between the claim and the finish leaves its message `sending` for good, and a pass that cannot record one result stops without sending the rest of its batch (they stay `sending`); both need a crash between two short transactions and are not retried by design; the 200 ms pause before Enter and the bracketed paste are unverified with a logged-in Claude (none here), so a swallowed Enter is possible and shows only as a worker that stays `working`; workers without turn hooks (every provider but Claude today) never receive messages, and their messages stay pending until the ticket ends. A herdr backend stays blocked: herdr is not installable here, and it starts agents by typing a shell string (`pane run`), which ADR 0016 forbids.

## 0041 A merge with a new CHANGELOG version cuts the release

Status: Accepted (2026-12-16), owner request: a merge, not a hand-pushed tag, should ship a release.

Why releases were manual: under 0021 the release workflow ran only on a pushed `v*` tag, and nothing created one, so #3 and #4 merged and no 0.5 release followed. A tag created inside another workflow with the default `GITHUB_TOKEN` would not have helped either: GitHub does not start workflows for events caused by that token, so a separate "tag on merge" workflow cannot trigger the tag-driven release.

Decision: `release.yml` also runs on every push to `master` (and by hand). A run by hand on any branch but `master` releases nothing, so unmerged code cannot be tagged. Its `version` job, on the 1-core runner, runs `scripts/release-version.sh CHANGELOG.md <tags>`: the version is the newest `## [X.Y.Z] - date` heading (the `[Unreleased]` heading has no date and is skipped). If `vX.Y.Z` already exists it prints nothing and the workflow stops; a version that is not `X.Y.Z`, or that is below the latest tag, fails the job. Otherwise it creates the tag on the merged commit through the REST API (`contents: write`, no stored credentials, `persist-credentials: false`), and the `release` job in the same workflow checks the tag out and runs GoReleaser and the provenance attestation exactly as before. Because both jobs are in one workflow, nothing depends on a token-created tag triggering anything. A hand-pushed `v*` tag still runs the `release` job, and the tag created by the workflow does not start a second run. If GoReleaser fails after the tag exists, re-running the workflow finds the tag and does nothing; run the workflow by hand on the `vX.Y.Z` tag instead, which goes straight to the `release` job. The concurrency group `release` never cancels a run in progress. `scripts/test-release-version.sh` covers the version rule and `scripts/test-ci.sh` the workflow shape.

Consequence: to release, a pull request moves its CHANGELOG entries from `[Unreleased]` into a new `## [X.Y.Z] - date` section; merging it publishes the release. Ordinary merges release nothing, which keeps versions deliberate (SemVer needs a person to choose major, minor or patch). Each merge costs one short 1-core job. No repository setting or secret is needed: the workflow-level token gets `contents: write` only in the two jobs, and the ruleset protects `master` only, not tags. Merging itself stays with the owner while Claude sessions cannot set the squash commit's author email (GraphQL is not reachable from them and the REST merge endpoint has no author field); turning on auto-merge in the repository settings would let a session queue a squash merge.

## 0042 The Agents pane is a tree of sessions and tickets

Status: Accepted (2026-12-16), owner request.

Context: the Agents pane was built from tickets only and hid finished ones, so orchestrators, which exist only as rows in `sessions`, were invisible.

Decision: orchestrator is a role like any other. The dashboard snapshot carries every enrolled session, and the Agents pane nests tickets under the session in their `owner`, to any depth. A session belongs to a ticket when its attempt is the ticket's attempt, or when its id is the ticket's `run-` id (which keeps it attached between a rework and the next reservation); it then merges into that ticket's row. Tickets in an ownership cycle go to top level. All tickets show, finished ones included; queued and stale ones stay in the Queue pane unless they are the parent of a shown row. Liveness uses the existing process evidence and is computed in the `Source`: an external session is live while its pid still has the recorded birth, a managed one while the terminal inventory holds a live pane with that birth and the session's attempt. If the inventory cannot be read, or a birth lookup fails with anything other than `proc.ErrGone`, the session shows `unknown` rather than a guessed `ended`; `internal/proc` still reports most read failures as `ErrGone`, and those show `ended`. Session rows are display only: they cannot be selected, so fail and drop cannot target them.

Consequence: finished tickets and their `run-` sessions accumulate until the ticket is pruned, and external sessions (`ext-*`) are never pruned. Since 0.5.3 (owner request) the pane hides finished tickets and childless `ended` sessions by default; `a` shows them and a filter searches them. Live branches sort first and `/` narrows the tree. Session rows have no detail view.

## 0043 Claude workers can read their brief and report

Status: Accepted (2026-12-16), owner request after a real launch.

Context: the brief is outside the project folder, so every Claude worker stopped on a permission prompt before starting, and `read_only` workers in plan mode could not run `acp report` and waited on the plan approval dialog.

Decision: the Claude adapter adds one allow rule for the ticket's brief file, `Read(//<absolute path>)`, with no wildcard or directory rule. The rule is omitted when the path is not absolute and clean, is not valid UTF-8, or contains whitespace, a control character or one of ``,()*?[]{}\``. `read_only` launches in `default` mode with `--disallowedTools Edit Write NotebookEdit`; its only allow rules are `Bash(acp *)` and the brief. `--disallowedTools` is in `RequiredFlags`.

Consequence: a state directory whose path has such a character (a space, for example) still gets the prompt. `read_only` is no longer backed by plan mode: Bash stays available, and commands other than `acp` are governed by Claude's permission prompts and the operator's own allow rules. The mode, the rule syntax and the tool removal follow the vendor docs and were not verified on a live worker when this was written.

## 0044 Everything ACP owns lives in ~/.acp

Status: Accepted (2026-12-16), owner request: "i mean literally ~/.acp all things must be here only".

Context: config lived in `${XDG_CONFIG_HOME:-~/.config}/acp`, the ledger, briefs, setup state and update cache in `${XDG_STATE_HOME:-~/.local/state}/acp`, and `ACP_HOME` split into `config/` and `state/`. The owner wants one folder.

Decision: the root is `~/.acp` (`$ACP_HOME` when set, made absolute), flat: `config.yml`, `roles/`, `acp.db` (+`-wal`, `-shm`), `briefs/`, `install/go/`, `update-check.json`. `XDG_*` no longer moves anything. A scratch setup home (`--home`, `ACP_INSTALL_HOME`) keeps its state in `<home>/.acp/install/go`, falling back to an existing `<home>/.local/state/acp/install/go`. Unchanged: the `acp` binary location and the files setup writes into other tools' folders. Migration is tried only at the start of commands that change ACP data (`role`, `launch` without `--preview`, `report`, `close`, `send`, `rework`, `tick`, `tui`, `config init|set|edit`, `roles add|edit`, `quota record`, and `setup` without `--home`, `--plan` or `--dry-run`). It is never tried by `hook` (which runs on every agent turn) or by read-only commands, which keep using the old folders until such a command moves them. It never runs under `ACP_HOME` or `ACP_INSTALL_HOME`, and only when `~/.acp` is absent and `~/.config/acp` or `~/.local/state/acp` (or the same under an absolute `XDG_*`) exists. An old folder that is a symlink is resolved and its target copied. The copy goes into a `~/.acp-migrate-*` sibling: the ledger first (`acp.db` and `-wal`, re-copied until their size and mtime hold still, never opened in place; `-shm` is rebuilt), checked with `PRAGMA quick_check` and opened there to refuse while any ticket holds capacity (`task.State.HoldsCapacity`: reserved, running, reported, uncertain, blocked), then the config and state trees with modes kept. Symlinks inside them are recreated; a relative target that leaves its tree is rewritten to the absolute path it named. Then a byte comparison, which also checks every link resolves to the same content; if the old ledger's size or mtime changed meanwhile the copy is dropped, otherwise one `rename` makes it `~/.acp`. A lost race (another process renamed first) removes its own copy and uses the winner's. Any failure removes the copy, prints the reason on stderr and the command carries on with the old folders, so a refused move never strands live workers. The old folders are never modified or deleted; `uninstall.sh --purge` removes `~/.acp` and any old folders it finds, and under `ACP_HOME` only ACP's own entries (then the directory if empty), refusing when the directory holds neither `acp.db` nor `config.yml` (old layout: `state/acp.db`, `config/config.yml`). The ledger stores no ACP paths and the setup manifest stores paths relative to the home, so nothing inside the copy needs rewriting.

Consequence: an existing `ACP_HOME` with the old `config/` and `state/` split is not migrated; move its contents up one level by hand. A process that resolved the old paths before the move and keeps running (an open dashboard, `launch --wait`, an older `acp`) keeps writing to the old ledger after the rename; those writes are not carried over. The same holds for a short command (a `hook`, `status` or `report` from an older binary) that resolved the old paths just before the rename and writes just after it: the ledger re-check before the rename cannot see a write that has not happened yet, so that write lands in the old ledger only. Closing every ticket first keeps this window to hooks and read-only commands. A refused move is retried, with a fresh copy of the ledger, by every command until the live tickets end. `uninstall.sh` now ignores a relative `XDG_*`, as `acp` does; it still refuses a relative `ACP_HOME`.

## 0045 acp completion installs when run on a terminal

Status: Accepted (2026-12-16), owner request: `acp completion zsh` should install itself.

Decision: when stdout is a terminal, `acp completion SHELL` installs; otherwise, or with `--print`, it prints the script as before. zsh and bash get the script in `completions/` under ACP's state root and one marked block in the rc file that sources it. fish gets `fish/completions/acp.fish` under its config directory, the only place it autoloads from. `uninstall.sh` removes the files and terminated blocks, and leaves a fish file without acp's header alone.

Consequence: this is a command that edits a shell rc file without asking first; it prints every path it changed. On a machine not yet moved to `~/.acp` the script lives in the old state directory and the block points there; run `acp completion SHELL` again after the move.

## 0046 The dashboard is one list with named screens

Using the dashboard showed the three-pane layout did not answer the questions it exists for. Two thirds of the width was a detail pane that was usually empty, the graph and config views were reachable only through keys listed in the help box, sessions were process ids, and whether ACP was installed into an app was one cryptic line.

- Four screens are named on the first line: Agents, Graph, Setup, Config (`1` to `4`, or Tab).
- Agents is one full-width tree. Status filters (Active, Done, Dropped, Failed, All) are on screen and switch with the arrow keys; they supersede the Queue pane and the show-finished toggle. Details open on Enter, beside the list at 150 columns or more and full screen below that.
- The tree shows agent processes that run on the machine without an ACP role (`session.Manager.Agents`: known agent binaries, outermost process only, managed workers excluded), and the sub-agents recorded by hooks under the session or ticket that started them.
- The operator gives such an agent a role with `R`. This is a second way to create a session besides `acp role`, so it keeps the same limits: only `orchestrator` or `driver`; the pid must still have the start time that was listed; it must be a known agent binary; neither it nor the dashboard process may be inside a managed worker (`session.Manager.Assign`). Removing a role deletes the session rows for that process; its tickets stay and show at the top level.
- Setup reads the installed files per host (`install.Layout.Apps`) and only reports. It never writes; it names the command to run.
- Accepted limits: the process scan runs on each snapshot (`ACP_AGENT_SCAN=off` disables it, which the PTY tests use); the working folder of a process is read on Linux only; a sub-agent is shown as running only if its start hook fired.
- The Graph screen draws boxes left to right: owning agent, then tickets, then their dependents (one orchestrator at a time since 0049). A ticket with several prerequisites is drawn after each of them, expanded once and marked `(also above)` afterwards, so no edge is dropped and no subtree is duplicated. Layers still come from `graph.Build` (ADR 0034).

## 0047 Quota is read from each agent tool

Status: Accepted. Supersedes manual recording from 0019.

Decision: there is no manual quota input. ACP reads what each tool already knows about itself, into the same `five_hour` and `seven_day` pools:

- Claude Code: `cachedUsageUtilization` in `~/.claude.json` (or `$CLAUDE_CONFIG_DIR`). Claude refreshes it rarely, so a reading older than 10 minutes is refreshed by running `claude -p /usage --output-format json --no-session-persistence`, which makes no model call.
- Codex: `rate_limits` on the newest `token_count` event in `$CODEX_HOME/sessions/**/rollout-*.jsonl`. File read only.
- Antigravity (provider adapter `gemini`, off by default): nothing is on disk, so `agy -p /quota --output-format json`.
- Grok: `grok usage --json` prints the plan's weekly figure (`usedPercent`, `resetsAt`, `period: weekly`); it is stored in the `seven_day` pool. Grok runs under the generic adapter, so a provider opts in with `quota_source: grok`; a reading with a partial failure or any other period is ignored. `grok usage SESSION_ID` also prints tokens and model for one session (used later for cost, 0055).
- Cursor: no local data or usage command is known, so there is no reading. `cursor-agent` has no usage command (checked 2026-12-18).

`acp quota`, `acp tick`, `acp launch` and the dashboard (in the background) refresh. Each command runs at most once per 10 minutes across processes (a stamp file in `~/.acp/quota`), from that directory, with a 20 second timeout; a failure keeps the previous reading. A reading is stamped with the tool's own time and expires at the window's reset time. A provider's ceiling compares against the higher of its two windows.

Consequence: this narrows the "no default network calls" rule from 0023: ACP makes no request itself and reads no credentials, but it starts the two tools above, which do. None of these formats is a documented interface; a change shows up as a missing or ageing reading, never as an error. The Codex reader is tested against fixtures only. Rows written by the old `acp quota record` are not read.

## 0048 max_sessions counts only ACP workers

Status: Accepted.

Decision: a provider's `max_sessions` is compared with the tickets ACP holds for it (reserved, running, reported, uncertain, blocked). Agent sessions the operator opened by hand are not counted.

Why: counting every `claude` process on the machine meant that a few open terminal windows kept every ticket queued indefinitely.

Consequence: load on the whole account is not limited by this number. That is what `quota_ceiling_pct` (0047) is for.

## 0049 The Graph screen shows one orchestrator at a time

Status: Accepted. Refines 0046.

Decision: the Graph screen draws the tickets of one orchestrator, chosen with `[` and `]` (the title reads `Graph 2/3: pid 200 blog`). An orchestrator is the session that owns a ticket, directly or through a worker (`run-<ticket>`); tickets with no owner form a last entry, `no orchestrator`. A prerequisite that belongs to another orchestrator is not drawn as an edge in this graph; the box still says `waits for <name>`.

The arrow keys select a box, the view scrolls to keep it on screen, and Enter opens the same details as the Agents screen beside the graph (Esc closes them). `/` searches every orchestrator by id, name, role, app, model, reason, scope and state, and selects the first match. The graph has its own selection, so a finished ticket that the Agents filter hides can still be opened.

Why: with every ticket in one picture, a second orchestrator's tickets were interleaved with the first's and finished work pushed live work off screen. The only way to see what happened in a box was to leave the graph.

Consequence: the report text is not loaded for the graph; the Output tab shows it for ended workers. A dependency across orchestrators is visible only as text.

## 0050 Graph columns, ID prefixes and the READY state

Status: Accepted. Refines 0049.

Decision: when a graph node has four or more childless children, they are drawn in a grid (at most four columns, fitted to the width left at that depth, boxes 34 columns wide) instead of one stacked column; only the first box of each grid row carries the arrow. A ticket argument accepts the start of an ID when exactly one ticket matches; the exact ID always wins and an empty argument matches nothing. `reported` has its own word and color (READY) because it is the state that needs the owner, and dropped tickets use a muted color.

Why: eight independent tickets took eight stacked boxes, pushing dependency edges off screen. Ticket IDs are 10 random hex characters (40 bits, so a collision is not a practical risk), but nobody types them in full. A reported ticket looked like a queued one.

Consequence: ID format and storage are unchanged, so old ledgers load. The arrow keys walk the grid in reading order. `acp graph` text output is still ordered by ID within a layer.

## 0051 The Status tab shows the task and the report

Status: Accepted. Refines 0046.

Decision: opening an agent loads its detail on the Status tab as well, once per ticket (not on every refresh). The detail carries the brief text (capped at 1200 characters) and the last `report` event, and the Status tab shows them under Task and Report, plus Took (updated minus started) for finished tickets.

Why: the tab listed state, model and scope but not what the agent was asked or what it said, so finding out meant reading the ledger by hand.

Consequence: the detail load also reads the worker terminal once, as the Output tab does; the 2 second refresh does not repeat it on the Status tab.

## 0052 Ticket IDs are internal; tickets are addressed by name

Status: Accepted. Supersedes the ID-prefix part of 0050.

Decision: a new ticket gets a UUIDv7 as its ID (48-bit millisecond time, version 7, random rest), so IDs sort by creation time. People never type or see it. The ticket's name is the handle: `--name` is reduced to a lower-case slug (`Fix Bug!` becomes `fix-bug`), a repeated name gets `-2`, `-3`, and no name uses the role. `status`, `report`, `close`, `rework`, `send` and `launch --after` resolve an exact ID first, then a name; two tickets with one name resolve to the only live one, otherwise the command says how many match. The dashboard (list, graph titles, detail title, drop modal), `acp status`, `acp graph` text and the command messages show names; the graph box title is the role. `--json` keeps the ID, and `ACP_TICKET` still carries it to workers.

Why: a 10 character random hex ID could not be read, remembered or typed; a UUID prefix is useless because the first 48 bits are a timestamp. Names are already what every row shows.

Consequence: no migration. Old `T…` tickets keep their IDs and their possibly repeated or empty names (an empty name shows the role). The attempt ID is no longer shown on the Status tab. Anything that parsed the human output of `status` or `launch` for an ID must read `--json`.


## 0053 `acp state --json` reports the running agents

Status: Accepted.

Decision: `acp state --json` has a `running_agents` number: the live sessions that have no ticket, enrolled or found by the process scan, the count the dashboard shows as "N agents running". The dashboard and `acp state` build their session list through one function (`agentSessions`).

Why: a status bar or script had no way to ask how many agents are running; `terminals` only lists tmux panes and `counts` only tickets.

Consequence: the field is new, so `schema` stays 1. A script that needs the number from an older `acp` has to count agent processes itself, as the band does as a fallback.

## 0054 The ACP band ships with setup as a Claude Code plugin

Status: Superseded by [0058](#0058-the-claude-code-band-moves-to-the-skills-repo).

Decision: `acp setup` installs a Claude Code plugin, `acp-band`, for the `claude` host only, from `internal/install/assets/claude-plugins/acp-band/` into `~/.claude/skills/acp-band/`. Claude Code loads a plugin from its skills folder by itself, so no `settings.json` entry is needed. The files are written as plain managed files: no version stamp, never merged as hooks, and the `*.test.ts(x)` files are left out. The embed uses `all:assets` because the plugin needs the dot folder `.claude-plugin`.

The band draws one row above the prompt: running agents on the left, the two providers nearest their `quota_ceiling_pct` in the middle, an `ACP TUI` button on the right. It reads `acp state --json` and `acp quota status --json` every 5 seconds, caches the answer so drawing never waits, and keeps the last values when a call fails or takes over 1.5 seconds. `/acp-band on|off|fold` is remembered by Claude Code; the plugin option `enabled` (default on) sets the start value.

Why: the band only helps if it is there without a manual copy, and `acp setup` already owns installing things into `~/.claude` with rollback and drift checks.

Consequence: updating the band means running `acp setup -g` after an upgrade; there is no separate updater. The band runs `acp` with `$HOME/.local/bin` added to `PATH`, like the hook commands that use `$HOME/.local/bin/acp`. The `ACP TUI` button tries a tmux window, then the Claude Code terminal, then a new macOS Terminal window. Claude Code writes a `types/` folder into the plugin when it loads it; ACP does not own those files and rollback leaves them. Other hosts get no band. The band's checks are `claude plugin validate` and `claude plugin test`, which are not part of CI.
Consequence: updating the band means running `acp setup -g` after an upgrade; there is no separate updater. The band calls `acp` from `PATH`, while hook commands use `$HOME/.local/bin/acp`. Claude Code writes a `types/` folder into the plugin when it loads it; ACP does not own those files and rollback leaves them. Other hosts get no band. The band's checks are `claude plugin validate` and `claude plugin test`, which are not part of CI.

## 0055 Cost per agent is read from the agent's own session

Status: Accepted, partly built (2026-12-18): the Claude and Grok session readers, the cost function and the `pricing:` table exist; the join from ticket to session and the COST column do not yet. Reverses the "out of scope: cost in currency" line of 0023 and extends the usage collector of 0033.

Decision: the dashboard Agents screen, `acp status` and `acp state --json` show a `cost` for each running or finished agent. ACP never asks a model or the network; it reads what the agent tool already wrote about the session, as 0047 does for quota, and joins it to the ticket through the worker's session ID that ACP records at enrollment (0015).

Sources, by what was checked on this machine on 2026-12-18:

- Claude Code: `~/.claude/projects/<project>/<session>.jsonl` (or `$CLAUDE_CONFIG_DIR`). Every assistant line has `sessionId`, `message.model` and `message.usage` with `input_tokens`, `output_tokens`, `cache_creation_input_tokens` and `cache_read_input_tokens`. `costUSD` is empty, so cost is computed from tokens. A message id is counted once (as in 0033).
- Codex: the rollout files of 0047 carry `token_count` events; the cost fields have not been checked here.
- Cursor and Grok: no usage was found. A headless Grok run leaves only `~/.grok/sessions/<folder>/prompt_history.jsonl` (prompts, no tokens), and no Cursor source is known (0047). These agents show `unknown` until a source is found; ACP does not estimate from prompt length.
- Gemini and Antigravity: unverified (0033).

Price: tokens become currency only through a `pricing:` table in `config.yml`, keyed by model name, with prices per million tokens for input, output, cache write and cache read. Prices change and differ by plan, so ACP ships none. Without a price for the model the row shows tokens and no currency. A subscription plan has no per-token bill; the figure is then an API-price equivalent and is labelled `~`.

Display: one `COST` column, `--` when unknown, tokens when unpriced, then the currency amount; the state word is unchanged, so colour is never the only signal. `--json` carries `tokens` (`input`, `output`, `cache_write`, `cache_read`), `cost` (number or null) and `source` (`transcript` or `unknown`). Reads happen at most once a minute per session and never inside `View`, as in 0033.

Consequence: Claude agents show a cost; Cursor, Grok and other agents show `--` until their tool exposes usage. The estimate trusts the operator's price table and the transcript format, which a Claude release can change. One pure function maps usage and a price to a cost; one reader per tool does the file I/O.

## 0056 A weekly ceiling per model; routes are the quality-of-service model

Status: Accepted (2026-12-18).

Decision: `profiles.<name>.weekly_ceiling_pct` (0 to 100, 0 means none) skips that profile, that is that model at that effort, once its provider's `seven_day` quota reading is at or above it. ACP reads one weekly figure per provider (0047), so the limit is per model but compared against the provider's reading; two models of one provider can stop at different points (for example Opus at 70% while Haiku has none). `providers.<name>.quota_ceiling_pct` still compares the highest of the `five_hour` and `seven_day` readings for every profile of the provider. The shipped defaults set `weekly_ceiling_pct: 70` on the four Claude profiles. A skipped profile shows `weekly quota N% at or above ceiling M%` in `acp launch --preview` and as the queued ticket's reason, and the route moves on to the next profile in its list; the ticket launches when the reading falls or expires. A provider with no weekly reading is never skipped by this limit.

Quality of service is the routing that already exists, not a new layer: a role (`implementer`, `reviewer`, ...) has a route per size band (`small`, `normal`, `complex`), each route is an ordered list of profiles, and a profile names a provider, a model, an effort and an access level. The first profile that is eligible wins, so a route with several profiles is a fallback chain that moves to the next model when a model is at its weekly ceiling, its provider is disabled, full or at the general ceiling.

Consequence: the config schema changed, so `Generation()` changed and the route goldens differ only in the generation line. Running work is not stopped when a reading crosses the ceiling; only new admissions are held. Stopping a running worker is `acp stop`. A vendor that caps one model separately (Opus) is not seen, because ACP has no per-model reading.

## 0057 A local web dashboard on port 6900 replaces the TUI; the CLI is its only API

Status: Accepted; read-only version built in 0.13.0 (2026-12-18). Supersedes 0004 and 0046 once the dashboard reaches parity; until then the TUI is frozen (bug fixes only, no new features).

Decision: `acp dashboard [--port N] [--open]` serves one embedded `index.html` (plain JavaScript and SVG, no build step, fonts embedded) from the `acp` binary with `go:embed`. It listens on 127.0.0.1 only; the port is config key `dashboard.port` (default 6900) and the flag overrides it. A non-loopback bind needs `--listen` and prints a warning.

The server never opens the SQLite ledger and holds no rules of its own. Every read and write re-executes `acp ... --json` (`state`, `status`, `graph`, `quota`, `config`, `stop`, `close`, `rework`, `send`, `launch`, and later `pause`, `resume`, `queue`, `tail`). `acp watch --json` is the event stream and the server relays it to the browser as server-sent events. When the dashboard needs something the CLI cannot say, the CLI gains it first, with tests, so the band, scripts and dashboard share one implementation.

Screens: Agents (a lane per agent with state segments over time), Agent detail (metrics, report, terminal tail, force-stop, pause, message), Progress, Events, Graph, Queue (order, priority, hold, drop) and Config (a form built from a machine-readable key list, validate before save).

Security: Host and Origin are checked on every request (DNS rebinding), every POST carries a random per-run token printed in the URL, there is no CORS, text from tickets and terminals is sanitised on the server as `safe()` does, and no secrets are returned. The dashboard acts as the operator; commands that need the orchestrator role go through an explicit "act as orchestrator" switch (ADR 0046, ADR 0015 and the role rules in AGENTS.md section 7 still hold).

Pause: version 1 holds queued work (a ticket or the whole queue stays out of admission); pausing a running worker's process is not part of version 1 because a stopped pane process may hold a scope lease and a quota slot with no way to tell. Revisit with a measured design.

Consequence: one new subcommand and one embedded file; no second data layer; the TUI package stays until parity, is marked deprecated, and is removed in a later release. Open risks: the CLI gaps (`pause`, `resume`, `queue`, `tail`, `config get --json`) must land first, and re-executing the binary per request is slower than reading the store directly (accepted: the state call is one process and the browser gets pushed events, not polls).

Details settled on 2026-12-18 (planning only): the server lives in `internal/dashserver`, the page in the root folder `web/` (an asset, embedded by `web/embed.go`, like `configs/`), the command in `internal/cli/cmd_dashboard.go`; the contract, screens and design tokens are in HLD ("Web dashboard"); the tickets, scopes and order are in TODO ("Local web dashboard"). The page is plain JavaScript in one embedded file because the owner wants one easy-to-ship file and no build step; the cost is no component framework, accepted because the page is small and has no logic of its own. Binary size is a constraint: the page is at most 48 KB, no fonts or images are embedded, the server uses the standard library only, and the whole dashboard adds about 0.5 MB to the release binary (measured 2026-12-18: the standard library HTTP server and HTTP/2 code, not our code; writing our own HTTP server was rejected). Actions go through one `POST /api/do` with a fixed command table so the server cannot run a free-form command.

## 0058 The Claude Code band moves to the skills repo

Status: Accepted. Supersedes [0054](#0054-the-acp-band-ships-with-setup-as-a-claude-code-plugin).

Decision: ACP no longer embeds or installs the `acp-band` plugin. It lives in `plugins/acp-band` of the `skills` repo, the one home for skills and Claude or other AI plugins, and is installed with `claude plugin marketplace add krafterlabs/skills` and `claude plugin install acp-band@skills`. The band only calls `acp state --json`, `acp quota status --json` and `acp tui`, so it needs no ACP code. `internal/install` loses the plugin step and the host `PluginsDir` field.

Why: a Claude-only UI plugin, with TypeScript, does not belong in a Go-only binary or its release cycle; the plugin marketplace already does install, update and removal; and one repo for AI plugins keeps their layout, evals and CI rules in one place.

Consequence: the binary is smaller by the plugin files. A user with the band from an older `acp setup -g` has it removed by the next `acp setup -g` (a normal stale-file removal; a copy the user edited is reported as a conflict) and installs the plugin from the marketplace. `acp tui` stays because the band's button runs it, even though the TUI is frozen (ADR 0057). The `--json` output of `acp state` and `acp quota status` is now a contract with a plugin in another repo; changing it needs a version bump of the plugin.

## 0059 The dashboard page becomes a React app built with Vite, shadcn/ui and React Flow

Status: Accepted. Amends [0057](#0057-a-local-web-dashboard-on-port-6900-replaces-the-tui-the-cli-is-its-only-api): the page is no longer one hand-written file. The server, its security rules and the CLI-only API of 0057 do not change. Its Tailwind and shadcn/ui stack is replaced by 0067.

Design reference: the interactive concept at https://claude.ai/artifact/N8kvqwmgXVNongtvGUhRPX (sample data only, no information from a real ledger). It is the visual target; where the build differs, the concept is updated or the difference is recorded here.

Decision: the page is a Vite app in `web/` (TypeScript strict, React, Tailwind CSS v4, shadcn/ui components on Radix, `@xyflow/react` for the pipeline canvas, Vitest and Testing Library). The built output is committed in `web/dist` and embedded with `go:embed`; `go build` and `go test` need no Node. Node is used only to build and test `web/`: locally with `make web`, and in CI, which rebuilds `web/dist` and fails when it differs from the committed copy (the same idea as `make check-generated`). The concept's layout is the target: an app shell with a left rail, a bento overview with a live-agents grid, a time-scaled pipeline canvas (lanes, draggable steps, minimap, filters, who, when and how long), a steps table, light, dark and system themes, and a density switch.

The server keeps the rules of 0057 and gains the ones a bundle needs: it serves `index.html` and the hashed files under `/assets/` from the embedded folder, the Content-Security-Policy changes from one inline block to `script-src 'self'` with `style-src 'self' 'unsafe-inline'` (React Flow sets inline styles), still no external request, and `/assets/` needs the Host check only, like `/`.

Why: a graph canvas with pan, zoom, drag, a minimap and keyboard support is large to write and maintain by hand; React Flow is the common library for it, and shadcn/ui gives accessible, themeable components that are copied into the repo, so there is no runtime UI dependency to track. A real component structure also lets later screens (settings, rules, kill and pause) land without growing one file.

Spike result (C0, 2026-12-19, Node 26, Vite 8, React 19, `@xyflow/react` 13, Tailwind 4): a page with one canvas, minimap and controls builds to 468 KB of JavaScript (151 KB gzip) and 20 KB of CSS (4 KB gzip). shadcn/ui components, Radix and the app code are not in that number yet; expect roughly 200 to 250 KB gzip in total, inside the budget. Because Go embeds raw bytes, the binary grows by the raw size (about 0.5 MB for the spike); serving pre-compressed `.gz` files from the embed would cut that, and is decided at C1.

Consequence: the binary grows more than the single file did; the budget is `web/dist` under 400 KB gzip and under 1.2 MB of binary growth, checked by a test, and the measured number is written here at the first build. Node and npm packages enter the repo, but only under `web/` and only as build tools; `npm ci` uses a lock file and `npm audit` runs in CI. ACP stays Go only for everything that runs on a user's machine (ADR 0022 is amended: no Node at run time, none to build the `acp` binary from a checkout that has `web/dist`).

Update 2026-12-19: the first release with this stack (0.14.0) still serves the 0.13.0 page. It is `web/index.html` with the script moved to `web/public/assets/legacy.js`, because the policy has no inline script. The React app in `web/src` is built and tested but not the entry until C4 and C5 are done, so a release never replaces a working page with a placeholder.

## 0060 `acp setup` installs the Krafterlabs plugins from the skills marketplace

Status: Accepted. Builds on [0058](#0058-the-claude-code-band-moves-to-the-skills-repo).

Decision: the `skills` repo (GitHub `krafterlabs/skills`) is published as the Claude Code plugin marketplace `krafterlabs`. After a successful `acp setup --apply -g`, ACP runs `claude plugin marketplace add krafterlabs/skills` and `claude plugin install krafterlabs-core@krafterlabs` (argv arrays, no shell, 60 second timeout each). Only the real home is touched: `--home` and `--plan` never run them, and `--plan` prints them as `would run: ...`. `--no-marketplace` skips them. `acp setup -g --rollback` runs `claude plugin uninstall krafterlabs-core@krafterlabs`, best effort. ACP embeds no plugin of its own; the driver skill and role files stay embedded and keep their manifest, generations and rollback, because they must work offline and for every host.

Why: the marketplace already does install, version, update and removal for Claude Code, so ACP only has to trigger it. The plugin list is a constant, not config, until a second plugin needs choosing.

Consequence: setup now depends on the network for this one step, so a failure is a warning with the exact command to run by hand and never changes the exit code or undoes the file install. Installing a plugin writes into the user's Claude Code settings through Claude's own CLI, which is why it needs `-g` and never runs for a scratch `--home`. The plugin and `acp` are versioned separately; the plugin relies on the `--json` output of `acp state` and `acp quota status`.

## 0061 The Codecov upload is removed; the coverage floor stays

Status: Accepted. Amends [0039](#0039-coverage-floor-and-codecov).

Decision: `.github/workflows/coverage.yml` is deleted and the Codecov badge leaves the README. The 77% floor stays: the `race` stage writes the profile, the `cover` stage runs `scripts/cover-check.sh` on every pull request, and `codecov.yml` keeps the target the script reads. `scripts/test-ci.sh` now fails if any workflow uses an action outside GitHub-owned ones and the three the organization allows (`dorny/paths-filter`, `goreleaser/goreleaser-action`, `raven-actions/actionlint`).

Why: the allowed-action list is set at the organization level (`krafterlabs`), so this repository cannot add `codecov/codecov-action`. Every push to `master` started the workflow and it failed at once with `startup_failure` and no jobs, which hid real failures. The upload was the only thing the workflow did; the gate was never in it.

Consequence: no coverage history or pull request comments. Restoring it needs an organization owner (see TODO, Owner actions), then `coverage.yml` returns from git history.

## 0062 For Claude, the acp-driver skill comes from the marketplace

Status: Accepted. Amends [0060](#0060-acp-setup-installs-the-krafterlabs-plugins-from-the-skills-marketplace).

Decision: the `skills` marketplace has a plugin `acp` that carries the `acp-driver` skill (`/acp:acp-driver`). `acp setup -g` installs `acp` and `krafterlabs-core` with `claude plugin install`. When the home is the real home, `--no-marketplace` is not set and `claude` is on `PATH`, setup no longer writes the embedded `.claude/skills/acp-driver`; the next setup removes an old copy it wrote (an edited copy stays and is reported). If the `acp` plugin cannot be installed, setup applies again with the embedded skill and warns, so the skill is never missing. Gemini, Cursor and Codex keep the embedded skill in `.agents/skills`. Agent files and hooks stay embedded for every host: they are written per version of `acp` and are not skills.

Why: the marketplace already installs, versions, updates and removes plugins for Claude, so a second copy that `acp setup` also writes would drift. Claude is the one host that has such a marketplace today.

Consequence: the skill text exists twice, in `internal/install/assets/skills/acp-driver` and in `plugins/acp` of the skills repo; a change goes to both (the plugin README says so). The Setup screen and `acp doctor` treat Claude as set up when its agent files are present, since the skill file is gone.

## 0063 CI is two jobs, with no merge run and built-in caching

Status: Accepted. Amends [0038](#0038-lean-pull-request-ci) where it describes the jobs and the merge run.

Decision: `ci.yml` has two jobs. `ci` (2-core) runs the conflict marker check, the path filter, the Go stages, the release stages and the web steps as steps. `ci-ok` (1-core) gives the required verdict and then approves, never failing on the approval. There is no run on a push to `master`; a nightly run on `master` and a manual run add `cmd-race`. Caching is the built-in caching of `setup-go` and `setup-node`. The Go gate lists the documentation paths to skip (`README.md`, `CHANGELOG.md`, `AGENTS.md`, `CLAUDE.md`, `docs/**`, `.claude/**`, `.cursor/**`, `LICENSE`, `CODEOWNERS`, `dependabot.yml`) and treats everything else as code. `release.yml` starts on a push to `master` only when `CHANGELOG.md` changes, or on a `v*` tag. `scripts/test-ci.sh` holds all of this, including that the ruleset still requires an up-to-date branch.

Why: usage for December 2026 was 375 Linux and 362 slim minutes for this repository, and a warm pull request run started five jobs (`test` 91 s, `web` 21 s, `changes` 10 s, `ci-ok` 3 s, `approve` 7 s), each billed as a rounded-up minute: about 6 minutes for about 130 seconds of work. The merge run repeated that on the same tree, because the ruleset requires an up-to-date branch. Both repositories are public, so the minutes cost nothing (net 0 USD); the real costs are waiting and the free-tier headroom.

Review findings applied (a principal DevOps review of the design): the Go gate is a deny-list, because the old `!**/*.md` skipped every test when only an embedded skill file changed; a no-toolchain conflict marker check runs on docs-only changes, where the markers appeared; approving cannot turn the required check red; dropping the merge run is tied to the ruleset by a test; the cheap stages (`vuln`, `scripts`, `setup-dry-run`) are not gated, since one job bills the same minutes with or without them and `govulncheck` depends on the call graph; test results are not cached, so timing flakes stay visible. A first version hand-built a cache layer (`actions/cache` restore and save, a freshness check for the nightly run); it was removed because the built-in caching of `setup-go` and `setup-node` already does the job and a hand-built layer is code to own. The cost is that the Go build cache is keyed on `go.sum` alone and refreshes only when dependencies change.

Consequence: a change that breaks only after merge is caught by the up-to-date rule before merge and by the nightly run after it. Pushing a pull request many times is now the main cost; push once, as a draft, then mark it ready. The `skills` repository has the same job sprawl and is a follow-up.
## 0064 `acp dashboard --ensure` starts the dashboard in the background

Status: Accepted. Amends [0057](#0057-a-local-web-dashboard-on-port-6900-replaces-the-tui-the-cli-is-its-only-api).

Decision: the dashboard writes `<state>/dashboard.json` (`pid`, `port`, `url`; 0600 in a 0700 folder) while it runs. `acp dashboard --ensure [--open] [--json]` prints that URL when the process is alive and the page answers, and otherwise starts a detached `acp dashboard` (own session, no terminal, worker environment names removed), waits up to 5 seconds for the file and prints the URL. The band's Dashboard button calls it.

Why: the button opened `http://localhost:6900` with no token and nothing started the server, so it showed a dead page until the user ran `acp dashboard` by hand. The token is per run, so only the process that started the server can know it; the state file is how a later command finds it.

Consequence: the token is in a user-only file for as long as the dashboard runs, which is the same exposure as the process environment of a local user and no more. The band never stops the dashboard; since 0067 `acp setup -g` restarts it when it replaces the binary, and `--ensure` restarts one from another build. Otherwise it stops with `kill PID` or when the machine restarts (a stale file is replaced on the next `--ensure`). `--ensure` never uses a shell; the executable is the running `acp`. Old `acp` versions have no `--ensure`; the band then falls back to opening the address and shows a hint.

## 0065 The web console follows the Graphite and Indigo design pack, as an inbox over the read-only API

Status: Accepted. Amends [0059](#0059-the-dashboard-page-becomes-a-react-app-built-with-vite-shadcnui-and-react-flow).

Decision: the page is the ACP Console design pack, kept unchanged in `docs/design/web-console/` (`tokens.json`, DESIGN.md, UX-SPEC.md): a sidebar shell (full, rail, drawer), an inbox of steps grouped by state, a Pipeline run map, a Ledger and a Usage view, one inspector, a command palette and a shortcut list. It replaces the bento overview and the lanes-by-role canvas planned in 0059, and the teal theme of C2. Colour, type, space, radius and motion come only from `web/src/tokens/tokens.json`; `scripts/gen-tokens.mjs` writes `tokens.css` from it and a test fails when the two differ or a declared contrast pair drops below its ratio in either theme. The run map is drawn with HTML cards over an SVG layer and a small pure viewport module (fit, zoom at the cursor, pan, minimap), so `@xyflow/react` is removed. Layout and viewport are pure functions with unit tests. The legacy 0.13.0 page (`web/index.html` with `assets/legacy.js`) is deleted.

Why: the design pack is the product decision for the console; it asks for one list that carries its own actions, not a second list of live agents. A custom canvas of about 150 lines of logic beats a graph library for a time axis with at most a few dozen cards, and it keeps `web/dist` near 140 KB gzip.

Limits, recorded because the page may show only what `acp ... --json` provides:
- The server is read-only (ADR 0057), so row actions open a dialog with the exact `acp` command to copy (`acp close ID`, `acp close ID --failed --reason TEXT`, `acp rework ID`, `acp send ID TEXT`) and there is no Undo. Pause and Resume have no command in ACP, so there is no Pause, no Resume and no Paused group.
- ACP states map to the six design states: reported is Needs you; blocked, uncertain and failed are Blocked; running; queued and reserved are Waiting; closed, dropped and stale are Done.
- `acp state --json` gives each ticket `started_at` (when it was reserved) and `ended_at` (when it reached closed, failed or dropped; ACP already kept this as `closed_at`; a stale ticket has none, and tickets closed before the `closed_at` column was added carry the migration time, which is a known limit). A ticket queued again by rework reports neither time until it is reserved again. The run map uses them. For an older `acp` that does not send them, it falls back to the graph's `elapsed_ns` (time since reservation, measured at the fetch) for the start and to a closing event seen since the page opened for the end; `activity.since` is never a start, because it resets on every working or idle change. A step with no recorded time is drawn dashed, labelled "time unknown", after what it waited on, never at an invented time. Queued steps sit after the now line.
- No source exists for cost, context use, model, brief file, working directory, last message or changed files; those are left out. `acp state --json` now carries each provider's `ceiling_pct` on its quota rows (omitted when none is set); with it the page marks the ceiling and shows Near and Past levels, and without it quota warns from 70% and never claims a ceiling.
- Preferences (theme, density, sidebar, filter, sort, group, folded groups, notifications) live in `localStorage`; no data is kept.
- Browser notifications (on by default, asked for on the first click of the Notify button) fire once when a step starts to need you or is blocked, never on the first load. On the run map, arrow keys on a focused card move to the step it waits on, or that waits on it, else the nearest card on that side; on the bare canvas they pan.

## 0066 The web console is built, never committed (supersedes the committed `web/dist` of ADR 0059)

Status: Accepted. Amends [0059](#0059-the-dashboard-page-becomes-a-react-app-built-with-vite-shadcnui-and-react-flow) (the committed `web/dist`).

Decision: `web/dist` is git-ignored build output. Only `web/dist/.gitkeep` and `web/fallback.html` are tracked. Building the console is the first step of every build that ships it: `make web` (`npm ci` when the lock file changed, then `npm run build`) runs as a prerequisite of `make build`, `make test`, `make cover` and `make setup`, as a CI step before `verify`, and as the GoReleaser `before` hook, with Node set up in the CI and release workflows. `make web-check` and the CI rule that failed on a stale committed copy are removed, because nothing is committed to go stale.

Why: a committed bundle put a large generated diff in every UI pull request, made two UI branches conflict on hashed file names, and could be wrong until CI said so. Building from source in CI makes the binary always match `web/src`.

Limits, recorded as accepted:
- `//go:embed all:dist` still needs the folder to exist, so `.gitkeep` stays. A checkout that did not run `make web` compiles, and `acp dashboard` serves `web/fallback.html`, which says to run `make web`. `go install github.com/...@latest` therefore yields a binary with that page; the release binaries carry the console.
- `make build` now needs Node (the version in `web/.nvmrc`). `go build` and `go vet` do not.
- `go test ./web` skips the bundle checks when `dist/index.html` is missing and fails when `CI` is set, so a CI run that forgot the build step cannot pass.
- The offline `make setup DRY_RUN=1` check covers Go modules only; the npm packages come from the lock file and a prior `make web`.

## 0067 The web console is light: rem units, plain CSS on tokens, and a dashboard that follows its build

Status: Accepted. Amends [0059](#0059-the-dashboard-page-becomes-a-react-app-built-with-vite-shadcnui-and-react-flow) (the stack), [0064](#0064-acp-dashboard---ensure-starts-the-dashboard-in-the-background) (restart) and [0065](#0065-the-web-console-follows-the-graphite-and-indigo-design-pack-as-an-inbox-over-the-read-only-api) (layout).

Decision:
- Stack: React, Vite, TypeScript strict, Radix (dialog, dropdown menu) and cmdk, nothing more at run time. Tailwind, shadcn/ui's class layer (`cn`, clsx, tailwind-merge, `components.json`), icon packages and table libraries are not used. Styles are plain CSS in `web/src/styles/app.css` over the custom properties in `tokens.css`; icons are a few inline SVG paths in `components/icons.tsx`; the Ledger is a plain `<table>`. `tsconfig` sets `noUnusedLocals` and `noUnusedParameters`.
- Units: lengths are `rem` (16 px root). `tokens.json` keeps the design pack's px values; `build-css.ts` writes them to `tokens.css` as rem (`toRem`), and a test fails on any px there. In `app.css` only 1 to 3 px hairlines stay px, and the one `@media (max-width: 899px)` that mirrors `BREAKPOINT_RAIL` in JS. Run map world coordinates (card size, time axis) are px, because they are SVG and transform units, not type.
- Layout follows `preview.html`: the top bar holds the title, the status sentence and the palette button; one filter bar under it (Inbox, Pipeline, Ledger); the sidebar holds providers, the connection, Notify, Theme and Density. Quota alerts name the line crossed and link to Usage. The page dims after 30 s without data (the spec), not 45.
- Run map: the time scale is `min(24 px per minute, canvas width / run length)`, so a run of many hours fits its canvas, and a link whose target starts left of its source is drawn as a vertical connector instead of a loop.
- Setup and update are idempotent: running `acp setup -g` or `acp update` again changes nothing that is already current. Files ACP owns are rewritten in place (same path, compared by SHA-256). In `settings.json` and the other hook files ACP finds its own hooks by the program name `acp` followed by `hook`, whatever the path (`$HOME/.local/bin/acp`, an absolute path, `~`, bare `acp`), removes every copy, also from a group it shares with the user's commands, and writes one entry per event; every other key and hook is kept. After replacing the binary, `acp update` runs the new binary's `acp setup -g` when the home was installed by `setup -g`, so roles, skills, hooks and the dashboard follow the new version; if that fails it warns and the update stands.
- Dashboard build: `dashboard.json` records `build` (version plus a hash of the embedded page). `--ensure` reuses a live dashboard only from the same build; otherwise it stops it (SIGTERM, 3 s) and starts the current binary. When the port is held by a process with no state file (a dashboard from before 0064), it fails and says how to stop it, never prints a dead URL. `acp setup -g` restarts a running dashboard on the installed binary when it replaced `~/.local/bin/acp` or the dashboard is from another build (for example after `install.sh` or `acp update`).

Why: the owner asked for a light stack that is simple to read; the design pack already defines every token, so a utility framework added a second vocabulary and about 30 packages for no screen that needs it. rem lets the page follow the browser's font size. After `acp setup -g` the old dashboard kept serving the old page from memory, because `--ensure` reused any live server.

Consequence: `web/dist` is about 140 KB gzip (JS 134, CSS 6). A new component copies an existing pattern in `app.css`, not a library. A dashboard started by an older `acp` is restarted once by hand (`kill PID`), then `--ensure` keeps it current. Restarting changes the token, so an open tab must be reopened through `--ensure` or the band.

## 0068 The TUI tests are frozen and skipped

Status: Accepted. Amends [0057](#0057-a-local-web-dashboard-on-port-6900-replaces-the-tui-the-cli-is-its-only-api).

Decision: the TUI is frozen (0057), so its tests no longer run by default. `make test` and the `unit` and `race` stages of `scripts/verify.sh` test the packages listed by `make test-pkgs`, which leaves out `internal/tui`; the four terminal dashboard PTY tests in `cmd/acp` skip. Setting `ACP_TUI_TESTS=1` runs both again. The tests and their goldens stay in the repository unchanged.

Why: `internal/tui` was the slowest package of the race stage (22 s of 53 s on a pull request) and the PTY tests ran three times in the nightly `cmd-race`, all for code that no longer changes.

Consequence: the coverage floor is measured without `internal/tui`. A change to the TUI must be tested by hand with `ACP_TUI_TESTS=1 make test`, and plain `go test ./...` still runs the package. The TUI is deleted, not unfrozen, if it ever breaks.

## 0069 Workers can keep the computer awake

Status: Accepted (owner decision 2026-12-21: ask once and remember).

Decision: `config.yml` has `keep_awake: ask | yes | no` (default `ask`). `acp setup -g` on a terminal asks once ("Keep the computer awake while acp workers run?", Enter means yes) and writes the answer; without a terminal or with `--json` it never asks. With `yes` the scheduler starts each worker under an inhibitor: `caffeinate -i --` on macOS, `systemd-inhibit --what=idle:sleep --who=acp --` on Linux, nothing elsewhere or when the tool is missing. The inhibitor is the worker's parent, so it lives exactly as long as the worker; nothing is tracked or left behind. `acp state --json` reports `power` (`on_battery`, `known`, `keep_awake`, `warn`, `detail`), `acp doctor` shows a "keep awake" line, `acp launch` prints one hint on stderr when on battery and `keep_awake` is not `yes`, and the web console shows a banner while steps run.

Why: a sleeping laptop pauses tmux workers and a dead battery or shutdown ends them; the owner wanted ACP to offer to prevent it.

Limits, recorded as accepted:
- Sleep only pauses tmux sessions; they resume on wake, though an agent's network calls may fail in the gap. Shutdown and a dead battery still end them.
- `caffeinate -i` stops idle sleep only: closing the lid on battery still sleeps a Mac. ACP never runs `sudo pmset`.
- Battery state comes from `pmset -g batt` (macOS) and `/sys/class/power_supply` (Linux); elsewhere it is reported as unknown and never warns.
- Session identity follows the process tree to the tmux pane, so a worker under an inhibitor is identified as before.

## 0070 Tailwind, shared components and rem-only lengths

Status: Accepted (2026-12-21). Changes the "no Tailwind" and px-exception parts of 0067.

Context: the owner prefers Tailwind for writing React views, wants reusable components, and wants every length in rem.

Decision:
- Tailwind 4.3.5 (`tailwindcss`, `@tailwindcss/vite`, exact pins) imports only its theme and utilities layers, never preflight, so existing styles do not shift. `web/src/styles/tailwind.css` maps the design tokens to utility names (`text-muted`, `bg-raised`, `text-bad`, `text-sm`); the token spacing already matches Tailwind's 0.25rem scale. ACP's tokens are unlayered and win over Tailwind's layered defaults.
- Shared components live in `web/src/components/ui` (`Button`, `StatePanel`, `RefreshQuotaButton`, `dialog`). Views use them for empty, error and action states. `app.css` moves to utilities gradually, a view at a time; no big-bang rewrite. The element reset in `app.css` sits in `@layer base` (order declared in `tailwind.css`), because an unlayered reset silently cancels margin, padding, border, font and colour utilities.
- Every length in `web/src` is rem (hairlines 0.0625rem). `web/src/styles/rem-only.test.ts` fails on any `px` in CSS, TSX or JSON sources. Run-map geometry computed at run time in JavaScript is exempt.
- Density: compact is 2rem rows with sm text, comfortable is 2.5rem rows with md text and labels (`--row-h`, `--text`, `--label`), checked by `density.test.ts`.
- `npm --prefix web run dev` proxies `/api` to a running dashboard (`ACP_DASHBOARD_URL`, default `http://127.0.0.1:6900`) for hot reload; open `http://localhost:5173/?t=<token>` (no token since 0072).

Quota freshness (same change): the web page asks for a quota reading once a minute and from a Refresh button (`POST /api/quota`, which runs `acp quota --json`). Reading rules are unchanged: the agent's own file first, and a CLI call at most once per 10 minutes. For Claude, ACP now parses the `claude -p /usage` output (free, no tokens) instead of relying only on `~/.claude.json`. Accepted limit: that output is human text, so a format change drops back to the file reading.

## 0071 A release run warns about unreleased entries

Status: Accepted (2026-12-21), owner request. Adds to 0041.

Context: four pull requests merged with their entries under `[Unreleased]`. The release run was green with `release` skipped, so nothing said why no release followed.

Decision: when the newest version is already tagged and `[Unreleased]` has entries, the `version` job prints a warning and writes it to the run summary (`scripts/release-pending.sh`). The run still succeeds: ordinary merges release nothing, as 0041 decides. Accepted limit: the warning shows only on runs of `release.yml`, so only after a change to `CHANGELOG.md` or a run by hand.

## 0072 The web dashboard has no token

Status: Accepted (2026-12-21, owner). Amends [0057](#0057-a-local-web-dashboard-on-port-6900-replaces-the-tui-the-cli-is-its-only-api) (the per-run token) and [0064](#0064-acp-dashboard---ensure-starts-the-dashboard-in-the-background) (the URL in the state file) and [0070](#0070-tailwind-shared-components-and-rem-only-lengths) (the dev URL).

Context: the token travelled in the URL and the page then removed it. Opening `http://127.0.0.1:<port>/` directly, or reloading the page, showed an error.

Decision: `acp dashboard` has no token and prints the plain URL. The server still binds `127.0.0.1` only, checks Host on every request (DNS rebinding), rejects a foreign or `null` Origin on `/api`, requires a matching Origin on every POST, sends the Content-Security-Policy and no CORS header. An old link with `?t=` still loads and the page drops the query. The dev proxy rewrites Origin only for the dev page's own requests, so the server still sees and refuses a foreign one.

Accepted risk:
- Any other local user or process that can reach the port can read the API (tickets, quota, activity). A process can also forge Host and Origin, so it can call the quota refresh.
- A browser that sends no `Sec-Fetch-Site` header can still be made to send a GET with no Origin; the page cannot read the answer (ADR 0074).

This must be revisited before any action endpoint such as `POST /api/do` exists: the Origin rule alone does not stop a local process.

## 0073 Claude quota from a status line copy, and a Sonnet week

Status: Accepted (2026-12-21, owner).

Claude Code hands `rate_limits` to the status line script after each answer, while ACP's other sources are a cache file that goes stale and a `claude -p /usage` call. The owner's script may copy that object to `quota/claude-statusline.json` in the ACP home. ACP only reads it: a regular file of at most 64 KiB, under 10 minutes old, judged by its modification time. For each window the newer reading wins. Anything else is ignored.

The Sonnet week (`seven_day_sonnet`) is its own pool. It is left out of the provider's highest reading and holds only profiles whose model name contains `sonnet`, under their `weekly_ceiling_pct` and the provider ceiling.

Accepted risk:
- The age is that of the file, not of the figures. A script run by an idle session can rewrite old `rate_limits` and make them look new.
- A `model_ref` or full model ID without `sonnet` in it is not held by the Sonnet week.
- While the status line file is fresh ACP skips `/usage`, so the Sonnet reading is only as new as Claude Code's own cache.
- `acp watch` quota events still compare the overall week only.

## 0074 Cross-site requests are refused and sleep is blocked only as far as allowed

Status: Accepted (2026-12-21). Amends 0069 and 0072.

Decision:
- The dashboard refuses an `/api` request whose `Sec-Fetch-Site` is neither `same-origin` nor `none`. A request without the header passes, so curl and the `--ensure` probe work.
- On Linux, ACP passes `--no-ask-password` to `systemd-inhibit` and probes `idle:sleep`, then `idle`. If both are refused the worker runs unwrapped.

Why: without a token, any page could make the server run `acp`. polkit refuses a sleep block to sessions that are not local and active (SSH, headless) and asked for a password, which killed every worker.

`acp state` and `acp doctor` say so when sleep cannot be blocked.

## 0075 Two ACP skills, the worker role and a tool list per agent

Status: Accepted (2026-12-21, owner). Amends 0062.

Decision:
- The `acp-driver` skill is split into `acp-worker` (do a ticket, with the brief and report references) and `acp-orchestrator` (delegate). `setup` removes the `acp-driver` files it owns and the folders they leave empty.
- The session role is `worker`. `driver` is accepted as an alias, is stored as `worker`, and an old stored `driver` reads as `worker`.
- A role file may list `tools` from a fixed allowlist. A `read` role cannot list `Edit` or `Write`. Omitted, the tools are as before, except that Claude's read-only shell is plain `Bash`: `Bash(acp *)` is not a documented form in an agent's tool list. Gemini keeps `run_shell_command(acp)` for read roles.
- The seven built-in roles share the sections Use when, Steps, Must not, Report and Done when, and are at most 40 lines. Tests check this.

Why: a worker does not need the delegation text and an orchestrator does not need the ticket text. Agents had more tools than their job needs.

Consequences and limits:
- A Claude read-only agent can run any shell command its permission mode allows. Its read-only rule is the role text and the missing edit tools.
- Orchestrator and researcher keep `access: write` although they have no edit tools, so Cursor and Codex, which have no tool list, do not treat them as read-only.
- An edited `acp-driver` copy stops `setup` with a conflict, like any edited file ACP owns.
- The `skills` repository still ships `acp-driver` until it copies the two new skills. This replaces the skill names in 0062.

## 0076 Workers cannot change ACP, and write scopes follow the working directory

Status: Accepted (2026-12-21). Amends 0016 and 0043.

Decision:
- `config set|init|edit`, `roles add|edit`, `setup` (except `--plan` and `--rollback --dry-run`), `update` (except `--check`) and installing shell completion refuse a managed worker. A worker is a process at or under a pane of the terminal inventory (ADR 0015), or one with `ACP_TICKET` set. An unreadable inventory or ancestor refuses. A missing `tmux` means there are no workers.
- Claude workers get `Bash(acp role *)`, `acp report`, `acp status`, `acp help` and `acp doctor` pre-approved instead of `Bash(acp *)`.
- Write scopes are compared as paths anchored at the ticket's working directory, which `launch` records as absolute. When only one side can be anchored, they overlap. An unbounded scope still overlaps every writer.

Why: `providers.<name>.command` replaces the argv, so a worker that could write config could run any command at the next launch. Comparing scope strings missed one file written two ways and blocked unrelated repositories.

Consequences and limits:
- The guard covers `acp` commands. A worker that may run other shell commands can still edit the files itself, or leave the process tree (`setsid`, double fork) or point `acp` at another terminal server while clearing `ACP_TICKET`. It is not a sandbox.
- Other `acp` commands a Claude worker runs may stop for a human to approve them. A ticket routed to an `orchestrator` role that skips `acp role worker` now stops on `launch`, `close`, `send` and `watch`.
- A worktree inside a repository (such as `.claude/worktrees/`) is still under it: a `**` scope or a directory scope of the parent that covers it overlaps its tickets.
- Scope paths are compared as text: symlinks are not resolved.
- Tickets recorded before this change without a working directory block anchored scopes until closed.

If the pane list cannot be read, the command is refused only when the caller descends from a `tmux` process, so a broken `tmux` never blocks the owner from setup rollback or uninstall.

## 0077 Codex quota reads the newest session day folders first

Status: accepted (2026-12-22).

Decision: a Codex quota refresh reads rollout files from the newest 14 day folders, takes the reading from the most recently modified of them, and looks at older folders only when those hold no reading.

Why: every refresh walked every session ever recorded.

Consequences and limits: a session resumed from a folder older than the newest 14 is not seen while a newer folder holds a reading.

## 0078 Workers cannot stop the dashboard

Status: Accepted (2026-12-22). Amends 0076.

Decision: `dashboard --stop` refuses a managed worker, by the same check as the commands in 0076.

Why: the dashboard is the operator's view of the workers, and one of them could end it.

Consequences and limits: `dashboard --ensure` still replaces a dashboard of another build, and a worker may run it. The limits of the 0076 guard apply.

## 0079 The sleep block is probed in the worker's pane

Status: Accepted (2026-12-22). Amends 0074.

Decision: on Linux with `keep_awake: yes`, a worker starts under `/bin/sh` with a fixed script. It probes `idle:sleep`, then `idle`, each for at most 5 seconds, and `exec`s `systemd-inhibit` with the first one allowed, else the worker itself. Worker arguments are positional parameters, never part of the script.

Why: the tmux server may belong to another login session than the `acp` that launches. A probe by the launcher could pass while polkit refused the pane, and the worker never ran.

Consequences and limits:
- The pane keeps one process and start time, so worker identity is unchanged.
- `acp state` and `acp doctor` still probe the caller's session, so their keep awake text may not hold for workers.
- Without `timeout` the probes fail and the worker runs unwrapped.
- Tested with a stand-in `systemd-inhibit`, not against polkit across two logins.

## 0080 An orchestrator is not demoted by `acp role worker`

Status: Accepted (2026-12-22). Amends 0015.

Decision: `acp role worker` (or `driver`) from an external (unmanaged) agent process already enrolled as orchestrator is refused and changes nothing. The operator still changes or clears the role from `acp tui` (0046).

Why: a native subagent runs inside its parent's process, so both resolve to one session. A subagent following worker instructions turned the orchestrating parent into a worker, which then could not launch or close. No process evidence tells the two apart, and environment variables are unverified claims.

Consequences and limits:
- Managed sessions are not covered: a ticket routed to an `orchestrator` role can still be re-enrolled as `worker`, as 0076 expects.
- An orchestrator can no longer make itself a worker from the CLI.
- A native subagent still shares its parent's session and can do what the parent's role allows (0015).
- A subagent that enrolls first as `worker` does not stop the parent from enrolling as orchestrator afterwards.

## 0081 The run map stays readable rather than showing every row

Status: Accepted (2026-12-22). Amends 0065.

Decision: Fit still shrinks a run to fit sideways, but never below 80% only to fit its rows. A taller run starts at the top and is panned.

Why: 27 steps over a week shrank to text too small to read.

Consequences and limits: a tall run is not all on screen; the minimap shows what is below. A very wide run still shrinks. Cards show the step name, the provider mark without the provider word, and drop to two lines.

## 0082 The run map leaves idle time out

Status: Accepted (2026-12-22). Amends 0065 and 0081.

Decision: a stretch of more than two hours in which no step ran is cut from the time axis and marked with a dotted line. Fit never goes below 80% in either direction; a wider run opens at its latest end.

Why: a week of short bursts was mostly empty space, and fitting it shrank the text away.

Consequences and limits: distance on the map is not elapsed time across a mark; each stretch is labelled with its own date and time. Older stretches are reached by panning or the minimap. A blocked or reported step counts as running until now.
