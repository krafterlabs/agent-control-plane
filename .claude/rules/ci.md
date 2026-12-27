---
paths:
  - ".github/**"
  - "scripts/**"
  - "Makefile"
  - ".githooks/**"
  - "codecov.yml"
---

Rules are in `AGENTS.md` sections 2, 8 and 10; this adds CI and release detail only.

- `ci-ok` is the only required check; `ci.yml` has two jobs on purpose: every job bills a rounded-up minute, so add a step, not a job. No workflow approves a pull request: the approval comes from a person. The Go filter lists documentation paths to skip and counts everything else as code; never use `!**/*.md`. The merge run is gone because the ruleset requires an up-to-date branch (`scripts/test-ci.sh` checks both). Caching is the built-in caching of `setup-go` and `setup-node`; do not hand-build a cache layer with `actions/cache`. Prefer an existing action or the platform feature over a script (ADR-5). Both repositories are public, so minutes are free; the cost is wait time, which is why changes are pushed once, as a draft, then marked ready.
- Every action is pinned to the full commit SHA of its latest release, with the version in a comment (ADR-5); `scripts/test-ci.sh` fails otherwise. The repository allows GitHub-owned actions plus an explicit list; every other action a workflow uses must be on that list (`dorny/paths-filter`, `goreleaser/goreleaser-action`, `raven-actions/actionlint`). The list is set by the organization, so a repository cannot change it. A workflow with an action that is not allowed fails at once with `startup_failure` and no jobs; `scripts/test-ci.sh` fails first, so check this list when you add an action or see a run with zero jobs.
- `make verify` runs every stage CI runs; keep it and `ci.yml` in step. Scripts are POSIX `sh`, with a test beside them (`scripts/test-*.sh`).
- Releases: a merge that adds a `## [X.Y.Z]` section to `CHANGELOG.md` is tagged and built by GoReleaser (ADR-5); the release text is that CHANGELOG section plus the install and update lines (`scripts/release-notes.sh`), never commit subjects. `web/dist` is not committed (ADR-4): CI and GoReleaser run `make web` first, and `make build`, `make test`, `make cover` and `make setup` depend on it.
- Network failures in `actions/checkout` or `dorny/paths-filter` are transient: re-run the failed job (`gh run rerun --failed`) before changing anything.
- Repository settings (rulesets, allowed actions) are the owner's. Agents propose the change in the pull request and do not apply it.
