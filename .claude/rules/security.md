# Security

- Never commit secrets or personal tokens, and never ask anyone to create one for CI.
- Workflows declare `permissions` explicitly, least first.
- New or changed workflow actions are pinned by full commit SHA with the version in a comment.
- Never put untrusted values (titles, bodies, branch names) inside `run:`; pass them through `env`.
- Report vulnerabilities as the organisation's `SECURITY.md` (in `krafterlabs/.github`) says, never in a public issue.
