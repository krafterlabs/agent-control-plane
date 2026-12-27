# High-level design

ACP is one Go binary, `acp`. It routes scoped tasks to providers, records ownership and write scopes in a SQLite ledger, runs workers in tmux, and serves a web dashboard. Decisions behind this design are in [ADR.md](ADR.md); what is open is in [TODO.md](TODO.md).

## Layers

| Layer | Packages | Job |
|---|---|---|
| Entry | `cmd/acp` | `main` only; passes arguments and environment to `cli` |
| Front ends | `internal/cli`, `internal/dashserver`, `web/` | Turn input into backend calls and backend data into text or a screen. `cli` is the only package that prints |
| Composition | `internal/app` | Builds the backend with google/wire and is the only place that picks concrete adapters (tmux or fake terminal, store or none) |
| Backend | `task`, `config`, `store`, `scheduler`, `session`, `terminal`, `provider`, `monitor`, `install`, `buildinfo`, `graph`, `update`, `usage` | Decide, record, launch, observe. No printing, no keys, no screens |
| Foundation | `internal/constants`, `internal/types`, `internal/utils` (one file per domain) and `configs/` (the embedded default config) | Names, plain data and shared helpers; `types` imports the standard library only, `constants` imports `types`, `utils` imports both (ADR-1) |
| Test data | `testdata/` at the root | Every fixture, golden and capture, at the path of the package that uses it (`testdata/internal/cli/`); no `testdata` folder anywhere else (ADR-1) |

Import directions: the entry imports front ends and `app`; front ends import the backend; backend packages never import `cli` or `app`; concrete adapters (`terminal/tmux`, `terminal/fake`) are imported only by `app` and tests. `internal/archtest` checks the conventions (`TestImportDirections` checks these directions; ADR-1).

## Components

```mermaid
flowchart TD
    main["cmd/acp"] --> cli
    cli["internal/cli<br/>commands, output"] --> app
    app["internal/app<br/>wire composition"] --> scheduler
    app --> session
    app --> install
    app --> monitor
    scheduler["scheduler<br/>submit, admit, reconcile, close, rework"] --> task["task<br/>pure rules"]
    scheduler --> config["config<br/>config.yml, routes"]
    scheduler --> store[("store<br/>SQLite ledger")]
    scheduler --> provider["provider<br/>argv, canaries"]
    scheduler --> terminal["terminal.Host"]
    session["session<br/>identity, enrollment"] --> store
    session --> terminal
    terminal --> tmux["tmux"]
    terminal --> fake["fake"]
    monitor["monitor<br/>subagent summaries"] --> store
    install["install<br/>manifest, generations"] --> host[("host files<br/>agents, skills, hooks")]
    cli --> graph["graph<br/>layers, renderers"]
    cli --> usage["usage<br/>transcript tokens"]
    cli --> quota["quota<br/>reads and stores vendor quota"]
    cli --> dashproc["dashproc<br/>starts and stops the dashboard"]
    cli --> marketplace["marketplace<br/>Claude plugin install"]
    quota --> usage
    quota --> store
    cli --> buildinfo["buildinfo<br/>version facts"]
    cli --> update["update<br/>release check, replace"]
```

- **cmd/acp** is the entry point. It holds nothing but `main`, so the whole program is testable from `cli`.
- **cli** parses commands, enrolls the caller, enforces roles, calls the backend and prints.
- **app** is the composition root. It wires providers into the backend and decides the runtime choices, so everything else depends on small contracts.
- **task** holds pure rules for tickets, states, briefs, dependencies and write-scope leases. It has no I/O, so it is the cheapest to test and the safest to change.
- **config** loads `config.yml` over the embedded defaults with Viper, validates it strictly and computes routes. A schema change changes its `Generation()`.
- **store** is the SQLite ledger (pure Go, WAL, mode 0600): the one durable record of who owns what.
- **scheduler** is the single place tickets change state: submit, preview, admission, reconcile, close and rework. Admission reserves in a transaction, spawns outside it and records afterward.
- **session** resolves who is calling from process evidence and enrolls external agents; it never trusts a claimed name.
- **terminal** defines the `Host` contract with a tmux backend and an in-memory fake used by scheduler, CLI and the existing end-to-end tests.
- **provider** turns a ticket into a vendor command line (Claude, Codex, Gemini, generic) and runs flag canaries, so brief text never reaches argv and vendor flag drift is detected. It also holds the per-adapter pane hint (`PaneHint`), which cleans and caps pane text and today only recognises Claude input dialogs.
- **monitor** summarizes native subagents and the advisor from hook events, and decides each live ticket's activity (hook reading for the current attempt, else a labelled pane hint, else `unknown`); observation is never counted as managed work and never moves a ticket.
- **install** writes agents, the two ACP skills and subagent hooks for each host with a manifest, generations and rollback. The Claude Code band is not installed by ACP any more (ADR-3).

## A ticket from launch to close

```mermaid
sequenceDiagram
    actor O as Orchestrator
    participant C as acp CLI
    participant S as Scheduler
    participant L as Ledger (SQLite)
    participant P as Provider adapter
    participant T as tmux
    participant W as Worker agent
    O->>C: acp launch ROLE --brief FILE
    C->>C: resolve caller from process evidence
    C->>S: submit ticket
    S->>L: record ticket (Queued)
    S->>S: admission: priority, scope lease, capacity, quota
    S->>L: reserve attempt and lease (one transaction)
    S->>S: write brief to briefs/TICKET.md (0600)
    S->>P: build argv (fixed pointer, brief path in ACP_BRIEF_FILE)
    S->>T: spawn worker pane
    S->>L: record Running
    T->>W: start agent in pane
    W->>C: acp hook claude turn-start / turn-end (Claude hooks)
    C->>L: record activity (working, idle, waiting_input)
    W->>C: acp report TICKET --evidence ...
    C->>L: record Reported
    O->>C: acp close TICKET
    C->>S: verify owner and attempt
    S->>L: record Closed, release lease
    S->>S: remove brief file, run next admission pass
```

With `acp launch --wait` the orchestrator's command stays in the loop: it reconciles and admits each second until the ticket is Reported or ends, then prints the report.

If the spawn outcome is unknown the ticket is Uncertain and keeps its reservation until the terminal host proves absence. If a Running ticket's terminal vanishes it becomes Blocked and is never relaunched on its own.

## Data owned by each package

| Package | Owns |
|---|---|
| `task` | Types and rules for tickets, states, briefs, dependencies and leases; stores nothing |
| `config` | The parsed ruleset, routes and generation (from `config.yml` and the embedded default); reads files, writes none |
| `store` | The ledger: tickets, attempts, leases, events, enrolled sessions, quota readings, native subagent events, the latest hook activity reading per ticket and per unticketed agent process, and orchestrator messages with their delivery state (schema v13) |
| `scheduler` | No data of its own; moves tickets through states by writing the ledger |
| `session` | Process-evidence identities of enrolled callers (kept in the ledger) |
| `terminal` | Live panes and their identity (pane, process birth, attempt ID); nothing durable |
| `provider` | Argv construction rules and canary results; nothing durable |
| `monitor` | Derived summaries of native subagents, the advisor and ticket activity; reads the ledger |
| `install` | Manifest, generation backups, journal and lock under `<state>/acp/install/go/`; the files it manages in each host home |
| `cli` | Briefs written to `<state>/briefs/` through the scheduler; nothing else durable |

Everything ACP owns lives in one directory, `~/.acp/` (or `$ACP_HOME`): `config.yml`, custom roles in `roles/`, the ledger `acp.db` (with `-wal` and `-shm`), `briefs/`, setup state in `install/go/` and the update check cache. `XDG_*` variables do not move it. The `acp` binary and the files setup writes into other tools' folders (`~/.claude`, `~/.gemini`, `~/.cursor`, `~/.codex`, `~/.agents`) stay where they are. When `~/.acp` does not exist but the old `~/.config/acp` or `~/.local/state/acp` (or the same under an absolute `XDG_CONFIG_HOME` or `XDG_STATE_HOME`) does, the first `acp` command that changes data (never `hook` or a read-only command) copies them into `~/.acp` ([ADR-1](ADR.md#adr-1-product-and-code)).

## Security boundaries

- Brief text never goes in argv or the environment; it travels in a private file (0600, directory 0700) named by `ACP_BRIEF_FILE`, and argv carries a fixed pointer after `--`.
- Text from tickets, reports and terminals is untrusted: escape sequences and control characters are stripped on ingestion in `cli`. Pane text read for an activity hint (the visible screen plus 40 lines of scrollback, only for adapters that have a hint) is cleaned and capped at 8 KB, reduced to one state word, and never stored, shown or logged.
- Activity is observation only: a reading never moves a ticket or kills a pane, and a turn hook is attributed by process evidence and attempt, never by `ACP_TICKET`.
- Messages (`acp send`) reach only a ticket's owning orchestrator's worker, are one line of printable text (no control or bidi characters, at most 4 KB), travel to tmux on stdin and never in argv, and are delivered only after a hook reports the current attempt idle; a send that fails or times out is never retried, so a message is never typed twice.
- Identity comes from process evidence (pid plus start time, pane birth, attempt ID), never from a claimed name; a reused terminal address is refused.
- Roles are enforced: only an orchestrator, or the user through `acp dashboard --actions`, launches, closes, reworks or sends messages, a managed worker cannot enroll as orchestrator, `acp role worker` does not demote an external (unmanaged) orchestrator (a native subagent shares its parent's session, ADR-2), and acceptance is for the owner, or the user through `acp dashboard --actions`.
- A managed worker cannot change ACP config, roles or the installation: `config set|unset|init|edit`, `roles add|edit`, `setup` (except `--plan` and `--rollback --dry-run`), `update` (except `--check`), `dashboard --stop` and installing completion refuse it. It is recognised by the process evidence behind roles, and also by `ACP_TICKET`; if the terminal inventory cannot be read, the command is refused. Reading stays allowed. Claude workers get `acp role`, `report`, `status`, `help` and `doctor` pre-approved, nothing else of `acp` (ADR-2).
- Write scopes are compared as paths anchored at each ticket's working directory, so different repositories and worktrees do not block each other. An omitted `--paths` still blocks every writer. A relative scope of a ticket without an absolute working directory blocks every anchored scope (ADR-2).
- The ledger and its `-wal` and `-shm` files are mode 0600.
- Configuration is strict (unknown keys, wrong types and duplicates fail) and the environment never becomes configuration; `ACP_TICKET`, `ACP_ROLE`, `ACP_ATTEMPT` and `ACP_BRIEF_FILE` are set for workers only.
- `acp setup -g` is the only way to write the real home; without `-g` or `--home`, `acp setup --apply` refuses. Writes are journaled and backed up, and rollback refuses on drift. Running it again is a no-op when nothing changed: owned files are replaced in place and ACP hooks are found by program name, so `settings.json` keeps one ACP entry per event (ADR-3).
- A vanished Running worker is Blocked, never auto-relaunched, and rework never frees the scope of a live (Running, Reported, Uncertain) process.

## Added in 0.4

| Module | Job |
|---|---|
| `buildinfo` | One answer to "what is installed": version facts, host CLI versions, install stamp |
| config commands | `acp config path/show/validate/edit/init/set` and `acp roles`, strict validation and atomic 0600 writes |
| `usage` | Read-only, opt-in usage collector for Claude (and Gemini, unverified); cached for a minute, reported as `usage` in `acp state --json`, not fed to quota severity (ADR-2) |
| `graph` | One pure model and renderers (text, Mermaid, DOT, JSON) for `acp graph` and `GET /api/graph` (ADR-1) |
| `update` | `acp update`: release check, SHA-256 verified download, atomic replace (ADR-3); then the new binary runs `acp setup -g` when the home was installed by it. When Homebrew manages `acp`, it runs `brew update` and `brew upgrade` instead |

Still planned: a command registry in `cli` that also drives dispatch (ADR-1; the help table already exists) and the stepwise migration of the remaining packages into the foundation layout (ADR-1). The order and open items are in [TODO.md](TODO.md).

## Hosts and roles

`acp setup` installs the following. Formats follow each vendor's documentation; only `claude` has been tested against a real CLI.

| | Claude Code | Gemini CLI | Cursor | Codex CLI |
|---|---|---|---|---|
| Agents | `~/.claude/agents/acp-<role>.md` | `~/.gemini/agents/acp-<role>.md` | `~/.cursor/agents/acp-<role>.md` | `~/.codex/agents/acp-<role>.toml` |
| Skills `acp-orchestrator`, `acp-worker` | `~/.claude/skills/` | `~/.agents/skills/` (shared) | `~/.agents/skills/` (shared) | `~/.agents/skills/` (shared) |
| Command rules | none | none | none | `~/.codex/rules/acp.rules` |
| Hooks file | `~/.claude/settings.json` | none | `~/.cursor/hooks.json` | `~/.codex/hooks.json` |
| Hook events | `SessionStart`, `SubagentStart`, `SubagentStop`, `UserPromptSubmit`, `Stop`, `PermissionRequest`, `PostToolUse` | none (no documented subagent hook) | `subagentStart`, `subagentStop` | `SubagentStart`, `SubagentStop` |

- The Claude Code band (`krafterlabs-core`) is a plugin in the `skills` marketplace, not part of ACP; `acp setup -g` installs it, and the `acp` plugin with the ACP skills, through `claude plugin` (ADR-3). It reads `acp state --json`, `acp quota status --json` and runs `acp tui`.
- Hook entries are merged, never replaced: foreign hooks are kept and rollback restores them. Hook commands call `$HOME/.local/bin/acp`, not `acp` from `PATH`.
- Codex agent files cannot enforce read-only, so code-reviewer and arc-reviewer carry a read-only instruction there. Cursor enforces `readonly: true`.
- `acp hook` never stores the `user_email` Cursor sends on stdin.
- Setup state (manifest, generation backups, journal, lock) lives in `~/.acp/install/go/`. A second apply with the same bytes changes nothing; a symlink, an unowned file or an edited owned file is a conflict and nothing is written. `acp setup --rollback --generation N` restores a recorded generation, and `0` removes everything ACP manages.

### Custom roles

A role is one Markdown file with a one-line `description`, `access: read|write`, an optional `tools` list and a body:

```
---
name: security
description: Audits a change for vulnerabilities. Read-only.
access: read
tools: [Read, Grep, Glob, Bash]
---
You are the ACP security reviewer. ...
```

`tools` may hold `Read`, `Grep`, `Glob`, `Edit`, `Write`, `Bash`, `WebFetch` and `WebSearch`; a `read` role cannot list `Edit` or `Write`. Claude gets the names as they are, Gemini gets its own names (and `run_shell_command(acp)` for a read role's shell). Cursor and Codex have no tool list and follow `access`. Omitted, a write role gets `Read, Grep, Glob, Edit, Write, Bash` and a read role `Read, Grep, Glob, Bash`.

Built-in roles are implementer, researcher, code-reviewer, arc-reviewer, ui-designer and general (no persona). `orchestrator` is a session role (who may launch and accept), not a job role. Put your own in `~/.acp/roles/` (or `$ACP_HOME/roles/`); `acp setup` installs them as `acp-<name>` for every host above, and a file with a built-in's name replaces it. `acp doctor` reports a malformed file. A route in `config.yml` picks each role's models; a role with none takes `routes.default` or, if it only reads, `routes.default_read`.

## Environment

| Variable | Use |
|---|---|
| `ACP_HOME` | Use this directory instead of `~/.acp` for everything ACP owns (no migration runs) |
| `ACP_BACKEND` | `fake` selects the in-memory terminal (tests); default is tmux |
| `ACP_TMUX_SOCKET` | tmux socket name for isolated runs |
| `ACP_INSTALL_HOME` | With `acp setup -g`, install into this scratch directory instead of the real home (used by tests and `make setup DRY_RUN=1`) |
| (config) `default_role` | `ask` (default; behaves as `orchestrator`, and `acp setup -g` on a terminal asks once), `orchestrator` or `none`: Claude Code's `SessionStart` hook (`acp hook claude session-start`) enrolls an agent you start yourself in that role. An ACP worker, or an agent already enrolled, is left as it is. A native subagent runs inside its parent's session and is not enrolled separately |
| (config) `keep_awake` | `ask`, `yes` or `no`: with `yes` each worker runs under `caffeinate -i` (macOS) or `systemd-inhibit` (Linux) so the computer does not idle-sleep while it works. On Linux ACP blocks only what polkit allows the worker's own session, probed in its pane: sleep and idle, idle only, or nothing (ADR-2) |
| `ACP_TICKET`, `ACP_ROLE`, `ACP_ATTEMPT`, `ACP_BRIEF_FILE` | Set for workers by the scheduler; never read as configuration |
| `ACP_AGENT_SCAN` | Dashboard: `off` stops it listing agent processes that run without an ACP role |
| `ACP_THEME` | CLI colors: `light` or `dark` theme |
| `ACP_UPDATE_LATEST_URL`, `ACP_UPDATE_BASE_URL`, `ACP_UPDATE_BIN` | `acp update` mirrors and test targets; https only (http to localhost), redirects may not leave https |

A relative `ACP_HOME` is made absolute. `XDG_CONFIG_HOME` and `XDG_STATE_HOME` are read only to find a pre-`~/.acp` install, and only when absolute.

`acp setup -g` installs agents, skills and hooks into your real home. Preview first with `acp setup -g --plan` or `make setup DRY_RUN=1`; roll back with `acp setup -g --rollback`. Without `-g` or `--home`, `acp setup --apply` refuses.

## Configuration

The operator file is `config.yml`:

- `~/.acp/config.yml`, or `$ACP_HOME/config.yml` when `ACP_HOME` is set.
- No file means the embedded defaults.
- Read with Viper. Named maps (providers, profiles, models, scoring) merge field by field at any depth; lists replace whole. Keys are case-insensitive and stored lowercase. Unknown keys, wrong types and duplicate keys are errors. Environment variables never become configuration.

The default `review` profile (used by the code-reviewer and arc-reviewer roles) is Claude Opus, medium effort, read-only, so it launches on a default machine. `codex_review` follows it in each of those routes. To review with Codex first, override it in `config.yml`: `profiles: {review: {provider: codex, model: "", model_ref: operator_review_model}}`, and map `operator_review_model` to an approved Codex model; until that reference resolves, preview reports `cannot launch`.

Example: [configs/example.yml](../configs/example.yml). Changing the schema changes the config generation, so regenerate the route goldens only after checking the diff is just that line.

## Web dashboard (ADR-4)

Status: the console is built. `acp dashboard` reads; `acp dashboard --actions` adds accept, fail, stop, rework, message and launch (ADR-4). Queue control, `tail` and the settings editor are planned.

**Principle.** The dashboard has no logic and no data of its own. Everything it shows is the stdout of an `acp ... --json` command, and everything it does is an `acp` command. If a screen needs a fact the CLI cannot print, the CLI gets it first (with tests), so scripts, the band and the dashboard share one implementation.

**Packages (front ends; import foundation only).**

- `internal/dashserver`: the HTTP server. `Runner` (a seam with a real implementation that re-executes the running binary through `os.Executable`, and a test fake) runs one command and returns stdout, or streams a long-running one. Handlers are thin: check Host and Origin, run the command, copy stdout. No ledger, no config, no scheduler imports.
- `web/` (at the repository root, beside `configs/`): `web/index.html` and `web/embed.go` (package `web`, `//go:embed index.html`, exports `Index() []byte`). The page is an asset, so it lives outside `internal/`, as `configs/default.yml` does. Plain JavaScript and inline SVG, no framework, no build step, no fonts, images or external request (the font stack falls back to the system font). Size budget: `index.html` at most 48 KB, and the whole dashboard (server plus page) adds about 0.5 MB to the release binary (measured 512 KB with `-ldflags="-s -w"`; the page is 21 KB, `internal/dashserver` 7 KB, the rest is the standard library HTTP server and its HTTP/2 code). The page size is checked by a test. The server uses the standard library only, so no new dependency.
- `internal/cli/dashboard.go`: `acp dashboard [--port N] [--open] [--json]`. Prints the URL. It is the only place that joins `dashserver` and `web`.
- `internal/archtest` learns the two packages: backend packages never import `dashserver` or `web`; `dashserver` imports no backend package; `web` imports only `embed`.

**Page stack (ADR-4).** `web/src` is a Vite app (React, TypeScript, Radix, cmdk, plain CSS over the tokens in rem; ADR-4); `web/dist` is built output, git-ignored, produced by `make web` (ADR-4) and embedded; a checkout without it still compiles and serves a "not built" page. The server serves `index.html` and `/assets/*` from it. Design reference: https://claude.ai/artifact/N8kvqwmgXVNongtvGUhRPX.

To work on the page with hot reload, keep a dashboard running and run `ACP_DASHBOARD_URL=<its URL> npm --prefix web run dev`, then open `http://localhost:5173/` (ADR-4).

**Background start (ADR-4).** A foreground `acp dashboard` writes `<state>/dashboard.json` (`pid`, `port`, `url`, `build`, `birth`; file 0600 in a 0700 folder) once it listens and removes it on exit. `acp dashboard --ensure` reads it: if the pid is alive and the page answers, it prints that URL and starts nothing; otherwise it starts the same executable detached (own session, no terminal, the worker environment names removed), waits up to 5 seconds for the file, and prints the URL. It stops an old dashboard only when the process at `pid` still has the recorded `birth` (start time); otherwise it signals nothing and says the port is held. The Claude Code band's Dashboard button runs `acp dashboard --ensure --open`.

**Process model.** `acp dashboard` is one foreground process. It binds `127.0.0.1:PORT` (default `dashboard.port`, 6900; the flag wins). There is no way to bind another address: the dashboard is local only by decision (a request on any other Host is refused anyway). It stops on Ctrl-C: open event streams are cancelled with the server, which kills the `acp watch --json` children. The server runs `acp watch --json --follow`, which stays quiet and alive when every ticket has settled. It exits at once only while there is no ledger, or on an error; the server then restarts it after 5 seconds on the same open stream.

**HTTP contract (the only endpoints).**

- `GET /`: the page. Host check only.
- `GET /api/state`: stdout of `acp state --json`: counts, tickets (with `activity` for live ones), quota pools, running agents, terminals, ruleset generation. Phase 2 adds `held` per ticket, `queue_paused`, and tokens and cost per ticket.
- `GET /api/graph`: stdout of `acp graph --json`. The page does not call it.
- `GET /api/config`: stdout of `acp config show --effective --json`; `GET /api/config/keys`: stdout of `acp config keys --json` (phase 5).
- `POST /api/detail`: body `{"ticket": "..."}`, needs the actions code like `/api/do`; stdout of `acp status --detail --json TICKET` (brief and last report).
- `GET /api/events`: `text/event-stream`. Each line of `acp watch --json --follow` is one `data:` event; a `: ping` comment every 15 seconds. All connections share one child: a late one first gets up to the last 500 events, one that stops reading is disconnected, and the child's process group is killed when the last one leaves.
- `POST /api/quota`: stdout of `acp quota --json`; the page calls it once a minute. `POST /api/quota/refresh`: stdout of `acp quota --json --refresh`, for the Refresh button.
- `POST /api/do` (phase 4): body `{"cmd": "stop|pause|resume|hold|release|priority|send|close|rework|queue-pause|queue-resume|config-set", "args": [...]}`. The server holds a fixed table from `cmd` to an argv template; it never runs a free-form command, and user text is passed after `--` as the CLI rules require. The response is the command's own `--json` output.
- There is no token (ADR-4). Host must be `127.0.0.1:PORT` or `localhost:PORT`; Origin, when present, must equal `http://<Host>`, and a POST must carry it; a `Sec-Fetch-Site` header, when present, must be `same-origin` or `none`; no CORS headers. Anything else is 403. A failing command is 502 with `{"error": first line of stderr, "exit_code": N}`. Text from tickets and terminals is already cleaned by the CLI (`safe()`); the page still inserts it with `textContent`, never `innerHTML`.

**CLI additions (phase 2; each tests first).**

- Store and scheduler core: migration 12 adds `tickets.held` and a `control(key, value)` table; `Scheduler.Hold`, `Release`, `SetPriority`, `PauseQueue`, `ResumeQueue`; admission skips a held ticket (reason `held by owner`) and every queued ticket while the queue is paused (reason `queue paused`); running work is never touched; a held ticket whose prerequisite breaks still goes Stale.
- `acp handover [--json] --to SESSION TICKET...` moves tickets to another orchestrator. Operator only; the old owner must have ended and the new one must be live (`acp role` prints a session's id).
- `acp pause TICKET... | --queue` and `acp resume TICKET... | --queue` (hold and release; `--json`; `--queue` needs `--operator`); `acp priority TICKET low|normal|high` changes a queued ticket (`acp queue` stays an alias of `acp status`); `acp state --json` gives each queued ticket its `position` in launch order and its `priority`.
- `acp config keys --json` (key path with `<name>` placeholders for maps, kind, default, short doc from a constants table), `acp config get KEY [--json]`, `acp config show --effective --json`.
- `acp tail TICKET [--lines N] [--json]`: the last N lines (default 40, at most 200) of the ticket's terminal, cleaned of control sequences; refuses a ticket that has no terminal.
- `acp state --json` gains `held`, `queue_paused`, and (after the session join) `tokens` and `cost` per ticket.

**Screen layout.** One window, six screens in a top bar; the state word plus a shape is always shown, colour is the second signal. Sizes: the board is at most 1280 px wide; below 860 px it becomes one column.

```
 ACP   Agents  Queue  Events  Graph  Progress  Config        12:41  127.0.0.1:6900  [Pause queue]
 ------------------------------------------------------------------------------------------------
  3 running   1 needs review   3 queued   1 blocked   cost --
 +----------------------------------------------------------------------------------------------+
 | Agent                | last hour (lane: state segments)                  | Now               |
 | grok-session-usage   | ....====================================         | o Running  writing |
 | pricing-config       | ======================+++++++++++++++++          | <> Needs review    |
 | cost-column          | ====......xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx         | ^ Blocked          |
 +----------------------------------------------------------------------------------------------+
 +--------------------------------------+  +------------------------------------------------+
 | pricing-config                       |  | Terminal (last 40 lines, cleaned)               |
 | State, role, provider, scope, tokens |  | go test -race ./internal/config                 |
 | Report                               |  | ok  acp/internal/config 0.41s                   |
 | [Send] [Pause] [Force stop] [Accept] |  |                                                 |
 +--------------------------------------+  +------------------------------------------------+
```

- Agents: the lane board above plus the detail panel for the selected row; actions are Send message, Pause (hold) or Resume, Force stop (asks to confirm, names the ticket), and Accept or Rework for a reported ticket.
- Queue: queued tickets in admission order with their reason, Move up (priority), Hold or Release, Drop, and one Pause queue switch.
- Events: newest first, filters All, State, Stalled, Quota; keeps the last 200.
- Graph: dependency layers left to right as SVG boxes; outline is the state; click opens the agent.
- Progress: counts by state; per provider the five-hour and seven-day bars with a tick at the weekly ceiling; tokens and cost per role when known.
- Config: the form is generated from `config keys --json`; Validate runs `acp config validate` on the candidate and shows every error together; Save writes only after validation passes; routes, profiles, ceilings and pricing can be added or edited.

**Design tokens (from the approved mock).** Paper `#E7ECE9`, panel `#F3F6F4`, ink `#17262B`, line `#C5D0CB`; states: running `#0E8A8C` (circle), needs review `#C58A12` (diamond), blocked `#B23B2A` (triangle), paused `#5A5FC4` (double bar), done `#6E808A` (square); dark theme swaps the same tokens. One grotesk family (Schibsted Grotesk) with tabular figures; monospace only inside terminal panes. Visible focus rings, `prefers-reduced-motion` respected, keyboard operation of every row and button.

**Permissions.** Reading needs nothing. With `--actions`, the page sends `POST /api/do` with the one-time code, and the server runs the matching `acp ... --operator` command, which the CLI accepts only from that dashboard (AGENTS.md section 7, ADR-4).

## Verify pipeline and merging

Releases: on a push to `master` that changes `CHANGELOG.md` (or a hand-pushed `v*` tag), the `version` job of `release.yml` (1-core runner) reads the newest `## [X.Y.Z] - date` heading in `CHANGELOG.md` with `scripts/release-version.sh`. If `vX.Y.Z` is not tagged yet, it creates the tag through the REST API and the `release` job checks it out and runs GoReleaser and the provenance attestation in the same workflow; a version below the latest tag fails the job. If there is nothing to tag but `[Unreleased]` has entries, the run warns (`scripts/release-pending.sh`, ADR-5). A hand-pushed `v*` tag runs the same `release` job (ADR-5). With the `HOMEBREW_TAP_TOKEN` secret set, the job then runs `scripts/publish-tap.sh`: it uploads the archives and checksums to a release on `homebrew-tap` and opens the formula pull request there, so Homebrew installs keep working when this repository is private. The attestation is skipped for a private repository.

`make verify` runs `scripts/verify.sh`: named stages (fmt, vet for linux and both darwin targets, check-generated, tidy, build, vuln (govulncheck), unit, race, cmd-race, scripts, no-python, goreleaser-check, goreleaser-snapshot, setup-dry-run) that stop at the first failure and print PASS or FAIL with seconds per stage. `make verify` leaves out `unit`, since `race` runs the same tests. `scripts/verify.sh fast` runs fmt, vet, check-generated, build and unit tests; the pre-push hook uses it and skips docs-only pushes. `make ci` is an alias of `make verify`. CI is two jobs (ADR-5). `ci` runs on 2-core `ubuntu-latest` (1 core hit the 15-minute limit) and `ci-ok` runs on the 1-core `ubuntu-slim` runner. `ci` checks out, greps for committed merge conflict markers (no toolchain, on every change), decides what changed with `dorny/paths-filter`, and then runs the Go stages in one `verify` step, the GoReleaser stages and actionlint when release files change, and the web steps when `web/**` changes. Only named documentation paths skip the Go stages; everything else counts as code, because tests read embedded skill files, `configs/` and `testdata/`. It skips drafts. A pull request runs every stage except `cmd-race`; the nightly run on `master` and a manual run add `cmd-race` (the three-pass flake check, about 2 of the 4 minutes). There is no run on a push to `master`: the ruleset requires an up-to-date branch, so that run would repeat the pull request run on the same tree. Caching is the built-in caching of `setup-go` (module and build cache, keyed on `go.sum`) and `setup-node` (npm); nothing is hand-built, and test results are never cached (`-count=1`). `scripts/test-ci.sh` holds these rules. The race stage writes a coverage profile; the `cover` stage fails below the 77% floor in `codecov.yml`. There is no Codecov upload (ADR-5). `make verify` needs `goreleaser` on `PATH` locally; without it the `goreleaser-check` stage fails. `make ship` runs `make verify` and then pushes the current branch (never master, never with a dirty tree, never forced).

`master` takes pull requests only. The `ci-ok` check runs on every pull request, but tests and builds run only when code changes. When `ci` passes, `ci-ok` also approves the pull request as the GitHub Actions bot (a failed approval never turns `ci-ok` red), and one approval is required to merge. Any new commit on the branch discards the approval and the bot approves again after CI passes on the new commit. Pull requests from forks, drafts and Dependabot are not auto-approved.


## CLI reference

Run `acp`, `acp help`, `acp -h` or `acp --help` for the grouped top-level summary, `acp help COMMAND` or `acp COMMAND -h` for one command (description, usage, flags with defaults, example; exit 0, on stdout). Aliases: `pick` maps to `launch`, `queue` maps to `status`, and `--version` maps to `version`.

Standard exit codes defined in `internal/cli`:

- `0`: success (also returned by `acp` with no arguments, `acp help`, and `acp hook` on soft-ignored payload/store errors).
- `1`: runtime, validation, permission, ownership, or operational error.
- `2`: usage error on stderr (unknown command, missing or invalid positional arguments, invalid or mutually exclusive flags).
- `3`: ticket is in `queued` state (returned by `launch` when the submitted ticket stays queued after `Tick`, and by `status TICKET` when the requested ticket is queued).

When the command line includes `--json` (or `-json`) and the process exits with code `1` or `2`, stderr carries the usual `acp COMMAND: message` line and an additional JSON object on the next line (`error`, `exit_code`, `command`, `kind`).

Flags may appear before or after positional arguments on commands that use the flag parser (`--` stops reordering), except `acp hook`, which does not parse flags.

| Command | Aliases | Purpose | Who may run it |
|---|---|---|---|
| `acp role` | | Enroll the caller process as `worker` or `orchestrator` | Orchestrator, worker (`worker` only), operator |
| `acp launch` | `pick` | Submit a scoped ticket or preview routing | Orchestrator (`--preview`: anyone) |
| `acp status` | `queue` | Show one ticket or list all tickets | Anyone (operator, orchestrator, worker) |
| `acp report` | | Report work done and verification evidence for a ticket | Worker (owning `worker` session `run-<TICKET>`) |
| `acp close` | | Accept, fail, or drop a ticket and run a scheduler pass | Orchestrator (ticket owner) |
| `acp rework` | | Bump ticket generation, requeue it, and update dependents | Orchestrator (ticket owner) |
| `acp send` | | Queue one line for a running worker; delivered at its next idle turn | Orchestrator (ticket owner) |
| `acp stop` | | Force-stop queued or live tickets you own: kills the worker and drops the ticket | Orchestrator (ticket owner) |
| `acp watch` | | Monitor tickets and print an event per change | Anyone |
| `acp quota` | `acp quota status` | Display current non-expired provider quota readings | Anyone (operator, orchestrator, worker) |
| `acp dashboard` | | Serve the local web dashboard | Anyone (read-only in this version) |
| `acp doctor` | | Check config, ledger, terminal host, providers, roles, tmux, and PATH | Anyone (operator, orchestrator, worker) |
| `acp tick` | | Run one scheduler pass (reconcile terminals, admit queued tickets, deliver pending messages; `--json`) | Anyone (operator, orchestrator, worker) |
| `acp version` | `--version` | Print the `acp` version (`--json` for build metadata) | Anyone |
| `acp config` | | Show, validate, initialize, set, or edit `config.yml` | Operator |
| `acp roles` | | List, show, add, edit, remove or restore agent roles | Operator |
| `acp graph` | | Print ticket dependency graph (`text`, `--layers`, `--mermaid`, `--dot`, `--json`) | Anyone |
| `acp completion` | | Install or print shell completions (`bash`, `zsh`, `fish`) | Anyone |
| `acp update` | | Check for or install a newer `acp` release | Operator |
| `acp setup` | | Preview, install, or roll back agents, skills, and hooks for every host (`-g`) | Operator |
| `acp state` | | Print a human summary or schema v1 JSON snapshot of control-plane state | Anyone (operator, orchestrator, worker) |
| `acp hook` | | Ingest a host subagent or advisor hook payload from stdin | Host agent hooks (not run manually) |
| `acp help` | `-h`, `--help` | Print the grouped summary or one command's help | Anyone |

### `acp role`

Enroll the calling process's agent ancestor as `worker` or `orchestrator` and print its session ID and capabilities. `driver` is accepted as an alias of `worker`.

- **Usage**: `acp role [--json] worker|orchestrator`
- **Flags**:
  - `--json` (`bool`, default `false`): output JSON (`session`, `role`, `capabilities`).
- **Required arguments**: `worker|orchestrator` (exactly one positional argument).
- **Exit codes**: `0` enrolled; `1` no agent ancestor found, terminal host error, managed worker attempted `orchestrator`, or an external enrolled orchestrator attempted `worker`; `2` missing, extra, or invalid role argument, or invalid flag.
- **Who may run it**: operator or external agent (`worker` or `orchestrator`); managed worker (`worker` only).
- **Example**:
  ```
  acp role orchestrator
  ```

### `acp launch` (alias `acp pick`)

Submit a scoped ticket and run one scheduler pass, preview routing without creating state (`--preview`), or block until the worker reports (`--wait`).

- **Usage**: `acp launch [--preview | --wait [--timeout D]] [--brief FILE | --text TEXT] [flags] ROLE[/KIND] [PRIORITY]`
- **Flags**:
  - `--preview` (`bool`, default `false`): show routing explanation without writing state or submitting a ticket.
  - `--wait` (`bool`, default `false`): after submitting, reconcile and admit each second until the ticket is `reported`, `closed`, `failed`, `dropped`, `blocked` or `stale`, then print the last report (with `--json`: `ticket`, `state`, `reason`, `evidence`, `timed_out`). Exclusive with `--preview`.
  - `--timeout` (`duration`, default `30m`): with `--wait`, stop waiting after this long; the worker keeps running.
  - `--brief` (`string`, default `""`): path to a file containing the brief text (cannot be used together with `--text`).
  - `--text` (`string`, default `""`): inline brief text.
  - `--paths` (`string`, default `""`): comma-separated write-scope glob patterns (omit both `--paths` and `--read-only` for unbounded write scope).
  - `--read-only` (`bool`, default `false`): request a read-only scope (mutually exclusive with `--paths`).
  - `--after` (`string`, default `""`): comma-separated prerequisite ticket IDs.
  - `--name` (`string`, default `""`): short task name (max 200 bytes).
  - `--cwd` (`string`, default `""`): working directory for the worker; empty means the caller's. It is recorded as an absolute path, and relative `--paths` are resolved against it.
  - `--receipt` (`string`, default `""`): caller-supplied idempotency key to reuse on retry without creating a duplicate ticket.
  - `--allow` (`string`, default `""`): comma-separated providers the caller consents to (applied in `--preview` routing; not passed on submit).
  - `--provider` (`string`, default `""`): run this ticket only on the named provider. It counts as consent for that provider, is stored with the ticket (a queued or reworked ticket keeps it), prints a warning from 7/10 of a quota ceiling, and fails when the role's route has no profile of that provider. Ceilings still apply.
  - `--review` (`string`, default `""`): review a `reported` ticket. The new ticket is read-only, runs in that ticket's folder, is owned by the same orchestrator, and its brief carries the task and the report. `--text` adds instructions. Not with `--paths`, `--worktree`, `--receipt` or `--preview`.
  - `--worktree` (`bool`, default `false`): give the ticket its own git worktree and branch (`acp/<name>-<id>`) under `~/.acp/worktrees/`, from the current `HEAD`, so two tickets can write the same files at once. The worker is told to commit there. Needs a git repository and relative `--paths`; not with `--receipt`. ACP never merges or deletes a worktree: merge the branch yourself and remove it with `git worktree remove` (git keeps one with uncommitted work). Uncommitted and ignored files are not copied, a dependent ticket does not see unmerged work, and Gemini CLI asks to trust each new folder.
  - `--score` (`[]string`, repeatable, default empty): routing score in `name=N:reason` form (`scope` 0..3, `uncertainty` 0..3, `impact` 0..3, `coordination` 0..2; reason required when `N > 0`).
  - `--json` (`bool`, default `false`): output JSON (`Explanation` for `--preview`, or ticket/state/receipt summary on submit).
- **Required arguments**: `ROLE[/KIND]` (`ROLE` required, `/KIND` optional). Optional `PRIORITY` (`low`, `normal`, or `high`; default `normal`). Non-whitespace brief text (max 32768 bytes) via `--brief` or `--text` is required at validation time.
- **Exit codes**: with `--wait`: `0` reported or closed, `1` failed, dropped, blocked, stale or timed out, `3` still queued at the timeout. Otherwise: `0` preview succeeded, or ticket submitted and not `queued`; `1` file read error, brief validation error, caller not enrolled as `orchestrator`, unknown role route, unknown prerequisite or cycle, or scheduler/store error; `2` missing/extra positional args, unknown `PRIORITY`, malformed `--score`, `--read-only` combined with `--paths`, or invalid flag; `3` ticket submitted and remains `queued`.
- **Who may run it**: anyone when `--preview` is set; enrolled `orchestrator` otherwise.
- **Example**:
  ```
  acp launch implementer normal --name "Add CLI tests" --paths "internal/cli/**" --text "Add unit tests for flag parsing"
  acp launch --wait --timeout 20m implementer --paths "internal/cli/**" --text "Add unit tests for flag parsing"
  ```

### `acp status` (alias `acp queue`)

Show one ticket or list all tickets in the ledger.

- **Usage**: `acp status [--json] [TICKET [--detail]]`. `--detail` adds the ticket's `brief` and its last `report`.
- **Flags**:
  - `--json` (`bool`, default `false`): output JSON (single ticket object if `TICKET` is given, or array of ticket objects).
- **Required arguments**: none (`TICKET` is optional; if more than one positional argument is passed, all tickets are listed).
- **Exit codes**: `0` queue listed, or `TICKET` found and not `queued`; `1` `TICKET` not found or store/config error; `2` invalid flag; `3` `TICKET` given and its state is `queued`.
- **Who may run it**: anyone (operator, orchestrator, worker).
- **Example**:
  ```
  acp status --json
  ```

### `acp report`

Record work completion and verification evidence for a ticket owned by the calling worker session.

- **Usage**: `acp report --evidence TEXT [--verdict pass|fail] [TICKET]`
- **Flags**:
  - `--evidence` (`string`, default `""`, required): non-whitespace summary of what was done and how it was verified.
  - `--json` (`bool`, default `false`): print `{"ticket":ID,"action":"report","state":STATE}` (next release).
  - `--verdict` (`string`): `pass` or `fail`. Required on a review ticket, refused on any other.

With `review_required: [ROLE, ...]` in `config.yml` (default empty), `close` accepts a ticket of those roles only when the latest review of its current attempt says `pass`. A rework starts a new attempt, so it needs a new review. Review tickets need no review.
- **Required arguments**: `--evidence` is required; `TICKET` is required as a positional argument unless `$ACP_TICKET` is set and no positional argument is passed.
- **Exit codes**: `0` reported; `1` unknown caller, caller is not the ticket's worker session (`run-<TICKET>`), invalid state transition, or store/config error; `2` missing `TICKET` (and `$ACP_TICKET` unset), >1 positional arg, missing/blank `--evidence`, or invalid flag.
- **Who may run it**: the worker owning the active session for `TICKET`.
- **Example**:
  ```
  acp report parser --evidence "go test -race ./internal/cli/... passed"
  ```

### `acp close`

Accept, fail, or drop a ticket as its owning orchestrator and run one scheduler pass.

- **Usage**: `acp close [--failed|--dropped --reason TEXT [--operator]] [TICKET]`
- **Flags**:
  - `--failed` (`bool`, default `false`): close the ticket as `failed` (mutually exclusive with `--dropped`).
  - `--dropped` (`bool`, default `false`): close the ticket as `dropped` (mutually exclusive with `--failed`).
  - `--reason` (`string`, default `""`): reason text (required non-whitespace when `--failed` or `--dropped` is set).
  - `--json` (`bool`, default `false`): print `{"ticket":ID,"action":"close","state":STATE}` (next release).
  - `--operator` (`bool`, default `false`): fail or drop a ticket you do not own, for one whose orchestrator is gone. From a terminal it needs `--failed` or `--dropped` and never accepts work; the actions dashboard may also accept. A managed worker is refused. `rework`, `send` and `launch` also take `--operator`, only from that dashboard.
- **Required arguments**: `TICKET` is required as a positional argument unless `$ACP_TICKET` is set and no positional argument is passed.
- **Exit codes**: `0` closed and ticked; `1` caller not `orchestrator`, caller does not own the ticket, missing reason for `--failed`/`--dropped`, invalid state transition, or store/kill/tick error; `2` missing `TICKET`, >1 positional arg, `--failed` and `--dropped` both set, or invalid flag.
- **Who may run it**: enrolled `orchestrator` that owns the ticket; with `--operator`, the operator.
- **Example**:
  ```
  acp close parser --failed --reason "unit tests failed on race check"
  ```

### `acp send`

Queue one line of text for a running worker and deliver it at the worker's next idle turn.

- **Usage**: `acp send [--json] TICKET MESSAGE`
- **Flags**:
  - `--json` (`bool`, default `false`): print `ticket`, `message` (ID), `state` (`pending`, `delivered`, `failed`) and `reason`.
- **Required arguments**: `TICKET`, then the message; words after the ticket are joined with single spaces. The message is one line of printable UTF-8, at most 4 KB, with no control or bidi-override characters.
- **Delivery**: the message is stored as `pending` for the ticket's current attempt. `acp send`, `acp tick` and the `acp launch --wait` loop each try delivery: a message goes out only when the ticket is Running or Reported and its last hook reading for that attempt is `idle` (never a pane guess), one message per idle turn, oldest first. Delivery marks the worker `working`, pastes `[acp message from your orchestrator] TEXT` as a bracketed paste through a tmux buffer loaded from stdin (the text never reaches argv), waits 200 ms and presses Enter. A failed or timed-out send is marked `failed` and never retried; a pending message fails when the ticket ends or is relaunched.
- **Exit codes**: `0` queued (and possibly delivered or failed, see the output); `1` caller not `orchestrator`, caller does not own the ticket, ticket not Running or Reported, invalid message text, or store error; `2` missing ticket or message, or invalid flag.
- **Who may run it**: enrolled `orchestrator` that owns the ticket.
- **Example**:
  ```
  acp send parser use the v2 client, not v1
  ```

### `acp stop`

Force-stop queued or live tickets you own: kills the worker and drops the ticket.

- **Usage**: `acp stop [--json] --reason TEXT (TICKET... | --all)`
- **Flags**:
  - `--reason` (`string`, required): reason text for the stop.
  - `--all` (`bool`, default `false`): every `queued`, `reserved`, `running`, `reported`, `blocked` or `uncertain` ticket the caller owns.
  - `--json` (`bool`, default `false`): print `{"stopped":[{"ticket":ID,"name":NAME}],"skipped":[{"ticket":ID,"reason":TEXT}]}`.
- **Behaviour**:
  - Orchestrator only; each ticket is dropped through the scheduler's close path, which verifies the terminal's identity before killing it.
  - Tickets owned by someone else are skipped with reason `"not owned"`, never touched.
  - Text output is one line per ticket: `stopped NAME`.
- **Exit codes**: `0` stopped (including when nothing was stopped); `1` any per-ticket error; `2` missing `--reason`, no ticket and no `--all`, or `--all` together with tickets.
- **Who may run it**: enrolled `orchestrator` (ticket owner).
- **Example**:
  ```
  acp stop --reason "abort duplicate run" parser
  ```

### `acp watch`

Monitor tickets and print an event per change.

- **Usage**: `acp watch [--json] [--interval 5s] [--stall 10m] [--timeout D | --follow] [TICKET...]`
- **Flags**:
  - `--json` (`bool`, default `false`): one JSON object per line `{"time","ticket","name","kind","from","to"}`.
  - `--interval` (`duration`, default `5s`): how often the ledger is read.
  - `--stall` (`duration`, default `10m`): a Running ticket that keeps one activity longer than this gets one `stalled` event.
  - `--timeout` (`duration`, unset): stop after this long while a watched ticket is still live; exit `3` if one is queued or reserved, otherwise `1`.
- **Event kinds**: `state`, `activity`, `new`, `stalled`, `done`.
  - `--follow` (`bool`, default `false`): keep watching when every ticket has settled, and print no `done` lines; not allowed with `--timeout`. Exits as usual while there is no ledger.
- **Behaviour**:
  - Read-only; never writes the ledger or kills anything.
  - The first read prints each watched ticket's current state.
  - With no `TICKET`, watches every ticket that is not `closed` or `dropped`.
- **Exit codes**: `0` every watched ticket is settled (`closed`, `dropped`, `failed`, `reported`, `blocked` or `stale`); `1` errors, or `--timeout` elapsed with only running tickets; `2` non-positive durations or `--follow` with `--timeout`; `3` `--timeout` elapsed while a watched ticket is still queued or reserved.
- **Who may run it**: anyone.
- **Example**:
  ```
  acp watch --interval 5s --stall 10m
  ```

### `acp rework`

Bump a ticket's generation, requeue it for another attempt, mark or block dependents, and run one scheduler pass.

- **Usage**: `acp rework [TICKET]`
- **Flags**:
  - `--json` (`bool`, default `false`): print `{"ticket":ID,"action":"rework","state":STATE}` (next release).
- **Required arguments**: `TICKET` is required as a positional argument unless `$ACP_TICKET` is set and no positional argument is passed.
- **Exit codes**: `0` requeued and ticked; `1` caller not `orchestrator`, caller does not own the ticket, ticket not found, ticket not in `closed`, `failed`, or `stale` state, a dependent is `reserved`, or store/tick error; `2` missing `TICKET`, >1 positional arg, or invalid flag.
- **Who may run it**: enrolled `orchestrator` that owns the ticket.
- **Example**:
  ```
  acp rework parser
  ```

### `acp quota` (alias `acp quota status`)

Display current non-expired provider quota readings.

- **Usage**: `acp quota [status] [--json] [--refresh]`
- **Reading**: a provider command runs at most once per 10 minutes, and again after 1 minute when it failed.
- **Flags**:
  - `--json` (`bool`, default `false`): output JSON array of `provider`, `pool`, `percent`, `recorded_at`, `expires_at`.
  - `--refresh` (`bool`, default `false`): read every provider now, even if it was read in the last 10 minutes.
- **Required arguments**: none (`status` is optional; extra positional arguments exit `2`).
- **Exit codes**: `0` displayed (including when no current readings exist); `1` store/config error; `2` extra positional argument or invalid flag.
- **Who may run it**: anyone (operator, orchestrator, worker).
- **Example**:
  ```
  acp quota --json
  ```

### Quota sources

`acp quota`, `acp tick`, launches and the dashboards read these. ACP never writes to another tool's files. "Verified" says what the row was checked against.

| Agent | Where the data is | What refreshes it | What ACP reads | Verified |
|---|---|---|---|---|
| Claude Code | `<acp home>/quota/claude-statusline.json`: the `rate_limits` object of the status line input | The owner's status line script, while a Claude session is running | `five_hour` and `seven_day` (`used_percentage`, `resets_at` in epoch seconds). Used while the file is under 10 minutes old and at most 64 KiB; for each window the newer reading wins | Shape: Claude Code status line docs. `seven_day_sonnet` here is **unverified** (not in those docs) |
| Claude Code | `~/.claude.json` (or `$CLAUDE_CONFIG_DIR`), `cachedUsageUtilization` | Claude Code itself; `claude -p /usage` when ACP finds it over 10 minutes old | `five_hour`, `seven_day`, `seven_day_sonnet` | Undocumented file. The Sonnet key was found in the Claude Code binary only: **unverified** in a real file. The `/usage` text is read for session and week (all models), not Sonnet |
| Codex | `$CODEX_HOME/sessions/**/rollout-*.jsonl`, `token_count` events | Codex, while it runs | The newest `rate_limits` windows (300 and 10080 minutes) | ACP code and tests; **unverified** against vendor docs |
| Gemini (Antigravity) | No file; `agy -p /quota --output-format json` | Each run of that command | Gemini model group, `5h` and `weekly` | ACP code and tests; **unverified** against vendor docs |
| Grok | No file; `grok usage --json` | Each run of that command | Weekly `usedPercent`, for providers with `quota_source: grok` | ACP code and tests; **unverified** against vendor docs |
| Cursor | None known | | Nothing | **Unverified** |

To turn the status-line reading on, add this to your status line script, where `$input` holds the JSON Claude Code sent it:

```sh
home="${ACP_HOME:-$HOME/.acp}"
if [ -d "$home" ]; then
  mkdir -p "$home/quota"
  tmp=$(mktemp "$home/quota/.statusline.XXXXXX") && printf '%s' "$input" | jq -ce '.rate_limits // empty' >"$tmp" && mv "$tmp" "$home/quota/claude-statusline.json" || rm -f "$tmp"
fi
```

The Sonnet week is shown beside the overall week and only holds profiles whose model is Sonnet (ADR-2).

### `acp dashboard`

Serve the local web dashboard (ADR-4) until Ctrl-C. The URL is printed once the port is bound.

- **Usage**: `acp dashboard [--port N] [--open] [--json] [--actions] [--ensure]`
- **Flags**:
  - `--port` (`int`, default from `dashboard.port`, which defaults to 6900): TCP port, 1 to 65535.
  - `--open` (`bool`, default `false`): open the URL with `xdg-open` (Linux) or `open` (macOS).
  - `--json` (`bool`, default `false`): print `{"url", "port"}` (with `--ensure`: `{"url", "port", "started"}`).
  - `--ensure` (`bool`, default `false`): print the running dashboard's URL, or start one in the background first (ADR-4). Combines with `--port`, `--open` and `--json`.
  - `--actions` (`bool`, default `false`): let the page act. Needs your own terminal; prints a link with a one-time code. Not with `--open` or `--ensure`. Its Settings page reads `acp config show --effective --json` and writes one key at a time with `acp config set` or `acp config unset`. Its Roles card uses `acp roles list|add|remove`. Theme, density and notifications are `dashboard.theme|density|notify`, unset until chosen. If a background dashboard holds the port, run `acp dashboard --stop` first.
- **Required arguments**: none.
- **Exit codes**: `0` stopped by Ctrl-C or SIGTERM; `1` port in use, config or store error; `2` invalid flag or port outside 1 to 65535.
- **Who may run it**: anyone; `--actions` needs a person at a terminal. `--stop` refuses a managed worker (ADR-2).
- **Example**:
  ```
  acp dashboard --open
  ```

### `acp doctor`

Check ruleset validity, SQLite ledger status, terminal host reachability, enabled provider CLI flag canaries, custom role files, `tmux` (>= 3.2) and `acp` on `PATH`.

- **Usage**: `acp doctor [--json]`
- **Flags**:
  - `--json` (`bool`, default `false`): output JSON `{"ok": bool, "checks": [{"name", "ok", "detail"}, ...]}`.
- **Required arguments**: none.
- **Exit codes**: `0` all required checks passed (`acp on PATH` is advisory and does not fail exit status); `1` one or more required checks failed or path resolution error; `2` invalid flag.
- **Who may run it**: anyone (operator, orchestrator, worker).
- **Example**:
  ```
  acp doctor --json
  ```

### `acp tick`

Run one scheduler pass: reconcile live terminals with active tickets, admit and launch eligible queued tickets, then deliver pending `acp send` messages to idle workers. It prints `launched N`, and `delivered N` when a message went out.

- **Usage**: `acp tick [--json]`. `--json` prints `{"launched": [ticket...], "delivered": N}`; `launched` holds rows shaped like `acp status --json`.
- **Flags**: `--json` (`bool`, default `false`).
- **Required arguments**: none.
- **Exit codes**: `0` pass completed (or no ledger exists yet); `1` config/store open, reconcile, tick or delivery error; `2` invalid flag.
- **Who may run it**: anyone (operator, orchestrator, worker).
- **Example**:
  ```
  acp tick --json
  ```

### `acp version` (alias `acp --version`)

Print the `acp` binary version string, or build metadata as JSON.

- **Usage**: `acp version [--json]`
- **Flags**:
  - `--json` (`bool`, default `false`): output `version`, `commit`, `date`, `dirty`, `go`, `os`, `arch`.
- **Required arguments**: none; extra positional arguments exit `2`.
- **Exit codes**: `0` printed; `2` extra argument or invalid flag.
- **Who may run it**: anyone.
- **Example**:
  ```
  acp version
  ```

### `acp setup`

Preview, install, or roll back the `acp` binary, built-in and custom roles, the `acp-orchestrator` and `acp-worker` skills, and host subagent hooks, for every supported host.

- **Usage**: `acp setup -g|--global [--plan|--rollback]` or `acp setup --home DIR --plan|--apply|--rollback`
- **Flags**:
  - `-g`, `--global` (`bool`, default `false`): use the real home (or `ACP_INSTALL_HOME` when set); with no mode it applies. Cannot be combined with `--home`.
  - `--plan` (`bool`, default `false`): show planned creates, updates, and conflicts without writing files.
  - `--apply` (`bool`, default `false`): apply the install plan and record a generation.
  - `--rollback` (`bool`, default `false`): restore the previous generation (or `--generation`).
  - `--dry-run` (`bool`, default `false`): with `--rollback`, list actions without modifying disk.
  - `--generation` (`string`, default `""`): with `--rollback`, non-negative integer generation to restore (`0` removes everything ACP manages).
  - `--home` (`string`, default `""`): scratch home directory instead of the real home.
  - `--binary` (`string`, default `""`): executable path to install as `.local/bin/acp` (default: current `acp` executable).
  - `--json` (`bool`, default `false`): print `{"mode":"plan"|"apply"|"rollback","home":DIR,"changed":[...]}` (next release).
- **Required arguments**: none positional; `-g` or `--home` is required for `--apply` and non-dry `--rollback`.
- **Exit codes**: `0` completed without `--plan` conflicts; `1` apply or rollback without `-g` or `--home`, `--plan` detected conflicts, invalid custom role file, or I/O/install error; `2` more than one mode, `-g` with `--home`, non-integer or negative `--generation`, or invalid flag.
- **Who may run it**: operator. Agents never run `-g` against the real home unless the owner asks.
- **Example**:
  ```
  acp setup -g --plan
  ```

### `acp state`

Print a human-readable control-plane summary, or a machine-readable JSON snapshot (`--json`, schema version 1).

- **Usage**: `acp state [--json]`
- **Flags**:
  - `--json` (`bool`, default `false`): emit the schema v1 JSON snapshot. Each live ticket (`running`, `reported`, `uncertain`) has an `activity` object: `state` (`working`, `idle`, `waiting_input`, `unknown`), `source` (`hook` or `pane`), `heuristic` (true for a pane-text guess), `since` (hook readings) and, while asking, `tool`. `agents` lists the agent sessions that are not tickets (`provider`, `folder`, `state`, `tool`, `since`; `unknown` until a hook reports), and `running_agents` is its length. The human form prints an `activity:` count line.
- **Required arguments**: none positional.
- **Exit codes**: `0` state printed (including when no ledger exists yet or terminal inventory degraded); `1` config or store error; `2` extra positional argument or invalid flag.
- **Who may run it**: anyone (operator, orchestrator, worker, external tools).
- **Example**:
  ```
  acp state --json
  ```

### `acp config` / `acp roles` / `acp graph` / `acp completion` / `acp update`

- Hard stops: each reconcile stops a Running worker past `profiles.NAME.max_minutes`, or whose provider's quota reading is at `providers.NAME.stop_ceiling_pct`, and moves the ticket to Blocked. Both are 0 (off) by default. Nothing starts on a provider already at its stop ceiling. A dashboard with `--actions` runs `acp tick` every minute; without it they apply at the next command that reconciles.
- `acp launch --every D --name NAME` stores a recurring ticket in the ledger (`schedules`) instead of submitting it; `acp tick` submits it when due, at most one open run at a time. `acp schedule [list|remove NAME]` manages them; `--operator` removes another session's from your terminal or the dashboard. Run times stay on the first run's grid, and a failed submit is kept in `schedules.last_error` until one succeeds. A dashboard with `--actions` runs the pass every minute; without it, run `acp tick` from cron.
- `acp launch --goal TEXT` stores a goal on the ticket (ledger `tickets.goal`); `status`, `state` and the dashboard show it, and reviews inherit it.
- `acp config [show|path|validate|init|set KEY VALUE|unset KEY|edit]`: manage `config.yml` with strict validation before atomic `0600` writes. `show --effective` prints the merged ruleset with real key names. `set` splits KEY on `.`, or on `::` when present (`models::gpt-5.1`), and rewrites the file without comments. `unset` removes a key the file adds; a built-in one can only be changed. `edit` keeps a rejected edit and prints its path.
- `config edit` and `roles edit NAME` need stdin to be a terminal; otherwise they exit `2` without starting an editor, even with `EDITOR` set.
- `acp roles [list|path|show NAME|add NAME|edit NAME|remove NAME|restore NAME]`: manage built-in and custom Markdown roles (`~/.acp/roles/`). `remove` writes `NAME.off` there: the role cannot be launched and `acp setup` deletes its unedited agent files; `restore` undoes it.
- `acp graph [--mermaid | --dot | --json | --layers]`: render ticket dependency layers and edges; ticket text is stripped of control characters (ADR-1).
- `acp completion [--print] bash|zsh|fish`: on a terminal, install the completion script (ADR-3); piped or with `--print`, print it. The scripts are thin: each Tab runs the hidden `acp __complete WORDS...`, which offers commands, the flags each command really declares (read from its flag set, so a new flag completes without editing a script), roles, ticket names from the ledger (read-only), subcommands and shells. The zsh script works from `fpath` and when sourced before or after `compinit`.
- `acp update [--check] [--force] [--json]`: verify SHA-256 and atomically replace `acp` from GitHub Releases (backing up to `.acp.prev`). When a Homebrew `Cellar/acp` exists, it upgrades through `brew` and replaces nothing itself. `ACP_UPDATE_LATEST_URL` and `ACP_UPDATE_BASE_URL` must be https or loopback http.

### `acp hook`

Ingest a host subagent or advisor hook JSON payload from stdin, or a managed worker's turn activity.

- **Usage**: `acp hook PROVIDER subagent-start|subagent-stop|advisor|turn-start|turn-end|needs-input|tool-done`
- **Turn events**: `turn-start` (working), `turn-end` (idle), `needs-input` (waiting_input) and `tool-done` (working, only if it was waiting). With `ACP_TICKET` they record only when the caller resolves by process evidence to the ticket's own worker session and current attempt. Without it they record the outermost provider process: state, time, the folder name (the last part of `cwd`) and, when asking, the tool name. Prompts, commands and tool input are never stored, and rows older than 24 hours are dropped.
- **Flags**: none.
- **Required arguments**: `PROVIDER` (for example `claude`, `cursor`, `codex`; turn events record whatever provider is named) and event (`subagent-start`, `subagent-stop`, `advisor`, `turn-start`, `turn-end`, `needs-input` or `tool-done`), plus, for the subagent and advisor events, optional JSON on stdin (up to 1 MiB) with `session_id` (or `conversation_id`), `agent_id` (or `subagent_id`, required except for `advisor`), and optional `event_id` (or `tool_use_id`).
- **Exit codes**: `0` recorded, no ledger exists yet, or soft-ignored payload/store error (prints warning to stderr so host agents are not disrupted); `2` wrong argument count or unknown event name. Exit 2 blocks the action in Claude, so the installed turn hooks end in `|| true`: an older `acp` that does not know `turn-start` cannot block a prompt.
- **Who may run it**: host agent hooks installed by `acp setup` (not run manually).
- **Example**:
  ```
  echo '{"session_id":"s1","agent_id":"a1"}' | acp hook claude subagent-start
  ```

### `acp help`

Print the grouped top-level summary, or the help block of one command. `acp help --json` prints every command (name, group, description, usage, example, aliases, and each flag's name, `bool` or `value` type, default and usage) and the exit codes as JSON. The flags come from the same probe completion uses.

The commands an agent calls take `--json`. Under `config` only `show` does, and under `roles` only `list`; `completion` (a script for people) does not. A failed command with `--json` also prints one JSON object (`error`, `exit_code`, `command`, `kind`) on stderr.

- **Usage**: `acp help [COMMAND]` or `acp help --json`
- **Flags**: `--json`.
- **Exit codes**: `0` printed; `2` unknown `COMMAND` (stderr points to `acp help`).
- **Example**:
  ```
  acp help launch
  ```
