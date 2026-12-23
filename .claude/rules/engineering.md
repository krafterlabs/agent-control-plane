# Engineering

- One reason to change per module. Extend by adding a module, not by adding branches to an existing one.
- Depend on small interfaces owned by the caller. Keep I/O at the edges.
- Change behaviour with a test that fails without the change. Where tests live and what they cover follows `AGENTS.md` and `.claude/rules/tests.md`.
- Repository rule, which wins: no code comments at all (`AGENTS.md`).
- Never add a dependency without need.
- Never skip, disable or loosen a check to get CI green.
- Never commit secrets.
