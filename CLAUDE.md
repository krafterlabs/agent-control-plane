@AGENTS.md

# Claude-specific notes

- Call the advisor before substantive work and again before declaring done. Make the deliverable durable (files written) before the final advisor call.
- Use `/ponytail-review` on a change and `/ponytail-audit` on the whole repo. Report the findings in the pull request or `docs/TODO.md`, then fix them test-first.
- Never commit unless the user asks. The git index may hold old partial staging; leave it alone.
- Never run `acp setup -g` or `make setup` against the real home unless the owner asks in the current session; use `--home` or `DRY_RUN=1` with `ACP_INSTALL_HOME=<scratch>`.
- Put temporary files in the session scratchpad directory, not `/tmp`.
- Command output here may be condensed by RTK. Treat it as complete; use `rtk bypass <cmd>` only when a result is empty or garbled.
- Go tools are user-local: start Bash calls with `export PATH=$HOME/.local/go/bin:$PATH`. The shell cwd resets between calls, so use absolute paths.
- Do not write a Bash heredoc that contains `$(...)` into a Makefile; use the Write or Edit tool.
- The user's email is private. Never put it in a module path, request or commit text.
- Area rules load by path from `.claude/rules/` (go, tests, web).

## Code graph

- `.claude/hooks/graphify.sh` builds `graphify-out/` (git-ignored) in cloud sessions and refreshes it after each turn. Elsewhere install it yourself: `uv tool install graphifyy==0.9.132`.
- For codebase questions ask the graph first: `graphify query "<question>"`, `graphify callers NAME`, `graphify callees NAME`, `graphify outline FILE`. Without `graphify`, search as usual.
