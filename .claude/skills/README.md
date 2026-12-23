# Project skills

Loaded by Claude Code from this directory. Each skill is `<name>/SKILL.md`; longer material sits next to it and is read only when needed.

- [acp-test](acp-test/SKILL.md): run and write tests (pyramid, goldens, flake check).
- [acp-perf](acp-perf/SKILL.md): benchmarks, benchstat, pprof, budgets from the benchmark baseline.
- [acp-review-loop](acp-review-loop/SKILL.md): verify, review, fix, repeat (max three iterations).
- [acp-conventions](acp-conventions/SKILL.md): coding standards checklist and how each rule is checked.
- [acp-safe-setup](acp-safe-setup/SKILL.md): installer safely (user-invoked only; never live).
- [graphify](graphify/SKILL.md): build and query the code graph. Third party (Apache-2.0), written by `graphify claude install --project` 0.9.132; reinstall to update, do not edit.

The installed skills for agents are separate: `internal/install/assets/skills/acp-worker/` and `acp-orchestrator/`.
