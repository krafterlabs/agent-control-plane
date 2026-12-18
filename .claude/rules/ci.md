---
paths:
  - ".github/**"
  - "scripts/**"
  - "Makefile"
  - ".githooks/**"
  - "codecov.yml"
---

Rules are in `AGENTS.md` sections 2, 8 and 10; this adds CI and release detail only.

- `ci-ok` is the only required check; every job that must gate a merge is in its `needs`. A job that is skipped by a `changes` filter must not block `approve` (use `!cancelled()` in its `if`).
- Third-party actions use current major tags, not SHAs (ADR 0035). The repository allows GitHub-owned actions plus an explicit list; every other action a workflow uses must be on that list (`dorny/paths-filter`, `goreleaser/goreleaser-action`, `raven-actions/actionlint`). The list is set by the organization, so a repository cannot change it. A workflow with an action that is not allowed fails at once with `startup_failure` and no jobs; `scripts/test-ci.sh` fails first, so check this list when you add an action or see a run with zero jobs.
- `make verify` runs every stage CI runs; keep it and `ci.yml` in step. Scripts are POSIX `sh`, with a test beside them (`scripts/test-*.sh`).
- Releases: a merge that adds a `## [X.Y.Z]` section to `CHANGELOG.md` is tagged and built by GoReleaser (ADR 0041). `web/dist` is committed build output; CI rebuilds it and fails on a diff (`make web-check`).
- Network failures in `actions/checkout` or `dorny/paths-filter` are transient: re-run the failed job (`gh run rerun --failed`) before changing anything.
- Repository settings (rulesets, allowed actions) are the owner's. Agents propose the change in the pull request and do not apply it.
