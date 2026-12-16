---
name: acp-test
description: Runs and writes tests for the ACP Go repo. Use when asked to test, verify, add a test, fix a flaky test, update goldens or PTY captures, or check that changes did not break anything.
allowed-tools: Bash(make test), Bash(make check-generated), Bash(go test *), Bash(go vet *), Bash(gofmt *), Bash(bash .claude/skills/acp-test/scripts/flake-check.sh *)
---

# ACP tests

Always `export PATH=$HOME/.local/go/bin:$PATH` first. Run from the repo root.

## The pyramid

| Layer | Where | What it proves |
|---|---|---|
| Unit | `internal/<pkg>/*_test.go` | Rules, parsing, routing, store behavior. Table tests; real temp SQLite for `store`, `scheduler`, `cli` (never a mocked store). |
| Golden | `testdata/internal/config/*.golden`, `testdata/internal/tui/frame_*.txt`, `testdata/internal/cli/help_top.golden` | Route explanations and dashboard frames at 140x40, 100x28, 70x20, 40x10. |
| End to end | `cmd/acp/e2e_test.go` | The real binary through real tmux (isolated `-L` socket): launch, report, close, quota, rework, large brief. Existing only: new behavior gets unit tests, not e2e (ADR 0037). |
| PTY | `cmd/acp/pty_test.go` | The dashboard in a real pane: resize, refresh. |
| Conventions | `internal/archtest` | File layout, declaration order, no comments. |

Mocks (mockgen) only where a test asserts an interaction: `tui.Actions`, `terminal.Host`. Use `terminal/fake` for state-driven scheduler tests (`ACP_BACKEND=fake` selects it in e2e).

## Commands

- Everything, as CI does: `make test` (gofmt, vet, `check-generated`, `go test -race -count=1 ./...`). Expect every package `ok`.
- One package: `go test -race -count=1 ./internal/scheduler`
- One test: `go test -race -count=1 -run TestName ./internal/<pkg>`
- Flake check before declaring done: `bash .claude/skills/acp-test/scripts/flake-check.sh` (shuffled `-count=3` for `internal/...`, `-count=3` for `cmd/...`).
- Needs `tmux` 3.2 or newer; e2e and PTY tests skip without it, so a "pass" without tmux proves less. Check `tmux -V`.

## Writing a test

1. A bug fix starts with a test that fails for the right reason. Run it, see it fail, then fix.
2. Assert behavior and outcomes (state, files, exit codes), not call order, unless the order is the contract.
3. No comments in Go files (checked by `internal/archtest`); the test name carries the claim. Longer notes go in `docs/ADR.md`.
4. Timing: poll with a deadline; never a bare `sleep` as the assertion.
5. Anything touching the user's home uses `t.TempDir()` and `ACP_HOME`; never the real home.

## Goldens and captures

- Regenerate only after the diff is understood: `go test ./internal/config -update` (diff must be only the `generation` line for schema changes), `go test ./internal/tui -update`.
- Read `git diff` of the golden files (or `diff` against a copy; the index is partly staged). Never run `-update` to make a red test green without reading why it changed.
- PTY `.txt` captures must stay byte-identical unless the change is meant to alter them. `.ansi` files change with color; review by eye.

## Failure triage

- Only under `-race` or `-count=3`: a real race or shared state; fix it, do not retry.
- e2e "driver never reported": print the `status` output in the failure; check CLI output formats that scripts parse (`acp status TICKET` must keep the raw state word).
- `stale generated file`: run `make generate`, then rerun.
- Archtest failure: the message names `file:line`; move the declaration, do not edit the test.

## Do not

- Skip, delete or loosen a test to pass. Rewrite passing tests to use mocks. Run `make setup` (see `acp-safe-setup`). Leave probe files in the repo.

Performance numbers: `acp-perf`.
