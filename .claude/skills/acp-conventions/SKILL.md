---
name: acp-conventions
description: Checklist of ACP's coding standards and folder structure with how each rule is enforced. Use when writing or reviewing Go code in this repo, adding a package or file, or asked whether code follows SOLID, YAGNI, KISS, DRY, wire, mocks or config conventions.
allowed-tools: Read, Grep, Bash(make test), Bash(make generate), Bash(make check-generated), Bash(go test ./internal/archtest)
---

# ACP conventions

`AGENTS.md` is the source of truth; this is the checklist. Read the section named for detail.

| Rule (AGENTS.md section) | Checked by |
|---|---|
| Layout of `cmd/` and `internal/`; do not move packages without a reason (2) | reviewer |
| Exported declarations before unexported in every file (3) | `archtest` `TestPublicDeclarationsComeFirst` |
| Constants, tables and sentinels in `internal/constants`, SCREAMING_SNAKE_CASE; env names, config keys and hook events are named constants (3) | `archtest` `TestConstantsAreScreamingSnake`, `TestConstantsLiveInConstantsPackage`, `TestStringKeysAreConstants` |
| Plain-data types and interfaces in `internal/types`; shared helpers in `internal/utils`; service types stay in a residual `types.go` (2) | `archtest` `TestTypesLiveInTypesPackage` |
| Layers and import directions, see `docs/HLD.md` (2) | `archtest` `TestImportDirections` |
| `foo.go` has `foo_test.go` beside it (8) | `archtest` `TestEveryGoFileHasSiblingTest` |
| One job per file, one file per CLI command and per pane; I/O apart from decisions; size ceilings are advisory (2, 4) | reviewer; `TestSizeReport` (advisory) |
| Packages without `.migrated` still use `types.go` and `consts.go` (3) | `archtest` `TestTypesAndConstantsLiveInTheirOwnFiles` |
| No comments in Go files except `//go:` directives; explanations in `docs/ADR.md` (3) | `archtest` `TestCodeHasNoComments` |
| YAGNI first, then SOLID, then DRY; interface at its consumer, only at an existing seam; no interface only to mock (4) | reviewer (`/ponytail-review`) |
| Wire builds the graph in `internal/app` (`providers.go`, `wire.go`, `wire_gen.go`); mockgen for interaction mocks (5) | `make check-generated` |
| Store tests use real temp SQLite; keep `terminal/fake` (5) | reviewer |
| Config via Viper `viper.New`, `KeyDelimiter("::")`, strict decode, lowercase keys, no `AutomaticEnv` (6) | `internal/config` tests |
| Brief in a 0600 file, never argv or env; untrusted text sanitized; roles enforced; 0600 ledger (7) | scheduler, cli, store, e2e tests |
| `NO_COLOR` zero escapes; color never the only signal; one `stateLabels` table (`STATE_LABELS` after migration); CLI colors only on a TTY (9) | `internal/tui` and `internal/cli` tests |
| Behavior change updates `docs/HLD.md` when structure changes; decisions amend one of the five in `docs/ADR.md` (3, 11) | reviewer |

## Before you finish a change

1. New type, struct or interface: in `internal/types/<domain>.go`. New constant, table or sentinel error: in `internal/constants/<domain>.go`, SCREAMING_SNAKE_CASE. Shared helper (two packages): `internal/utils/<domain>.go`. In an unmigrated package (no `.migrated` file) use `types.go` and `consts.go` as before.
2. New exported function: above the unexported ones in its file.
3. No comment lines. Put the "why" in `docs/ADR.md`.
4. New dependency between components: add a provider in `internal/app/providers.go`, list it in `wire.go`, run `make generate`.
5. New interface: name its second consumer or the interaction a test asserts. If neither exists, delete it.
6. New config field: update `configs/example.yml`, `configs/default.yml` if it has a default, and regenerate route goldens only after checking the diff is only `generation`.
7. New file with functions: add its `_test.go` beside it. New command or pane: its own file.
8. `make test` green.

## Common mistakes

- Splitting a file by line count instead of by job. Adding a helper only to shorten a function.
- Two copies of one fact (a threshold, a label table, a path rule). Merge them.
- Editing `wire_gen.go` or a mock by hand; regenerate instead.
- Putting text from a ticket, report or terminal on screen without `safe()` or `clean*`.
