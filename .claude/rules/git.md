# Git

- Branch from `master` as `<type>/<ticket>-<short-slug>`, lowercase with hyphens: `fix/42-login-timeout`, `feat/eng-12-export`. Keep it short-lived.
- Types: feat, fix, docs, refactor, test, chore, ci, build, perf. The ticket is an issue number or tracker key; leave it out only when none exists. Automation may use `claude/` and `dependabot/`.
- Commit and PR titles follow Conventional Commits: `type(scope): summary`, imperative, at most 72 characters. The same types, plus `revert`.
- The body says why. The footer is `Refs <ticket>` or `Closes #N`. Mark a breaking change with `!` or `BREAKING CHANGE:`.
- One logical change per commit.
- Never push to `master` or force push a shared branch. Never bypass the hooks with `--no-verify`.
- Squash merge only, after review and green CI. The PR body becomes the commit message, so it carries the footer too.
