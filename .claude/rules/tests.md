---
paths:
  - "**/*_test.go"
  - "testdata/**"
---

Test policy is in `AGENTS.md` section 8; this adds test-specific detail only.

- Tests sit beside the file they test: `foo.go` has `foo_test.go` in the same directory, in the package under test. Fixtures, goldens and captures live under the root `testdata/`, at the path of the package that uses them (`testdata/internal/tui/frame_*.txt`), reached from the test through a `TESTDATA` relative-path constant. No `tests/` tree. `cmd/acp` e2e and PTY tests stay beside `main.go`. Exemptions and the per-package `.migrated` list are in AGENTS.md section 8.
- Test constants are SCREAMING_SNAKE_CASE too (placement is free).
- Store tests open a real temp SQLite database (`t.TempDir()`); do not mock the store.
- Mocks (`gomock`) are for interactions: "called once with this handle". Use `terminalmock.NewMockHost` and `NewMockActions`. Keep stateful stubs (`fakeSrc`, `terminal/fake`) where a test needs behavior, not call counts.
- Unexpected calls on a mock fail the test; set `EXPECT()` before the action under test.
- Update goldens with `go test ./internal/<pkg> -update`, then read the diff. Config route goldens should differ only in the `generation` line after a schema change.
- New behavior is covered by unit tests in the package; do not add end-to-end tests ([ADR 0037](../../docs/ADR.md#0037-test-data-lives-in-the-root-testdata-folder)). The existing e2e tests run the real binary through a rig with `ACP_BACKEND=fake` or isolated tmux (`-L` socket).
- Run `go test -race -count=3 ./cmd/...` after touching anything timing-related.
- Write the failing test first for every bug.
