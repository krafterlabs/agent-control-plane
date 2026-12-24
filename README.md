<p align="center"><img src="web/public/assets/favicon.svg" width="96" height="96" alt="ACP logo: a hub routing to three agents"></p>

<h1 align="center">ACP: Agent Control Plane</h1>

<p align="center">
<a href="https://github.com/krafterlabs/agent-control-plane/actions/workflows/ci.yml"><img src="https://github.com/krafterlabs/agent-control-plane/actions/workflows/ci.yml/badge.svg?branch=master" alt="CI status"></a>
<a href="https://github.com/krafterlabs/agent-control-plane/releases/latest"><img src="https://img.shields.io/github/v/release/krafterlabs/agent-control-plane" alt="Latest release"></a>
<img src="https://img.shields.io/badge/platform-linux%20%7C%20macOS-4a55d0" alt="Platforms: Linux and macOS">
<a href="LICENSE"><img src="https://img.shields.io/github/license/krafterlabs/agent-control-plane" alt="License"></a>
</p>

One Go binary that runs several coding agents on your machine without them stepping on each other. It routes each task to a provider (Claude, Gemini, Cursor, Codex or any command), runs workers in tmux and records who owns what in a SQLite ledger.

- **Routes** tasks by impact, quota and consent, and explains the choice.
- **Prevents collisions** with write-scope leases, capacity limits and dependencies.
- **Enforces roles:** orchestrators delegate and accept, workers report.
- **Shows everything:** a local web dashboard, a dependency graph and what each worker is doing.

## Status

| Area | State |
|---|---|
| CLI, scheduler, ledger, tmux workers | Released |
| Claude workers | Supported; hooks and messages not yet confirmed on a live login |
| Codex workers | Partial: launch flags checked on Codex 0.180.0, not yet run with a signed-in account |
| Gemini workers | Partial: launch flags checked on Gemini CLI 0.74.1, not yet run with a signed-in account |
| Cursor workers | Partial: not verified against a real CLI |
| Web dashboard | Released |

What is open: [docs/TODO.md](docs/TODO.md).

## Install

With Homebrew (macOS and Linux), from the public [tap](https://github.com/krafterlabs/homebrew-tap). No sign-in is needed:

```sh
brew tap krafterlabs/tap
brew trust krafterlabs/tap
brew install acp
```

`acp update` then upgrades through Homebrew.

Without Homebrew:

```
curl -fsSL https://raw.githubusercontent.com/krafterlabs/agent-control-plane/master/install.sh | sh
```

This verifies the checksum and installs `acp` to `~/.local/bin`. It changes nothing else. `ACP_VERSION=vX.Y.Z` pins a version; `ACP_INSTALL_DIR` changes the folder.

## First run

```
acp doctor              # check tmux, PATH and provider CLIs
acp setup -g --plan     # preview what setup would write
acp setup -g            # install agents, skills and hooks into your real home
acp dashboard --open    # http://127.0.0.1:6900
```

`acp setup -g --rollback` undoes setup. With `claude` on your `PATH`, setup also installs the `acp` and `krafterlabs-core` plugins from the [skills](https://github.com/krafterlabs/skills) marketplace (`--no-marketplace` skips this).

## Commands

| Command | What it does |
|---|---|
| `acp doctor` | Check ledger, tmux, providers and PATH |
| `acp setup -g [--plan\|--rollback]` | Install, preview or undo host setup |
| `acp role worker\|orchestrator` | Enroll this process |
| `acp launch ROLE --text TEXT` | Submit a ticket (`--preview` explains, `--wait` blocks, `--worktree` isolates it, `--review` checks another) |
| `acp status [TICKET]` / `acp state [--json]` | Show the queue or a full snapshot |
| `acp report TICKET --evidence TEXT` | Report finished work |
| `acp close TICKET` / `acp rework TICKET` | Accept, fail, drop or requeue |
| `acp send TICKET MESSAGE` | Send a line to a worker when it is idle |
| `acp tick` | Run one scheduler pass |
| `acp quota` / `acp graph` | Provider quota, ticket dependencies |
| `acp config` / `acp roles` | Edit `config.yml` and agent roles |
| `acp dashboard [--actions]` | Web dashboard; `--actions` lets you act from it |
| `acp update` / `acp version` / `acp completion SHELL` | Upkeep |

`acp help COMMAND` explains one. Exit codes: 0 ok, 1 error, 2 usage, 3 queued. Flags are in the [CLI reference](docs/HLD.md#cli-reference).

## For AI agents

`acp setup -g` installs the `acp-worker` and `acp-orchestrator` skills. Use `--json` for output.

```
acp role orchestrator
acp launch --wait --timeout 20m ROLE --paths "a/**" --text "..."
acp role worker                  # inside a worker
acp report TICKET --evidence "what changed, which checks ran, what remains"
```

A Claude Code session you start yourself is already enrolled as orchestrator once `acp setup -g` has run, so you only need this elsewhere. `acp setup -g` asks once whether you want that; change it later with `acp config set default_role none` (or `orchestrator`).

Exit code 3 means queued, not failed. Only an orchestrator launches, closes or sends; only the ticket's owner accepts it.

## Configuration

Everything lives in `~/.acp/` (`$ACP_HOME`): `config.yml`, `roles/`, the ledger and briefs. Without a `config.yml` the [defaults](configs/default.yml) apply; see the [example](configs/example.yml). Unknown keys are errors.

```
acp config init                   # write the defaults
acp config set retention_days 30  # validated; drops YAML comments
acp config edit                   # keeps comments
```

## Update and uninstall

```
acp update                        # --check only reports
curl -fsSL https://raw.githubusercontent.com/krafterlabs/agent-control-plane/master/uninstall.sh | sh -s -- --yes
```

Uninstall keeps config and state unless you add `--purge`; `--dry-run` previews.

## Contributing

[AGENTS.md](AGENTS.md) holds the rules.

```
make hooks    # pre-commit and pre-push
make test     # gofmt, vet, generated files, race tests
make verify   # everything CI runs
```

## Docs

| File | Holds |
|---|---|
| [docs/HLD.md](docs/HLD.md) | Structure, hosts, security, CLI reference, releases |
| [docs/ADR.md](docs/ADR.md) | Five design decisions and why |
| [docs/TODO.md](docs/TODO.md) | Open work |
| [CHANGELOG.md](CHANGELOG.md) | Release history |

[MIT](LICENSE)
