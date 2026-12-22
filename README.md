<p align="center"><img src="web/public/assets/favicon.svg" width="96" height="96" alt="ACP logo: a hub routing to three agents"></p>

# ACP

[![ci](https://github.com/krafterlabs/agent-control-plane/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/krafterlabs/agent-control-plane/actions/workflows/ci.yml)

A local control plane for coding agents, as one Go binary. It routes scoped tasks to providers (Claude, Gemini, Cursor, Codex, generic commands), tracks ownership and write scopes in a SQLite ledger, runs workers in tmux, and shows a dashboard of every agent.

- **Routes** a task by impact, quota and consent and explains the choice (`launch --preview` writes nothing).
- **Prevents collisions** with write-scope leases, capacity limits and dependencies.
- **Runs workers in tmux.** Brief text travels in a private 0600 file, never in argv or the environment.
- **Enforces roles:** only an orchestrator launches, closes, reworks or messages a worker; only the worker running a ticket reports it; only the ticket's owner accepts it.
- **Installs agents, the ACP skills and subagent hooks** for every supported host with rollback (`acp setup -g`).
- **Installs the Claude Code band** (running agents, quota) from the Krafterlabs plugin marketplace during `acp setup -g`.
- **Shows what each worker is doing:** `working`, `idle`, `waiting_input` or `unknown`, from provider hooks, with a labelled guess from the pane when no hook has fired (`acp state`, dashboard).
- **Shows the plan:** a dependency graph (`acp graph`), a read-only config view and opt-in local token usage.

## Quick start

```
curl -fsSL https://raw.githubusercontent.com/krafterlabs/agent-control-plane/master/install.sh | sh
acp doctor            # or: acp setup --plan
acp tui
```

## Install

Needs Linux or macOS (amd64 or arm64), tmux 3.2 or newer and curl. The command in Quick start downloads the archive, verifies its checksum and installs `acp` to `~/.local/bin`; it never runs `acp setup`. `ACP_VERSION=vX.Y.Z` pins a version and `ACP_INSTALL_DIR` changes the folder.

## First run

```
acp doctor            # check tmux, PATH and provider CLIs
acp setup -g --plan   # preview what setup would write
acp setup -g          # install agents, skills and hooks for every host
acp tui               # open the dashboard
```

`acp setup -g` writes into your real home. Undo it with `acp setup -g --rollback`. Without `-g` or `--home DIR`, `--apply` refuses.

### Plugins

When `claude` is on your `PATH`, `acp setup -g` takes Claude's pieces from the [skills](https://github.com/krafterlabs/skills) marketplace: it runs `claude plugin marketplace add krafterlabs/skills`, then installs `acp` (the ACP skills) and `krafterlabs-core` (the band above the prompt) with `claude plugin install NAME@krafterlabs`. In that case it does not write its own skills for Claude. If `claude` is missing or offline, setup still succeeds, writes the embedded skills and prints the commands to run by hand. `--plan` shows them, `--no-marketplace` skips them, `--rollback` uninstalls (ADR 0060, 0062).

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
| `acp quota` | Show how much of each provider's quota is used (read automatically from Claude Code, Codex and Antigravity; [sources](docs/HLD.md#quota-sources)) |
| `acp graph [--layers\|--mermaid\|--dot\|--json]` | Show ticket dependencies |
| `acp config [show\|path\|validate\|init\|set\|edit]` | Read and change `config.yml` (`show --effective` merges the defaults) |
| `acp roles [list\|path\|add\|edit]` | Manage built-in and custom agent roles |
| `acp role worker\|orchestrator` | Enroll this process as a role |
| `acp state [--json]` / `acp tick` | Snapshot (human or JSON), one scheduler pass |
| `acp version [--json]` | Version and build info |
| `acp update [--check]` | Check for or install a newer release |
| `acp completion bash\|zsh\|fish` | Install shell completions (prints the script when piped or with `--print`) |

The full per-command reference is in [docs/HLD.md](docs/HLD.md#cli-reference).

## Using ACP from an AI agent

An agent takes part through the `acp-worker` and `acp-orchestrator` skills that `acp setup -g` installs, and through `--json` on nearly every command. The short version:

```
acp role worker                      # a worker enrolls; an orchestrator runs `acp role orchestrator`
acp launch --preview ROLE --text "..." --paths "a/**"      # read-only routing explanation
acp launch --wait --timeout 20m ROLE --paths "a/**" --text "..."   # submit and block for the report
acp status --json                    # exit 3 means queued, not failed
acp report --evidence "what changed, which checks ran, what remains"
acp close TICKET                     # or: --failed|--dropped --reason "..."; acp rework TICKET
```

Exit codes: 0 ok, 1 refused or failed (do not retry blindly), 2 bad usage, 3 queued. `acp help --json` lists every command with its usage; with `--json`, a failed command also prints one JSON error object on stderr. Only an orchestrator launches, closes, reworks or sends; only the worker running a ticket reports it; only the ticket's owner accepts it.

## Web dashboard

`acp dashboard --open` serves a local page on `http://127.0.0.1:6900` (`--port` or `dashboard.port` changes it) and prints its URL. It has four views: Inbox (what waits on you), Ledger (every ticket), Pipeline (the run map) and Usage (quota). `acp dashboard --ensure --open` starts it in the background if it is not already running and opens it (the Claude Code band's Dashboard button does this). It has no login (local users and processes can read it). It is read-only: it binds to loopback, checks Host and Origin, and shows only what `acp ... --json` returns. The Usage page has a Refresh button and reads quota once a minute while open. To work on the page with hot reload, keep a dashboard running and run `ACP_DASHBOARD_URL=<its URL> npm --prefix web run dev`, then open `http://localhost:5173/` (ADR 0070). The terminal dashboard (`acp tui`, press `?` for keys) is frozen until the web one has actions (ADR 0057).

## Configuration

Everything ACP owns lives in `~/.acp/` (`$ACP_HOME` when set): `config.yml`, `roles/`, the ledger `acp.db`, `briefs/` and setup state. Files `acp setup` writes into other tools' folders (`~/.claude`, `~/.codex`, ...) are the only exception. An install from the old XDG folders is copied over by the first `acp` command that changes data, once no ticket is open. No `config.yml` means the embedded defaults (`configs/default.yml`). Loading is strict: unknown keys, wrong types and duplicate keys are errors, and the environment never becomes configuration. Example: [configs/example.yml](configs/example.yml).

```
acp config init                              # write the defaults to config.yml
acp config set retention_days 30             # validated, then written atomically (0600)
acp config set 'models::gpt-5.1' my-model    # use :: when a name contains a dot
acp config edit                              # open $VISUAL or $EDITOR; invalid files are rejected
```

`config set` drops YAML comments; `config edit` keeps them. Custom roles are Markdown files in `~/.acp/roles/` (`acp roles add`). Token usage is off by default (`usage.enabled: true`); it reads local transcripts and never leaves the machine.

## Update and uninstall

`acp update --check` reports a newer release; `acp update` downloads it, verifies the SHA-256 against `checksums.txt`, keeps the old binary as `.acp.prev` and refuses while workers are running unless `--force`. Running the install command again also works. Uninstall everything (hooks, agents, skills, binary):

```
curl -fsSL https://raw.githubusercontent.com/krafterlabs/agent-control-plane/master/uninstall.sh | sh -s -- --yes
```

Add `--dry-run` to preview or `--purge` to also delete config and state, which are kept by default. It rolls back host setup with `acp setup -g --rollback --generation 0`, then removes the binary. If that rollback fails, nothing is removed; fix the error it prints and run it again.

## Releases

Merging a pull request that adds a new `## [X.Y.Z] - date` section to `CHANGELOG.md` releases it: GoReleaser builds static archives for linux and darwin (amd64, arm64) with checksums and provenance attestations. `master` takes pull requests only; the `ci-ok` check must pass and the CI bot approves. Details: [docs/HLD.md](docs/HLD.md#verify-pipeline-and-merging).

## Contributing

Read [AGENTS.md](AGENTS.md) first; it is the source of truth for every rule (Claude Code reads `CLAUDE.md` and `.claude/rules/`, Cursor reads `.cursor/rules/`, and both point back to it).

```
make hooks    # pre-commit and pre-push hooks
make test     # gofmt, vet, generated files, race tests
make verify   # every stage CI runs, with timings
make cover    # coverage; fails below the floor in codecov.yml
```

Tests sit beside the code; all test data lives in the root `testdata/`. New behavior gets unit tests, not end-to-end tests.

## Docs

- [AGENTS.md](AGENTS.md): rules for every agent and human
- [docs/ADR.md](docs/ADR.md): design decisions
- [docs/HLD.md](docs/HLD.md): structure, hosts, security boundaries, CLI reference
- [docs/TODO.md](docs/TODO.md): what is open
- [CHANGELOG.md](CHANGELOG.md): release history

## License

[MIT](LICENSE).
