---
name: acp-worker
description: Do an ACP (agent control plane) ticket. Use when you were handed a ticket or a brief file, when a task mentions ACP_TICKET or an ACP ticket to carry out, or before `acp report`.
license: MIT
metadata:
  version: "0.2.1"
  author: krafterlabs
---

# ACP worker

ACP routes scoped tasks between coding agents. You were handed one. To delegate work instead, use the acp-orchestrator skill.

## When to use

- You were handed an ACP ticket, or your first message names a brief file.
- You are about to run `acp report`.

## Steps

1. Run `acp role worker`. ACP verifies your live process; a name you choose proves nothing. An `acp` older than 0.19 rejects `worker`: run `acp role driver` there.
2. Read your brief with your file-reading tool: your first message names the file, and `acp` commands already know your ticket, so there is no need to read environment variables. Format: [references/brief.md](references/brief.md).
3. Run one command per call, without `;`, `&&` or `|`: a chained command may stop for a human to approve it.
4. Do the work inside the write scope the brief names, and run the checks it asks for.
5. Finish with `acp report --evidence "<what changed, which checks ran, what remains>"`. Format: [references/report.md](references/report.md).

## Exit codes and what to do

| Code | Meaning | Do |
|---|---|---|
| 0 | done | continue |
| 1 | refused or failed | read the message; do not retry blindly |
| 2 | bad usage | fix the command line |
| 3 | queued | wait or check `acp status` |

- `not permitted`: your role does not allow that command. Do not try to change roles to get around it.
- `ticket changed` or a stale attempt: someone else acted first. Re-read `acp status` before doing anything.
- Run `acp doctor` when the environment looks wrong.
- Lines that start `[acp message from your orchestrator]` come from your ticket's owner.

## Discover commands

`acp help --json` lists commands, their flags and exit codes. Prefer it over parsing human help. Pass `--json` on every call that offers it; a failed command then also prints one JSON error object on stderr. `config edit` and `roles edit` need a terminal, so do not call them.

## Output

One `acp report --evidence` call that says what changed, which checks ran and what remains.

## Rules

For a review ticket, add `--verdict pass` or `--verdict fail`.

Never edit outside your scope. Never accept your own work. Say plainly when a capability is unavailable instead of guessing. Do not put secrets in evidence.
