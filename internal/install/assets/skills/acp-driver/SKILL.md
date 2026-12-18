---
name: acp-driver
description: Take part in ACP (agent control plane) work. Use when a task mentions an ACP ticket, ACP_TICKET, a brief file, `acp` commands, or when asked to delegate, launch, report, accept, close or rework work between coding agents.
---

# ACP driver

ACP routes scoped tasks between coding agents. This skill is the one provider-neutral way to take part.

## If you were handed a task (driver)

1. Run `acp role driver`. ACP verifies your live process; a name you choose proves nothing.
2. Read your brief with your file-reading tool: your first message names the file, and `acp` commands already know your ticket, so there is no need to read environment variables. Run one command per call, without `;`, `&&` or `|`: a chained command may stop for a human to approve it. Stay inside the write scope the brief names. Format: [references/brief.md](references/brief.md).
3. Do the work and run the checks the brief asks for.
4. Finish with `acp report --evidence "<what changed, which checks ran, what remains>"`. Format: [references/report.md](references/report.md).

## If you delegate (orchestrator)

1. Run `acp role orchestrator`. Only an orchestrator launches, closes or reworks.
2. Preview first: `acp launch --preview ROLE --text "..." --paths "a/**"` is read-only and shows the chosen provider, the score and why other candidates were skipped.
3. Launch: `acp launch ROLE --text "..." --paths "a/**" --score scope=1:reason`. Use `--receipt ID` so a retry cannot create a second ticket.
4. Watch: `acp status [TICKET]`. Exit code 3 means the ticket is queued, not failed. For a step you must finish before the next one, `acp launch --wait --timeout 20m ...` blocks until the worker reports and prints the report; on timeout the worker keeps running. It also returns early, with exit code 1 and the worker's screen, when the worker is waiting for input: show the question to your user, and do not launch a second worker; once it is answered, wait again with the same command and `--receipt`. `acp state --json` shows each live worker's `activity` (`working`, `idle`, `waiting_input`, `unknown`); `heuristic: true` means a guess from screen text, so check before acting on it. To redirect a running worker without killing it, `acp send TICKET one line of text`: it is delivered at the worker's next idle turn (from its hooks, never a guess) and shows as `[acp message from your orchestrator] ...`; `--json` shows whether it is `pending`, `delivered` or `failed`. A failed message is never retried; send again or close the ticket.
5. Review the report, then `acp close TICKET` to accept, or `acp close TICKET --failed|--dropped --reason "..."`. Only the ticket's owner closes it, and never accept your own work.
6. Redo a closed or failed ticket with `acp rework TICKET`. Its running dependents are held, not released.

## Exit codes and what to do

| Code | Meaning | Do |
|---|---|---|
| 0 | done | continue |
| 1 | refused or failed | read the message; do not retry blindly |
| 2 | bad usage | fix the command line |
| 3 | queued | wait or check `acp status`; do not launch again |

- `not permitted`: your role does not allow that command. Do not try to change roles to get around it.
- `ticket changed` or a stale attempt: someone else acted first. Re-read `acp status` before doing anything.
- A worker whose terminal vanished is Blocked, never relaunched automatically. Its owner decides: close it as failed or dropped, then rework if needed.
- `acp quota` shows how much of the provider's quota is used; ACP reads it by itself, there is nothing to record. `acp tick` notices vanished workers and admits queued work.
- Run `acp doctor` when something about the environment looks wrong.

## Discover commands

`acp help --json` prints a machine-readable manifest of commands and exit codes. Prefer it over parsing human help.

## `--json` on report, close, rework and send

`acp send --json` prints `ticket`, `message`, `state` (`pending`, `delivered`, `failed`) and `reason`. `acp report --json`, `acp close --json` and `acp rework --json` print machine-readable output, and with `--json` on the command line a failed command also prints one JSON error object on stderr (`error`, `exit_code`, `command`, `kind`). To stop work use `acp stop --reason TEXT TICKET... | --all`; to follow tickets use `acp watch --json`.

## Show the operator what is happening

`acp dashboard --open` serves a read-only local page (default `http://127.0.0.1:6900`, printed with a one-run token) with the agents, queue, live events, graph and quota. Tell the operator to open it; do not read the page yourself, use `acp state --json`.

## Blocking launch

For a step you must finish before the next one: `acp launch --wait --timeout 20m --receipt ID ROLE ...`. It blocks until the worker reports and prints the report; on timeout the worker keeps running. It returns early, with exit code 1 and the worker's screen, when the worker is waiting for input: show the question to your user, and do not launch a second worker; once it is answered, wait again with the same command and `--receipt`.

## Grok via a generic provider

There is no Grok adapter. Add a provider with `adapter: generic` and a `command` that starts Grok; that process must read the brief from `$ACP_BRIEF_FILE` (ACP never puts brief text in argv). Point a profile and a route at that provider, then `acp launch` as usual.

## Rules

Never edit outside your scope. Never accept your own work. Say plainly when a capability is unavailable instead of guessing. Do not put secrets in briefs or evidence. `acp role` sets what this session may do (driver or orchestrator); `acp roles` lists the agent roles you can launch.
