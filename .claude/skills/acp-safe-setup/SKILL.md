---
name: acp-safe-setup
description: How to exercise ACP's installer without touching the user's real home. Use before running or discussing make setup, acp setup, rollback, doctor, hooks installation, or any test of installed files.
disable-model-invocation: true
allowed-tools: Bash(make setup DRY_RUN=1 *), Bash(make rollback DRY_RUN=1 *), Bash(acp doctor*), Bash(bin/acp doctor*)
---

# ACP safe setup

`make setup` is the only live writer. It edits real agent configuration (`~/.claude`, `~/.gemini`, `~/.codex` and the state under `~/.local/state/acp/install/go`). The user runs the live setup; an agent never does.

## Never

- `make setup` without `DRY_RUN=1` and without `ACP_INSTALL_HOME` pointing at a scratch directory.
- `acp setup -g` without `ACP_INSTALL_HOME` pointing at a scratch directory.
- Reading or printing real settings files into a conversation without need.

## Safe commands

- Plan only (writes nothing but `./bin`): `make setup DRY_RUN=1`
- Plan against a scratch home: `S=$(mktemp -d) && make setup DRY_RUN=1 ACP_INSTALL_HOME="$S"`
- Apply into a scratch home (not DRY_RUN): `make setup ACP_INSTALL_HOME="$S"`; then inspect `$S`, run `bin/acp setup --plan --home "$S"` again (expect no changes), then roll back.
- Roll back a scratch home: `make rollback ACP_INSTALL_HOME="$S"`; add `GENERATION=N` for a specific generation, `DRY_RUN=1` to preview.
- Health: `bin/acp doctor` (tmux 3.2+, `acp` on PATH, provider canaries, ledger).

Expected: the plan lists `create` lines for skills, agents and `.claude/settings.json`; a second apply reports nothing to do; rollback restores the exact earlier bytes and removes directories it created.

## What is irreversible or risky

- A live apply changes other tools' settings. Rollback restores backups, but only while the files have not drifted; it refuses on drift.
- Hooks call `acp hook ...`; if `acp` is not on PATH, agents log errors on each tool call.
- The ledger (`acp.db`, mode 0600) holds task text. Never delete it casually; never commit it.
- Foreign hooks (RTK and others) are preserved by marker; do not hand-edit entries starting with `acp hook`.

## If something looks wrong

1. Stop; do not retry the live command.
2. Run `bin/acp setup --plan --home <scratch>` to reproduce on a copy.
3. Tell the user what happened and which generation to roll back to; they run the rollback.

Tests for the installer: `go test ./internal/install ./internal/cli`; procedure in `acp-test`. Design: ADR 0017 in `docs/ADR.md`.
