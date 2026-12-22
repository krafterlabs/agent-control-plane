---
paths:
  - "docs/**"
  - "README.md"
  - "CHANGELOG.md"
  - "AGENTS.md"
---

Rules are in `AGENTS.md` sections 1 and 3; this adds documentation detail only.

- `docs/` holds three files: `ADR.md` (why), `HLD.md` (structure and reference), `TODO.md` (what is open). `ADR.md` holds five decisions (ADR-1 to ADR-5). Change one by editing its Decision and Limits to what is true now and adding one dated History line; never add a sixth without the owner, and keep the index in step. A change that alters a decision or the structure updates ADR and HLD in the same pull request.
- `TODO.md` lists only open items, grouped by who can unblock them. When an item is done, delete it: history is in `CHANGELOG.md` and git. Keep it under 15 KB.
- `README.md` is for a new user: what it is, install, first run, the command table, one pointer per deep topic. Flags and JSON shapes live in `acp help --json` and in the `acp-worker` and `acp-orchestrator` skills, not here. Keep it under 10 KB.
- `CHANGELOG.md` follows Keep a Changelog. Work in progress goes under `## [Unreleased]`; a new `## [X.Y.Z] - date` section releases when the pull request merges (ADR-5), so add one only when you mean to release.
- Plain words, short sentences, no marketing. A statement of fact has one home; link to it from other files.
- Never leave a merge conflict marker in a file. **Checked by:** `internal/archtest` `TestNoMergeConflictMarkersAreCommitted`.
