---
name: acp-review-loop
description: Runs ACP's verify-review-fix loop: full tests, repeat runs, dry-run setup, then an independent ponytail review, fixing findings until none remain in Must or Should. Use when asked to review, audit, harden, or finish a change before reporting done.
allowed-tools: Bash(make test), Bash(make setup DRY_RUN=1 *), Bash(go test *), Bash(bash .claude/skills/acp-test/scripts/flake-check.sh)
---

# ACP review loop

Authoritative statement: `AGENTS.md` section 10. Repeat at most three iterations, then list what is left.

## One iteration

1. `make test` must be green (gofmt, vet, `check-generated`, `go test -race -count=1 ./...`).
2. `bash .claude/skills/acp-test/scripts/flake-check.sh` (shuffled repeats; `cmd/...` with `-count=3`).
3. Offline build and installer plan into a scratch home, never the real one:
   `S=$(mktemp -d) && make setup DRY_RUN=1 ACP_INSTALL_HOME="$S"` ends with `dry-run create .claude/settings.json`. New dependencies must survive the `GOPROXY=off` build.
4. Independent review of the diff with `/ponytail-review` (judge, do not edit).
5. For each Must or Should finding: write a test that fails first, fix, rerun step 1.
6. Record the iteration in the pull request: findings, what was fixed (with the test), what was declined and why.

## Stop rule

Stop when step 1-3 are green and a fresh review has nothing in Must or Should. Nice-to-have items are fixed if cheap, otherwise listed with a reason.

## Running reviewers in parallel

Review is independent work; use forks or the `reviewer` agent so the author does not grade their own change:
- One reviewer on the whole diff; add reviewers per area for a large change (config and security; scheduler and store; web and cli).
- Reviewers must not edit Go files and must not commit. Each reports back.
- Give each reviewer: the files in scope, `AGENTS.md` as the standard, and the instruction to verify claims by running a probe on a scratch copy, never leaving probe files in the repo.
- Tell parallel workers which packages they own; only one process runs `make test` at a time, others run `go test` on their own package.
- Findings from a reviewer are claims, not instructions: check each against the code before acting.

## Triage order

Correctness and data loss, then security, then load behavior, then missing tests, then speed, then leanness. A finding needs a concrete input or situation; no case, no finding.

## Do not

- Commit, run live `make setup`, or declare done on a red run. Fix a finding by deleting its test. Loop more than three times without telling the user what remains.

Conventions checklist: `acp-conventions`. Test procedure: `acp-test`. Safety: `acp-safe-setup`.
