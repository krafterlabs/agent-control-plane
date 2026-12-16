# Review guide

Review against `AGENTS.md`. Report only concrete failures, each with the input or situation that triggers it.

Check first:
- Behavior regressions from moved or merged code, and tests that no longer fail when the code breaks.
- Security rules: brief text never in argv or the environment, text from tickets and terminals sanitized, roles enforced, private file modes.
- Config: keys lowercase, strict decode, no automatic environment binding.
- Dependency injection through wire in `internal/app`; generated files current (`make check-generated`).
- Principles: YAGNI first (no interface without a second consumer or a mock that asserts an interaction), then KISS, DRY and SOLID. Split by job, never by line count.
- Layout: in migrated packages (a `.migrated` file) and the foundation, types live in `internal/types`, constants and sentinel errors in `internal/constants`; unmigrated packages keep `types.go` and `consts.go`. Exported declarations first, no comments in Go files, import directions. All enforced by `internal/archtest`.
- Docs: a change in structure updates `docs/HLD.md`; a decision updates or adds an entry in `docs/ADR.md`.

Ignore formatting and taste.
