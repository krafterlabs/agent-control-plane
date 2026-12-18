# ACP

[![ci](https://github.com/krafterlabs/agent-control-plane/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/krafterlabs/agent-control-plane/actions/workflows/ci.yml) [![coverage](https://codecov.io/gh/krafterlabs/agent-control-plane/graph/badge.svg)](https://codecov.io/gh/krafterlabs/agent-control-plane)

A local control plane for coding agents, as one Go binary. It routes scoped tasks to providers (Claude, Gemini, Cursor, Codex, generic commands), tracks ownership and write scopes in a SQLite ledger, runs workers in tmux, and shows a dashboard of every agent.

- **Routes** a task by impact, quota and consent and explains the choice (`launch --preview` writes nothing).
- **Prevents collisions** with write-scope leases, capacity limits and dependencies.
- **Runs workers in tmux.** Brief text travels in a private 0600 file, never in argv or the environment.
- **Enforces roles:** only an orchestrator launches, closes, reworks or messages a worker; only the worker running a ticket reports it; only the ticket's owner accepts it.
- **Installs agents, the driver skill and subagent hooks** for every supported host with rollback (`acp setup -g`).
- **Shows a band above the Claude Code prompt** with the running agents, the two providers nearest their quota ceiling and a button that opens the dashboard (installed by `acp setup -g`, see [The Claude Code band](#the-claude-code-band)).
- **Shows what each worker is doing:** `working`, `idle`, `waiting_input` or `unknown`, from provider hooks, with a labelled guess from the pane when no hook has fired (`acp state`, dashboard).
- **Shows the plan:** a dependency graph (`acp graph`, or `2` in the dashboard), a read-only config view (`4`) and opt-in local token usage.

## Quick start

```
curl -fsSL https://raw.githubusercontent.com/krafterlabs/agent-control-plane/master/install.sh | sh
acp doctor            # or: acp setup --plan
acp tui
```

`acp doctor` checks tmux, PATH and provider CLIs. `acp setup --plan` lists what setup would write and writes nothing.

## Install

Needs Linux or macOS (amd64 or arm64), tmux 3.2 or newer (`brew install tmux` or `sudo apt install tmux`) and curl.

```
curl -fsSL https://raw.githubusercontent.com/krafterlabs/agent-control-plane/master/install.sh | sh
```

The script downloads the archive and `checksums.txt` in parallel, verifies the checksum, installs `acp` to `~/.local/bin` and never runs `acp setup`. Set `ACP_VERSION=v0.5.1` to pin a version or `ACP_INSTALL_DIR` to install elsewhere. Make sure `~/.local/bin` is on your `PATH`.

## First run

```
acp doctor            # check tmux, PATH and provider CLIs
acp setup -g --plan   # preview what setup would write
acp setup -g          # install agents, skills and hooks for every host
acp tui               # open the dashboard
```

`acp setup -g` writes into your real home. Undo it with `acp setup -g --rollback`. Without `-g` or `--home DIR`, `--apply` refuses.

### The Claude Code band

`acp setup -g` also installs `~/.claude/skills/acp-band`, a Claude Code plugin that Claude Code loads by itself. It draws one row above the prompt:

```
● 3 running   claude 82% ▲   codex 64%                        [ ACP TUI ]
```

- Left: agents running now, counted the way the dashboard counts them. `acp state --json` reports it as `running_agents`.
- Middle: the two providers closest to their `quota_ceiling_pct`. `△` marks 7/10 of the ceiling and `▲` the ceiling; the entry dims with `~` when the reading is over a minute old.
- Right: `ACP TUI` opens the dashboard (a new tmux window inside tmux, else the Claude Code terminal until you quit, else a new Terminal window on macOS). `/acp` does the same.
- On by default. `/acp-band on|off|fold` changes it and Claude Code remembers the choice; the `enabled` plugin option sets the starting value. Off makes no `acp` calls.
- It calls `acp` every 5 seconds with `~/.local/bin` added to the `PATH`. If `acp` is missing the band says `ACP offline`.
- It is updated by running `acp setup -g` again after upgrading `acp`, and removed by `acp setup -g --rollback`. Claude Code may write a `types/` folder into it when it loads the plugin; ACP leaves that alone.

## Commands

`acp help` lists them, `acp help COMMAND` or `acp COMMAND -h` explains one. Exit codes: 0 ok, 1 error, 2 usage, 3 ticket queued.

| Command | What it does |
|---|---|
| `acp doctor` | Check ruleset, ledger, tmux, provider flags and PATH |
| `acp setup -g [--plan\|--rollback]` | Install, preview or roll back agents, skills and hooks |
| `acp tui` | Open the dashboard |
| `acp dashboard` | Serve the local web dashboard (port 6900): agents, queue, events, graph, quota. |
| `acp launch ROLE[/KIND] --text TEXT` | Submit a ticket, preview its routing (`--preview`) or wait for its report (`--wait`) |
| `acp status [TICKET]` | Show one ticket or the queue |
| `acp report TICKET --evidence TEXT` | Report work done and how it was verified |
| `acp close TICKET` / `acp rework TICKET` | Accept, fail or drop a ticket; requeue one (orchestrator) |
| `acp send TICKET MESSAGE` | Send one line to a running worker at its next idle turn (orchestrator) |
| `acp quota` | Show how much of each provider's quota is used (read automatically from Claude Code, Codex and Antigravity) |
| `acp graph [--layers\|--mermaid\|--dot\|--json]` | Show ticket dependencies |
| `acp config [show\|path\|validate\|init\|set\|edit]` | Read and change `config.yml` (`show --effective` merges the defaults) |
| `acp roles [list\|path\|add\|edit]` | Manage built-in and custom agent roles |
| `acp role driver\|orchestrator` | Enroll this process as a role |
| `acp state [--json]` / `acp tick` | Snapshot (human or JSON), one scheduler pass |
| `acp version [--json]` | Version and build info |
| `acp update [--check]` | Check for or install a newer release |
| `acp completion bash\|zsh\|fish` | Install shell completions (prints the script when piped or with `--print`) |

The full per-command reference is in [docs/HLD.md](docs/HLD.md#cli-reference).

## Using ACP from an AI agent

Enroll this process first:

```
acp role driver
acp role orchestrator
acp role --json driver
```

`--json` prints `session`, `role` and `capabilities`. A managed worker may enroll as `driver` only. Only an orchestrator may launch (except `--preview`), close, rework or `send`. Only the worker session for a ticket may report it.

Preview a route with no writes (`--preview` does not need an orchestrator):

```
acp launch --preview ROLE --text "..." --paths "a/**"
acp launch --preview --json ROLE --text "..."
```

`--json` prints the routing `Explanation`. `--preview` and `--wait` are exclusive.

Submit and wait for the worker's report:

```
acp launch --wait --timeout 20m ROLE --paths "a/**" --text "..."
acp launch --wait --json --timeout 20m ROLE --paths "a/**" --text "..."
```

`--wait` blocks until the ticket is `reported`, `closed`, `failed`, `dropped`, `blocked` or `stale`, then prints the last report. `--json` is `ticket`, `state`, `reason`, `evidence`, `timed_out`. Default timeout is 30m; on timeout the worker keeps running. Exit 0 means reported or closed, 1 failed/dropped/blocked/stale or timed out, 3 still queued at the timeout. Without `--wait`, `--json` is `ticket`, `state`, `reason`, `receipt`, `created`, `provider`, `profile`; exit 3 means the ticket stayed queued after submit.

Watch the queue:

```
acp status
acp status TICKET
acp status --json
```

`--json` is one ticket object (`id`, `state`, `reason`, `role`, `name`, `provider`, `profile`, `owner`, `attempt`, `generation`, `deps`, `scope`) or an array of those. Exit 3 means the named ticket is queued, not failed.

The worker reports; the owning orchestrator closes or reworks:

```
acp report --evidence "what changed, which checks ran, what remains"
acp close TICKET
acp close TICKET --failed --reason "..."
acp close TICKET --dropped --reason "..."
acp rework TICKET
```

`TICKET` may be omitted when `$ACP_TICKET` is set. `report`, `close` and `rework` accept `--json`.

Exit codes: 0 ok, 1 refused or failed, 2 bad usage, 3 ticket queued (`launch` after submit, or `status TICKET`). Do not retry blindly on 1; fix the command on 2; wait or run `acp status` on 3, and do not launch the same work again.

`--json` is available on `role`, `launch` (including `--preview` and `--wait`), `status`, `state`, `doctor`, `quota`, `graph`, `version`, `send`, `report`, `close`, `rework`, `setup`, `stop` and `watch`; `acp help --json` lists every command with its usage and the exit codes. With `--json` on the command line, a failed command also prints one JSON error object on stderr (`error`, `exit_code`, `command`, `kind`). `acp stop` force-stops tickets you own; `acp watch` prints state, activity, stall and quota events until your tickets settle.

## Web dashboard

`acp dashboard --open` serves a local page on `http://127.0.0.1:6900` (change it with `--port` or `dashboard.port`) and prints the URL with a per-run token. It shows the agents as a lane per ticket with state shown as a word and a shape, the queue with the reason each ticket waits, live events, the dependency graph, quota per provider and the running ruleset. It is read-only in this version and runs only on your machine: it binds to loopback, checks Host and Origin and needs the token. Everything it shows comes from `acp ... --json`, so it never disagrees with the CLI. The terminal dashboard (`acp tui`) is frozen until the web one has actions; see ADR 0057.

## Terminal dashboard keys

Four screens, named on the first line: **Agents** (who is running, under whom, with which app and role), **Graph** (which ticket waits for which), **Setup** (is ACP installed into each app) and **Config**.

| Key | Does |
|---|---|
| `1` `2` `3` `4`, Tab | Switch screen |
| ↑ ↓ | Select an agent or ticket |
| ← → | Active, Done, Dropped, Failed, All |
| Enter, Esc | Open and close details |
| `[` `]` | Status, Output, Deps, Log in the details |
| `/` | Filter by name, app, role, folder or state |
| `R` | Give the selected agent a role (orchestrator, driver) or remove it |
| `x` `f` | Drop or fail the selected ticket (asks first) |
| `?`, `q` | Help, quit |

## Configuration

Everything ACP owns lives in `~/.acp/` (`$ACP_HOME` when set): `config.yml`, `roles/`, the ledger `acp.db`, `briefs/` and setup state in `install/`. Only the `acp` binary and the files `acp setup` writes into other tools' folders (`~/.claude`, `~/.codex`, ...) live elsewhere. An older install in `~/.config/acp` and `~/.local/state/acp` is copied into `~/.acp` by the first `acp` command that changes data (`tick`, `launch`, `role`, `tui`, ...; never by hooks or read-only commands such as `status`). The old folders are left as they were; delete them when you are happy. While any ticket is still open (reserved, running, reported, uncertain or blocked) the copy waits and `acp` keeps using the old folders. `config.yml` is at `~/.acp/config.yml`. No file means the embedded defaults (`configs/default.yml`). Loading is strict: unknown keys, wrong types and duplicate keys are errors, and the environment never becomes configuration. Example: [configs/example.yml](configs/example.yml).

```
acp config init                              # write the defaults to config.yml
acp config set retention_days 30             # validated, then written atomically (0600)
acp config set 'models::gpt-5.1' my-model    # use :: when a name contains a dot
acp config edit                              # open $VISUAL or $EDITOR; invalid files are rejected
```

`config set` rewrites the file, so YAML comments are lost; use `config edit` to keep them. Custom roles are Markdown files in `~/.acp/roles/` (`acp roles add`, format in [docs/HLD.md](docs/HLD.md#hosts-and-roles)).

Usage is off by default. With `usage.enabled: true`, ACP reads local Claude and Gemini transcripts for the last 24 hours and shows token counts in the Config view; set `usage.providers.<name>.window_tokens` to see a percent. Nothing leaves the machine.

## Update and uninstall

`acp update --check` reports a newer release; `acp update` downloads it, verifies the SHA-256 against `checksums.txt`, keeps the old binary as `.acp.prev` and refuses while workers are running unless `--force`. Running the install command again also works. Uninstall everything (hooks, agents, skills, binary):

```
curl -fsSL https://raw.githubusercontent.com/krafterlabs/agent-control-plane/master/uninstall.sh | sh -s -- --yes
```

Add `--dry-run` to preview or `--purge` to also delete config and state, which are kept by default. It rolls back host setup with `acp setup -g --rollback --generation 0`, then removes the binary.

## Releases

Merging a pull request that adds a new `## [X.Y.Z] - date` section to `CHANGELOG.md` releases it: the release workflow tags `vX.Y.Z` on `master` and GoReleaser builds static archives for linux and darwin (amd64, arm64) with `checksums.txt` and provenance attestations, and publishes the GitHub release. A merge without a new CHANGELOG version releases nothing; pushing a `v*` tag by hand still works. `master` takes pull requests only; the `ci-ok` check must pass and the CI bot approves. See [docs/HLD.md](docs/HLD.md#verify-pipeline-and-merging).

## Contributing

Read [AGENTS.md](AGENTS.md) first, then:

```
make hooks    # enable the pre-commit and pre-push hooks
make verify   # every stage CI runs, with timings (needs goreleaser on PATH); scripts/verify.sh fast is the quick subset
make ship     # verify, then push the current branch (never master)
make cover    # coverage profile in bin/cover.out; fails below the 77% floor in codecov.yml
```

Tests sit beside the code they test; all test data (fixtures, goldens, PTY captures) lives in the root `testdata/` at the package path, for example `testdata/internal/tui/frame_*.txt`. New behavior gets unit tests, not end-to-end tests ([ADR 0037](docs/ADR.md#0037-test-data-lives-in-the-root-testdata-folder)).

Coverage: CI measures statement coverage in the race stage, fails below the 77% floor set in `codecov.yml` (generated code excluded), and, after each merge to `master`, uploads the profile to [Codecov](https://codecov.io/gh/krafterlabs/agent-control-plane) ([ADR 0039](docs/ADR.md#0039-coverage-floor-and-codecov)).

Enable shell completion with `acp completion zsh` (or `bash`, `fish`), then open a new shell. In a terminal this installs it; piped or with `--print` it prints the script, so `source <(acp completion zsh)` also works. `uninstall.sh` removes it.

## Docs

- [docs/ADR.md](docs/ADR.md): design decisions
- [docs/HLD.md](docs/HLD.md): high-level design, hosts, security boundaries, CLI reference
- [docs/TODO.md](docs/TODO.md): status, plan and open items
- [CHANGELOG.md](CHANGELOG.md): release history

## License

[MIT](LICENSE).
