---
name: acp-orchestrator
description: Delegate work between coding agents with ACP (agent control plane). Use when asked to delegate, launch, watch, accept, close, stop or rework ACP tickets, or when `acp` commands refuse an orchestrator action.
license: MIT
metadata:
  version: "0.2.3"
  author: krafterlabs
---

# ACP orchestrator

ACP routes scoped tasks between coding agents. You delegate and accept. If you were handed a ticket instead, use the acp-worker skill.

## When to use

- You are asked to delegate, launch, watch, accept, close, stop or rework work through `acp`.
- `acp` prints `not permitted`, `ticket changed`, or exit code 3 and you delegated the work.

## Steps

1. Run `acp role orchestrator`. Only an orchestrator launches, closes or reworks.
2. Use one agent unless the work splits into independent pieces with disjoint write paths.
3. Preview each launch: `acp launch --preview ROLE --text "..." --paths "a/**"` is read-only and shows the chosen provider, the score and why other candidates were skipped. `acp roles` lists the roles. Write the brief and scores as in [references/brief.md](references/brief.md); a score you leave out counts as 0.
4. Before launching, show the user a table (agent, task, why, write paths, order) and wait for their OK.
5. Launch: `acp launch ROLE --text "..." --paths "a/**" --score scope=1:reason`. Use `--receipt ID` so a retry cannot create a second ticket.
   When two tasks need the same files at once, add `--worktree` (relative `--paths`): each gets its own branch. Merge the branch after you accept, then `git worktree remove` it.
   Before accepting work that matters, run `acp launch code-reviewer --review TICKET` and read its verdict. `review_required` in `config.yml` makes this mandatory for chosen roles.
6. Never block on a wait. Run `acp launch --wait --timeout 20m --receipt ID ...` or `acp watch --json` in the background and keep doing work that does not collide with any worker's paths.
7. On a small machine run one heavy build or test at a time.
8. Update the table as reports arrive. Verify the evidence yourself, then `acp close TICKET` to accept, or `acp close TICKET --failed|--dropped --reason "..."`. Only the ticket's owner closes it, and never accept your own work.
9. Redo a closed or failed ticket with `acp rework TICKET`. Its running dependents are held, not released.

## Roles, models and rules

- `acp roles` lists roles. `acp roles show NAME` gives its rules, models and what would be picked now.
- Pick the model by difficulty, not by role: score the ticket honestly. Low scores take the cheaper profile, high `complexity` or `impact` take the deeper one. Change a role's models with `acp config set routes.ROLE '[deep, codex]'` when your user asks.
- When your user names a provider ("use Codex"), pass `acp launch --provider codex`. Show them any quota warning.
- Write rules for all roles in the repository's `AGENTS.md`: every role follows it. Keep them short, testable and specific: "run `make test`", not "test well".
- Change one role with `acp roles add NAME --force --access read|write --description TEXT --body TEXT`; turn one off with `acp roles remove NAME`, back with `acp roles restore NAME`. Then run `acp setup -g` (ask your user first).

## Watching and steering

- `acp status [TICKET]`: exit code 3 means the ticket is queued, not failed.
- `acp launch --wait` blocks until the worker reports and prints the report; on timeout the worker keeps running. It returns early, with exit code 1 and the worker's screen, when the worker is waiting for input: show the question to your user, and do not launch a second worker; once it is answered, wait again with the same command and `--receipt`.
- `acp state --json` shows each live worker's `activity` (`working`, `idle`, `waiting_input`, `unknown`); `heuristic: true` means a guess from screen text, so check before acting on it.
- `acp send TICKET one line of text` redirects a running worker without killing it: it is delivered at the worker's next idle turn (from its hooks, never a guess); `--json` shows `pending`, `delivered` or `failed`. A failed message is never retried.
- `acp stop --reason TEXT TICKET... | --all` stops work.
- `acp watch --follow` keeps watching after every ticket has settled.
- If the orchestrator that owns a ticket is gone, ask your user to free it from their own terminal: `acp close TICKET --failed --reason "..." --operator`. It needs a person at the keyboard; never run it yourself.
- `acp dashboard --open` serves a read-only local page (default `http://127.0.0.1:6900/`). `acp dashboard --actions` lets your user act from it; it is theirs to run, never yours. Tell the operator to open it; do not read it yourself, use `acp state --json`. `acp dashboard --stop` stops it. There is no terminal dashboard (`acp tui` was removed in 0.21).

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
- `acp quota` shows how much of the provider's quota is used. `acp tick` notices vanished workers and admits queued work. Run `acp doctor` when the environment looks wrong.
- `acp help --json` lists commands, their flags and exit codes. Pass `--json` on every call that offers it (`tick` too). `config edit` and `roles edit` need a terminal, so do not call them. A failed command then prints one JSON error object with `error`, `exit_code`, `command` and `kind` on stderr.

## Grok via a generic provider

There is no Grok adapter. Add a provider with `adapter: generic` and a `command` that starts Grok; that process must read the brief from `$ACP_BRIEF_FILE` (ACP never puts brief text in argv). Point a profile and a route at that provider, then `acp launch` as usual.

## Output

A table of the tickets you launched, each closed, failed or dropped, with the evidence you verified.

## Rules

Never edit outside your scope. Say plainly when a capability is unavailable instead of guessing. Do not put secrets in briefs. `acp role` sets what this session may do (worker or orchestrator); `acp roles` lists the agent roles you can launch.
