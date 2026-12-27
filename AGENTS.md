# AGENTS.md

Source of truth for every agent and human working in this repo. Design decisions are in [docs/ADR.md](docs/ADR.md), structure in [docs/HLD.md](docs/HLD.md), status in [docs/TODO.md](docs/TODO.md). `CLAUDE.md` and `.claude/rules/*` point here and add only area-specific detail.

Each rule says how it is checked: **checked by** a named test or make target, or **reviewer judgment**.

## 1. What this is

ACP is a local control plane for coding agents, written in Go as one `acp` binary. It routes scoped tasks to providers, tracks ownership and write scopes in SQLite, runs workers in tmux, and serves a web dashboard. Design decisions are in `docs/ADR.md`, structure in `docs/HLD.md`, status in `docs/TODO.md`. Those three are the only documents in `docs/`; `docs/design/web-console/` also keeps the web console design pack (ADR-4) as the owner supplied it.

## 2. Layout

The layers and import directions are in [docs/HLD.md](docs/HLD.md); the decision and migration are in ADR-1 in [docs/ADR.md](docs/ADR.md). The rules below apply to every package that has a `.migrated` file in its directory, and to the foundation packages from the start. Packages without the file follow the old layout (`types.go`, `consts.go` per package) until their migration step; the build never fails on a package that has not reached its step.

```
cmd/acp/             main plus end-to-end tests, beside main.go
configs/             default.yml (default configuration) and embed.go (package configs)
internal/constants/  ALL constants, tables and sentinel errors, one file per domain
internal/types/      ALL plain-data types and interfaces, one file per domain; stdlib only
internal/utils/      helpers used by two or more packages, one file per domain (strings.go, fs.go)
internal/task/       pure rules: tickets, briefs, deps, leases (no I/O)
internal/config/     config.yml loading (Viper), validation, routing
internal/store/      SQLite ledger (pure Go, WAL, 0600)
internal/scheduler/  submit, preview, admission, reconcile, close, rework
internal/session/    process-evidence identity and caller enrollment
internal/terminal/   Host implementations: fake/ (in-memory), tmux/, terminalmock/ (generated)
internal/provider/   adapters: claude, gemini, generic; canaries
internal/monitor/    native subagent summaries and advisor view
internal/quota/      reads each provider's quota and stores it
internal/dashproc/   starts, stops and restarts the background dashboard process
internal/marketplace/ installs, updates and removes the Claude Code plugins with the claude CLI
internal/install/    manifest, generations, hooks, rollback, embedded assets (no plugin code; the Claude Code band comes from the skills marketplace, ADR-3)
internal/dashserver/ web dashboard HTTP server; runs `acp ... --json`, no backend imports (front end)
web/                 the dashboard app: Vite, React, Radix in src/, build output in dist/ (git-ignored, built by `make web`), embed.go (package web)
internal/cli/        commands; the only package that prints for users (front end)
internal/app/        composition root (wire)
internal/archtest/   repository-wide convention checks
scripts/             verify.sh, cover-check.sh, release-version.sh, release-pending.sh, release-cut.sh, release-notes.sh, no-python.sh, apply-ruleset.sh, apply-settings.sh, test-*.sh (POSIX sh; test-truncation.sh checks install.sh and uninstall.sh run nothing when cut short)
.githooks/           pre-commit, pre-push (enable with make hooks)
.github/             workflows/ci.yml, workflows/release.yml, dependabot.yml
.claude/             rules/ (go, tests, web, docs, ci) and skills/
.cursor/rules/       the same rules as .mdc files for Cursor (each points to this file)
docs/                ADR.md, HLD.md, TODO.md
testdata/            all test data, at the path of the package that uses it (testdata/internal/cli/...)
bin/bench/, dist/    generated and git-ignored
```

Migrated so far: `internal/buildinfo`, `internal/dashproc`, `internal/graph`, `internal/marketplace`, `internal/monitor`, `internal/proc`, `internal/quota`, `internal/update`, `internal/usage` (ADR-1), `internal/dashserver`, `web` (ADR-4). New packages are born migrated: add a `.migrated` file with the package.

- Layers: foundation (`constants`, `types`, `utils`), backend, front ends (`cli`, `dashserver`, `web`), composition (`app`). Foundation never imports upward: `types` imports the standard library only, `constants` imports `types`, `utils` imports `types` and `constants`. Backend never imports `cli` or `app`. Adapters (`terminal/tmux`, `terminal/fake`) are imported only by `app` and tests. **Checked by:** `internal/archtest` `TestImportDirections`.
- Where things go: constants in `internal/constants/<domain>.go`, plain-data types and interfaces in `internal/types/<domain>.go`, helpers used by two or more packages in `internal/utils/<domain>.go`; a helper used by one package stays private beside its caller. **Checked by:** `TestConstantsLiveInConstantsPackage`, `TestTypesLiveInTypesPackage`.
- Service types (structs with unexported state and behavior, such as `store.Store`, `scheduler.Scheduler`, or types holding third-party fields) cannot move because Go keeps a method in its receiver's package. They stay in a residual `types.go` that holds nothing else and are listed in the ADR-1 entry's residual-types note. **Checked by:** `TestTypesLiveInTypesPackage` (allowed list).
- Modular code: one job per file and one responsibility per package. One file per CLI command, one per provider adapter. A function does I/O or decides, never both: decisions are pure functions over `types` values; callers are thin. **Reviewer judgment.** Soft ceilings: files over 400 lines and functions over 60 lines are listed by `TestSizeReport` as a split backlog and never fail the build.
- Do not move packages without a concrete reason; `docs/HLD.md` documents this layout. **Reviewer judgment.**

Commands: `make test` (gofmt, vet, check-generated, race tests), `make generate`, `make check-generated`, `make bench`, `make bench-baseline`, `make bench-compare`, `make verify` (every stage CI runs, with timings; `make ci` is an alias; `scripts/verify.sh fast` is the quick subset), `make hooks`, `make ship`, `make cover` (fails below the coverage floor in `codecov.yml`), `make dist` (snapshot build into `dist/`), `make test-scripts`, `make setup DRY_RUN=1`, `make release-cut` (versions the `[Unreleased]` entries; CI fails until it is run). Releases cover Ubuntu and macOS (amd64 and arm64) and are built by GoReleaser when a merge to `master` adds a new `## [X.Y.Z] - date` section to `CHANGELOG.md` (the workflow tags it) or a `v*` tag is pushed (ADR-5).

## 3. Naming, declaration order and files

- Every `const` identifier, exported or not, top-level or local, is SCREAMING_SNAKE_CASE with its domain as prefix (`TICKET_STATE_RUNNING`, `EXIT_USAGE`). Lookup tables (`STATE_LABELS`) and sentinel errors (`ERR_UNKNOWN_SCHEMA`) are named the same way and live in `internal/constants`. **Checked by:** `TestConstantsAreScreamingSnake`.
- Environment names (`ACP_TICKET`, `ACP_ROLE`, `ACP_ATTEMPT`, `ACP_BRIEF_FILE`, ...), config keys and hook event names are named constants (`ENV_*` in `constants/env.go`, `CONFIG_KEY_*` in `constants/config_keys.go` once a key is used outside a struct tag, `HOOK_EVENT_*` in `constants/hook_events.go`). A literal equal to one of them is allowed only in `internal/constants`, in a struct tag or in a test. **Checked by:** `TestStringKeysAreConstants`.
- Exported top-level declarations come before unexported ones in every non-test, non-generated `.go` file. A method is exported only when its name and its receiver type are both exported. **Checked by:** `TestPublicDeclarationsComeFirst`.
- Go files carry no comments, not even package docs. Only compiler directives (`//go:build`, `//go:embed`, `//go:generate`) are allowed. **Checked by:** `TestCodeHasNoComments`.
- Behavior lives in files named by job (`scheduler/scheduler.go`, `store/tx.go`, `cli/cmd_launch.go`). Split by job; size only raises a flag (section 4).
- Design decisions are in `docs/ADR.md`, structure in `docs/HLD.md`, status in `docs/TODO.md`; a change that alters a decision or the structure updates them in the same change. A decision change edits one of the five in `docs/ADR.md` and adds a dated History line. **Reviewer judgment.**
- Until a package is migrated, the old file roles apply to it: `types.go` for types, `consts.go` for constants and `Err...` sentinels. **Checked by:** `TestTypesAndConstantsLiveInTheirOwnFiles` (retired at the last migration step).
- Generated files (`wire_gen.go`, mocks) are exempt from all of the above.

## 4. Principles and how they reconcile

SOLID, YAGNI, KISS and DRY all apply. "Try" in a request means DRY. When they conflict, the higher row wins.

| Order | Principle | In this repo |
|---|---|---|
| 1 | KISS / YAGNI | Build what a current caller needs. No option, layer or interface without a user today. |
| 2 | SOLID | Interfaces are declared in `internal/types` (file of the consuming domain) and only at a seam that already has a current consumer (`terminal.Host`, `session.Proc`). Depend on those, not on concrete adapters. |
| 3 | DRY | One table or function per fact (for example `STATE_LABELS`). Two copies that must change together get merged. A helper moves to `internal/utils` when a second package needs it. |

- Never add a one-implementation interface just to mock it. **Reviewer judgment** (`/ponytail-review` flags it).
- Split code by job. The reason is always the job, never the line count, and never into helpers that only shorten a function. Size ceilings (section 2) mark candidates to examine, not a reason by themselves. **Reviewer judgment.**
- Deliberate shortcuts and accepted risks are recorded in `docs/ADR.md`, naming the limit, never as a code comment. **Reviewer judgment.**

## 5. Dependency injection and mocks

- Wire flow: write a provider in `providers.go`, list it in the injector in `wire.go`, run `make generate`, which writes `wire_gen.go`.
- Mockgen flow: put `//go:generate go tool mockgen ...` in the `internal/types/<domain>.go` file that declares the interface, with the destination at the existing mock locations. The mock is a `<pkg>mock` subpackage (`internal/terminal/terminalmock`).
- The component graph is built by google/wire in `internal/app`: `providers.go` (providers), `wire.go` (injector, `//go:build wireinject`), `wire_gen.go` (generated, committed). Runtime choices (tmux or fake backend, nil store when read-only) live inside provider functions. Concrete adapters are built only here. **Checked by:** `make check-generated`, `TestImportDirections`.
- Regenerate with `make generate`. Generators are pinned module tools (`go tool wire`, `go tool mockgen`); nothing is installed globally. **Checked by:** `make check-generated` (part of `make test`).
- Mocks come from `go.uber.org/mock` (mockgen). wire generates wiring; it does not generate mocks. Mocks exist where a test checks an interaction: `Host`. **Checked by:** `make check-generated`.
- Keep `terminal/fake`: e2e tests select it with `ACP_BACKEND=fake`. Do not rewrite passing tests to use mocks. **Reviewer judgment.**
- Store tests use a real temp SQLite database, never mocks. **Reviewer judgment.**

## 6. Configuration

- Everything ACP owns (config, roles, ledger, briefs, setup state, caches) lives in `~/.acp/`, or in `ACP_HOME` when set; `XDG_*` never moves it (ADR-1). The operator file is `~/.acp/config.yml` (`$ACP_HOME/config.yml`). Tests set `HOME` and `ACP_HOME` to temp dirs so the one-time migration from the old XDG folders can never touch a real home. **Checked by:** `internal/app` `TestResolvePathsTable`, `TestMigrate*`. Missing file means the embedded defaults: `configs/default.yml` at the repo root, embedded by `configs/embed.go` (package `configs`, `//go:embed default.yml`) and consumed by `internal/config`. The YAML bytes are the one source of defaults; `configs/example.yml` is the operator-facing example and a test checks it parses. Example: `configs/example.yml`.
- Loaded with Viper using `viper.New` (never the global instance) and `KeyDelimiter("::")` so keys like `gpt-5.1` keep their dots. Decoded with `UnmarshalExact` and a strict decoder: no weak typing, no comma-splitting, unknown keys rejected. **Checked by:** `internal/config` tests.
- Never use `AutomaticEnv` or env prefixes for config. Workers run with `ACP_TICKET`, `ACP_ROLE`, `ACP_ATTEMPT` and `ACP_BRIEF_FILE`, and these must never become config. **Checked by:** `TestEnvironmentNeverBecomesConfig`.
- Config keys are lowercase (Viper lowercases them). Named maps merge field by field at any depth; lists replace whole. **Checked by:** `TestOverlay`, `TestKeysAreCaseInsensitiveAndDotsSurvive`.
- Changing the schema changes `Generation()`; regenerate the route goldens only after confirming the diff is just the generation line. **Reviewer judgment.**

## 7. Security rules

- Brief text never goes in argv or the environment. The scheduler writes it to `<state>/briefs/<ticket>.md` (file 0600, dir 0700) and passes `ACP_BRIEF_FILE`. Argv carries only a fixed pointer, placed after `--` (Gemini takes it as the value of `--prompt-interactive`). **Checked by:** `TestBriefTextNeverReachesArgv`, `TestBriefTravelsInAPrivateFileNotArgvOrEnv`, `TestLargeBriefLaunchesThroughTmux`.
- Text from tickets, reports and terminals is untrusted: strip escape sequences and control characters on ingestion (CLI `safe()`). **Checked by:** `internal/cli` tests.
- Roles are enforced: only an orchestrator, or the user through `acp dashboard --actions`, launches, closes, reworks or sends messages; a managed worker cannot enroll as orchestrator; acceptance is for the owner, or the user through `acp dashboard --actions`. The operator may fail or drop another's ticket with `close --operator`, and pause, resume or reprioritise queued work (or the whole queue) with `--operator`, from their own terminal (ADR-4). **Checked by:** `internal/cli` and `cmd/acp` e2e tests.
- The ledger and its `-wal`/`-shm` files are mode 0600. **Checked by:** `internal/store` tests.
- The web dashboard is local only and has no logic of its own: it binds `127.0.0.1`, reading needs no token and every action needs the one-time code of `--actions`, which is never written to disk or put on a command line (ADR-4), checks Host and Origin on `/api` calls and Host on the page (DNS rebinding), requires a matching Origin on every POST, refuses `/api` calls a browser marks as from another site (`Sec-Fetch-Site`), sends no CORS header, sends a strict Content-Security-Policy, never opens the ledger and imports no backend package, and runs only `acp ... --json` with the worker environment names removed. The page renders server text as text (never raw HTML), loads nothing from the network and `web/dist` stays within its size budget (ADR-4). **Checked by:** `internal/dashserver` and `web` tests, `internal/archtest` `TestImportDirections`.
- A Running ticket whose terminal vanished becomes Blocked, never auto-relaunched. Rework never frees the scope of a live (Running, Reported, Uncertain) process. **Checked by:** `internal/scheduler` tests.
- `acp setup -g` (and `make setup`) writes to the real home. Agents never run them unless the owner asks in the current session; use `--home` or `make setup DRY_RUN=1` with a scratch `ACP_INSTALL_HOME`. Without `-g` or `--home`, `acp setup --apply` refuses, and `-g` writes only to the resolved home, plus an absolute `CLAUDE_CONFIG_DIR` for Claude Code's files. **Checked by:** `TestSetupRefusesLiveHomeWithoutGlobalFlag`, `TestSetupGlobalWritesOnlyTheResolvedHome`, `TestSetupRefusesLiveHome`.

## 8. Tests

- Every non-test `.go` file that declares a function or method has its test beside it: `foo.go` and `foo_test.go` in the same directory, tests in the package under test. Test data (fixtures, goldens) lives only in the root `testdata/`, at the path of the package that uses it (`testdata/internal/cli/`, `testdata/cmd/acp/`); a test reaches it through a `TESTDATA` relative-path constant ([ADR-1](docs/ADR.md#adr-1-product-and-code)). No separate `tests/` tree. `cmd/acp` keeps `e2e_test.go` beside `main.go`. New behavior is covered by unit tests; do not add end-to-end tests. Exempt: `main.go`, `wire.go`, `wire_gen.go`, generated mocks, `aliases.go` and files that declare only constants, types or imports. A migrating package may list temporarily exempt files, one per line, in its `.migrated` file; the list only shrinks. **Checked by:** `TestEveryGoFileHasSiblingTest`; the test-data location by `TestTestDataLivesInTheRootFolder` and `TestTestDataFoldersMirrorAPackage`.
- Table tests for rules with many cases; `-race` always. A bug fix starts with a test that fails first. **Reviewer judgment.**
- Golden files (`testdata/<package path>/*.golden`) are regenerated with `-update` only after reading the diff. **Reviewer judgment.**
- Timing-dependent tests live in `cmd/acp`; they must also pass `go test -race -count=3 ./cmd/...`. **Checked by:** that command.
- Area details: `.claude/rules/tests.md`.

## 9. CLI color

- `NO_COLOR` emits zero escape sequences. **Checked by:** `internal/cli` `TestNoColorEmitsNoEscapes`.
- Color is never the only signal; the state word always shows. One table (`STATE_LABELS`) maps state to word and color token; `severity(percent, ceiling)` is alarm at or above the provider's `quota_ceiling_pct`, warning from 7/10 of it, calm below, and never alarm when no ceiling is set (warning from 70%). **Checked by:** `internal/cli` `TestColorCodingDistinguishesMeaning`, `TestSeverityBands`.
- CLI output is colored only on a terminal, not when `TERM` is `linux` or `dumb`, and painting happens after `safe()`. **Checked by:** `TestColorOnlyOnTerminals`.

## 10. Review loop

Run, in order, until a fresh review finds nothing in Must or Should (cap about three iterations, then list what is left):

1. `make test` (gofmt, vet, `check-generated`, `go test -race -count=1 ./...`).
2. `go test -race -count=3 ./cmd/...`.
3. `make setup DRY_RUN=1 ACP_INSTALL_HOME=<scratch dir>` (new dependencies must survive the offline `GOPROXY=off` build).
4. `/ponytail-review` on the diff; findings go in the pull request or `docs/TODO.md`.

## Skills

Project skills live in `.claude/skills/` (index: `.claude/skills/README.md`): `acp-test`, `acp-perf`, `acp-review-loop`, `acp-conventions`, `acp-safe-setup`. They hold procedures; this file holds the rules they point back to.

## 11. Boundaries

- Do not commit unless asked. If a commit is asked for, follow the attribution lines the session gives.
- Ask before outward-facing or hard-to-reverse actions.
- Pull requests use the shared template from `krafterlabs/.github` (What, Why, Impact, Release notes; at most 4 bullets per section). **Reviewer judgment.**
- Stop only processes you started.
- ACP is Go only (ADR-1 in `docs/ADR.md`); do not add Python, Textual or compatibility shims for them.

## Shared rules

Shared across the organisation. Where one disagrees with a rule specific to this repository, the repository rule wins. In particular: no comments, `.claude/rules/docs.md`, the pull request template, and "Do not commit unless asked".

- `.claude/rules/diagrams.md`: draw.io, in `docs/diagrams/`
- `.claude/rules/documentation.md`: where docs and decisions live
- `.claude/rules/engineering.md`: design, dependencies, tests
- `.claude/rules/git.md`: branches, commits, merging
- `.claude/rules/pull-requests.md`: what a PR description says
- `.claude/rules/security.md`: no secrets, least privilege
- `.claude/rules/work-tracking.md`: every change has a ticket
- `.claude/rules/writing.md`: crisp writing
