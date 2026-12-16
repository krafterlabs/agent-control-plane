---
paths:
  - "internal/tui/**"
  - "internal/cli/color.go"
  - "internal/cli/tui.go"
---

Rules are in `AGENTS.md` section 9; this adds dashboard-specific detail only.

- Layout modes by size: wide (100+ columns), medium (60-99), narrow (under 60), tiny (under 12 rows). Golden frames exist for 140x40, 100x28, 70x20 and 40x10; keep them byte-identical unless the layout change is intended.
- New state, token or color: add it to the one table (`stateLabels`, `palette` in `style.go`; they become `STATE_LABELS` in `internal/constants` when `tui` migrates) and cover it in `TestColorCodingDistinguishesMeaning`. Never branch on color in a view.
- Every string from a `Snapshot` or `Detail` passes through `clean*` in `sanitize.go` before it is stored; add new fields there.
- Honor `NO_COLOR`, `ACP_THEME=light|dark`, `ACP_ASCII=1` and `TERM=linux`; ASCII mode uses no non-ASCII glyphs.
- Health data that cannot be read is shown as Unknown with its source, never guessed; a failed refresh keeps the last snapshot marked STALE.
- Operator actions are limited to fail or drop with a reason, and must carry the attempt the operator saw.
