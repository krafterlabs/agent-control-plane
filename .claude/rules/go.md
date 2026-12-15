---
paths:
  - "**/*.go"
---

Conventions are in `AGENTS.md`; this adds Go-specific detail only.

- Layout, naming and declaration order: AGENTS.md sections 2 and 3 (`internal/archtest`). New constants, tables and sentinel errors go in `internal/constants/<domain>.go` in SCREAMING_SNAKE_CASE; new structs, interfaces and named types go in `internal/types/<domain>.go`; helpers used by two or more packages go in `internal/utils/<domain>.go`. Behavior goes in a file named by job. Put exported declarations above helpers in every file. Packages without a `.migrated` file still use `types.go` and `consts.go` until their migration step (ADR 0024).
- Env names, config keys and hook event names are named constants, never literals. Layers and import directions: `docs/HLD.md`; `tui` imports foundation only, backend never imports `cli`, `tui` or `app`.
- Modular code: one job per file, one file per CLI command and per dashboard pane or tab; a function does I/O or decides, not both. Files over 400 lines and functions over 60 are a backlog, not a failure.
- The default configuration is `configs/default.yml`, embedded by `configs/embed.go`.
- Wiring and mocks: AGENTS.md section 5 (providers.go -> wire.go -> wire_gen.go via `make generate`; `go:generate` next to the consumer interface). Add a new component by writing a provider in `internal/app/providers.go`, listing it in `wire.go`, then `make generate`. Never edit `wire_gen.go` or generated mocks by hand.
- Config: AGENTS.md section 6. A new config field needs a `mapstructure` tag, a validation rule if it can be wrong, and a refreshed route golden (check the diff first).
- Security: AGENTS.md section 7. Build argv as arrays, never shell strings; user text goes after `--`.
- Errors: wrap with `%w`, name the thing that failed, and report all validation problems together (`errors.Join`).
- Transactions never span a subprocess. Reserve in a transaction, launch outside it, record the result.
