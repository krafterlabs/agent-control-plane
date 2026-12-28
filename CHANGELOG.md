# Changelog

All notable changes are listed here. Releases are cut on merge: when `master` gets a `## [X.Y.Z] - date` section that has no `vX.Y.Z` tag yet, the release workflow tags it and GoReleaser builds the archives and publishes that section as the GitHub release notes (ADR 0041). Format: [Keep a Changelog](https://keepachangelog.com/), versions follow [SemVer](https://semver.org/).

Each version is `## [X.Y.Z] - YYYY-MM-DD` with **Added**, **Changed**, **Fixed** or **Removed** lists, one line per change a user can see. That section is the text of the GitHub release (`scripts/release-notes.sh`), followed by the install and update commands.

## [Unreleased]

## [0.47.0] - 2026-12-28

### Added

- `acp quota --json` and `acp state --json` report each quota reading's `source`.

### Changed

- The web console puts tickets first on phones, shows the decision box under the ticket title, opens the report before you accept, and says "ticket" and "Queued" throughout.

### Fixed

- A worker that reports before its launch is recorded is no longer refused, so its ticket no longer stays running.
- Blocked counts agree, Enter works in action dialogs and after `j` or `k`, and Ledger and Usage fit narrow screens.

## [0.46.0] - 2026-12-27

### Changed

- `acp setup` keeps no backup of the `acp` binary it owns, so a rollback no longer downgrades it. This release also upgrades the ledger, so an older `acp` cannot open it.
- `uninstall.sh --purge` now refuses while worker worktrees exist, and lists them.

### Fixed

- `uninstall.sh --purge` no longer deletes uncommitted work in worker worktrees.
- `acp launch --allow` now applies to the real launch and to repeats, not only the preview.
- A refused or partial `acp setup -g --rollback` no longer removes the Claude plugins.
- `acp setup -g` writes to `CLAUDE_CONFIG_DIR` when you set it. One Claude folder is managed, chosen by the shell that runs setup: run it from the same shell each time.
- A second foreground dashboard no longer orphans the background one.
- A failing plugin install no longer adds setup generations on every run.
- The Pipeline map works when it was opened before the first ticket.
- Your own action no longer shows "the ticket changed state".
- The dashboard says when data is missing, notifies for other sessions that ask while the tab is visible, and no longer reports "None" when schedules fail to load.

## [0.45.0] - 2026-12-26

### Added

- `acp state --json` lists agent sessions that are not tickets, with their folder, state and the tool asking permission. Run `acp setup -g` once so they report it.
- `acp status TICKET --detail` shows the ticket's brief and last report; the dashboard shows them once you enter the actions code.

### Fixed

- `acp dashboard --actions` now takes over from a dashboard already running in the background, instead of failing with "port in use".
- A read-only dashboard says so, and running and queued tickets have their buttons on the row.
- The Ledger history is in time order.
- A provider you disabled no longer shows old quota in the dashboard or the band.
- "Asking you" now clears when the tool you allowed finishes, not only at the end of the turn.
- `acp watch --json` gives each ticket's first event the real time and previous state.

## [0.44.0] - 2026-12-25

### Added

- Rework resumes a Codex worker's earlier session. Run `acp setup -g` once and trust the new hook in Codex when it asks; until then a rework starts fresh, as before.

## [0.43.0] - 2026-12-25

### Added

- `acp handover --to SESSION TICKET...` gives the tickets of an ended orchestrator to a live one, so a resumed or forked session can close or rework them again. Only you can run it, from your own terminal or the actions dashboard.

## [0.42.0] - 2026-12-25

### Added

- Tokens and cost for each Claude ticket in `acp status`, `acp state --json` and the dashboard. Cost uses only the prices in your `pricing:` table; `--` means unknown.

## [0.41.0] - 2026-12-25

### Added

- The dashboard queue shows launch order and lets you set a ticket's priority.

### Fixed

- `acp pause` and `acp resume` try every ticket and report what changed, even when one fails.
- A paused ticket no longer shows a run time or claims it will start.
- Tab completion and `acp state` cover the new pause commands and a paused queue.

## [0.40.0] - 2026-12-25

### Added

- Pause and resume queued tickets, or the whole queue, with `acp pause` and `acp resume` or from the dashboard.
- `acp priority TICKET low|normal|high` moves a queued ticket up or down the line.

## [0.39.4] - 2026-12-25

### Fixed

- The dashboard's "Close as failed" button in the ticket panel is readable again, and Stop is marked as destructive everywhere.
- Closing the dashboard tab no longer interrupts an action that is already running.
- Settings saved at the same moment no longer overwrite each other.
- A message the dashboard could not send is no longer logged as sent.
- The command palette button can be activated by saying its visible label.

## [0.39.3] - 2026-12-25

### Fixed

- GitHub release pages show the release notes again instead of being empty.
- On narrow screens the dashboard header shows its whole status line, and a failed recurring ticket uses the full width.
- A quota stop on a Sonnet worker says it was the Sonnet week.
- The `acp schedule` usage line lists `--operator`.

## [0.39.2] - 2026-12-25

### Fixed

- A schedule removed while it was running no longer comes back.
- A schedule that fails to submit shows why in `acp schedule` and on the dashboard.
- `acp schedule remove NAME --operator` works from your own terminal.
- A quota stop now counts the Sonnet week for Sonnet workers.
- Recurring run times no longer drift later with each run.

## [0.39.1] - 2026-12-25

### Fixed

- A worker no longer starts when its provider is already at `stop_ceiling_pct`, only to be stopped at once.
- The New ticket box goes back to "Once" after scheduling a recurring ticket.
- A recurring ticket's name may not contain spaces, so the dashboard can always remove it.
- The message on a stopped ticket now says how to rework it.

## [0.39.0] - 2026-12-25

### Added

- Goals: `acp launch --goal TEXT` (or the New ticket box). The dashboard groups tickets by goal and counts what is done.

## [0.38.0] - 2026-12-25

### Added

- Recurring tickets: `acp launch --every 24h --name nightly-audit ...`, listed and removed with `acp schedule` and from the dashboard. A run is skipped while the previous one is still open.

## [0.37.0] - 2026-12-25

### Added

- Hard stops for running workers: `profiles.NAME.max_minutes` and `providers.NAME.stop_ceiling_pct`. The worker is stopped and the ticket shows Blocked with the reason.
- A dashboard started with `--actions` runs a scheduler pass every minute, so queued tickets start and limits apply without a command.

## [0.36.0] - 2026-12-25

### Added

- Theme, density and notifications are on the dashboard's Settings page and saved to `config.yml`.
- Add and remove roles and profiles from the Settings page. `acp config unset KEY` removes a key you added.

### Changed

- The Settings page uses the same cards as the other pages. The controls at the foot of the sidebar moved there.

## [0.35.0] - 2026-12-24

### Added

- Search on the dashboard's Settings page, and a retry button when settings cannot be read.

### Fixed

- A word or decimal typed into a number list on the Settings page is refused instead of being saved as 0.
- A refused action on the dashboard shows the whole reason, not only its first line.

## [0.34.0] - 2026-12-24

### Added

- A Settings page on the dashboard shows `config.yml` and, with `--actions`, changes it. Provider commands stay terminal-only.

### Fixed

- `acp config set` can change one size band of a route that was written as a list.

## [0.33.0] - 2026-12-24

### Added

- `acp dashboard --actions` lets you accept, fail, stop, rework, message and start tickets from the web page. It prints a link with a one-time code.
- `acp launch code-reviewer --review TICKET` (and "Request review" on the dashboard) has a second agent check reported work. With `review_required` in `config.yml`, those roles cannot be accepted without a passing review.
- The dashboard shows whether a review passed, and running steps show their role instead of "unknown".
- A reworked ticket tells the worker why it was sent back, and a Claude worker reopens its earlier session.
- `acp launch --worktree` (and a checkbox on the dashboard) gives a ticket its own git worktree and branch, so two agents can change the same files at once.

## [0.32.2] - 2026-12-24

### Fixed

- `acp doctor` shows the version of a provider CLI that prints a warning first, instead of the warning.

## [0.32.1] - 2026-12-24

### Fixed

- The `acp-orchestrator` skill installed by `acp setup` covers `watch --follow`, `close --operator` and `dashboard --stop`, matching the Claude Code plugin.

## [0.32.0] - 2026-12-24

### Added

- `acp launch --provider NAME` runs a ticket on the provider you choose and warns when its quota is near the limit.
- `acp setup -g` on a terminal asks once whether agents you start yourself enroll as orchestrator (`default_role`, default `ask`, which still enrolls until you answer).
- The ledger is upgraded on first use; an older `acp` cannot open it afterwards.

## [0.31.0] - 2026-12-24

### Removed

- `acp doctor` no longer checks for `rtk` or calls it required for setup.

## [0.30.0] - 2026-12-24

### Added

- `acp roles remove NAME` turns a role off and `acp roles restore NAME` brings it back; run `acp setup -g` to update the installed agents.
- `acp roles show NAME` prints a role's rules, models and what would be picked now.
- The orchestrator skill has a short guide on choosing models and writing rules.

## [0.29.0] - 2026-12-24

### Changed

- **Breaking:** the built-in roles are now `implementer`, `researcher`, `code-reviewer`, `arc-reviewer`, `ui-designer` and `general`. `reviewer`, `designer`, `writer` and `explorer` are gone: use `code-reviewer`, `ui-designer` and `researcher`. Finish or drop queued tickets with the old names before upgrading, then run `acp setup -g`.
- Every role follows the repository's own rules and works as a ticket worker or a native subagent.

## [0.28.4] - 2026-12-24

### Fixed

- Web console: the empty-run screen now copies a command that works from a fresh terminal.
- Web console: the quota ceiling warning sits above the summary tiles, and long step names and reasons no longer break the Queue tile.
- Web console: an activity event reads "is working" instead of "to working", and an empty weekly quota says so instead of showing a blank box.
- Web console: placeholder text now meets the 4.5:1 contrast rule, and the Usage queue lines up.

## [0.28.3] - 2026-12-24

### Fixed

- Gemini token usage reads the saved chat format, instead of showing 0.
- A Claude or Gemini profile is skipped when its program is not installed, so the next one on the route runs.

## [0.28.2] - 2026-12-24

### Fixed

- Full `--paths` entries and tickets saved under a symlinked directory now share write scopes with the real path.

## [0.28.1] - 2026-12-23

### Fixed

- Setup no longer replaces a symlinked `settings.json` when `CLAUDE_CONFIG_DIR` points outside `~/.claude`.
- A worker started through a symlinked directory now waits for the write scope held through the real path.
- Gemini token usage counts only the last 24 hours, not whole chat files.
- `acp launch` rejects `--brief` together with `--text` instead of dropping the text.


## [0.28.0] - 2026-12-23

### Added
- A built-in Codex launcher and the `codex` and `codex_review` profiles.
- `acp setup` installs `~/.codex/rules/acp.rules`, so a Codex worker can report without asking.

### Changed
- Every default route now ends on Codex: when Claude is full or over quota, work goes to Codex if it is installed. Set `providers: {codex: {enabled: false}}` to keep work on Claude.

## [0.27.0] - 2026-12-23

### Added
- A `general` role with no persona, for work that fits no specialist.
- `routes.default` and `routes.default_read` serve any role with no route of its own, so a role you add can launch at once.
- A route can be a plain list, which covers every task size.

### Fixed
- `researcher`, `designer` and `writer` failed to launch with "no route configured".

## [0.26.0] - 2026-12-23

### Removed
- The `orchestrator` job role, which could not be launched. Orchestrator is still the session role, with its `acp-orchestrator` skill. `acp setup -g` removes the old agent files.

## [0.25.2] - 2026-12-23

### Fixed
- The web Inbox no longer says "Nothing needs you" while a ticket is blocked.
- A ticket waiting on another's write scope now shows that ticket's name as well as its id.
- A ledger whose file mode cannot be set to 0600, or a queue reason that cannot be saved, is now reported instead of ignored.

## [0.25.1] - 2026-12-23

### Fixed
- `acp doctor` no longer fails on a missing tmux when another terminal backend is selected.
- A provider with an unknown `adapter` in `config.yml` is now rejected, instead of failing later at launch.
- `acp status` with more than one ticket name prints the usage, instead of listing every ticket.

## [0.25.0] - 2026-12-23

### Changed
- Releases can publish the binaries to the public Homebrew tap, so `brew install` keeps working if the source repository becomes private.

## [0.24.0] - 2026-12-23

### Changed
- When Homebrew manages `acp`, `acp update` upgrades it with `brew` and refreshes what `acp setup -g` installed, so it no longer writes over the Homebrew copy.

## [0.23.0] - 2026-12-23

### Added
- A Claude Code session you start yourself is enrolled as orchestrator, so you no longer run `acp role orchestrator` by hand. Set `default_role: none` to turn it off. Workers that ACP launches are unaffected.

## [0.22.1] - 2026-12-22

### Fixed
- Web console: it no longer shows "Disconnected" while no agent is running.

## [0.22.0] - 2026-12-22

### Added
- `acp setup -g` turns on Claude Code auto-update for the skills marketplace, so plugins update themselves. A setting you made yourself is left alone.

## [0.21.0] - 2026-12-22

### Added
- `acp close TICKET --failed|--dropped --reason TEXT --operator` frees a ticket whose orchestrator is gone, from your own terminal.

### Fixed
- Web console: dependency lines on the run map go around cards instead of behind them.
- `acp send` accepts a message that starts with `-`, such as `"- rerun the tests"`, instead of reading it as an unknown flag.

### Removed
- The terminal dashboard (`acp tui`). Use `acp dashboard`. Giving a running unmanaged agent a role, and the Setup and Config screens, went with it.

## [0.20.1] - 2026-12-22

### Fixed
- The kill command suggested when the dashboard port is held now stops only the process listening on it, not a browser or tunnel connected to it, and the message no longer says to just run again.

## [0.20.0] - 2026-12-22

### Added
- `acp dashboard --stop` stops the background dashboard.

### Changed
- Uninstall stops before removing anything when the setup rollback fails, so you can fix the cause and run it again.

### Fixed
- Web console: the run map leaves out long idle gaps, and a wide run opens at its latest end at a readable size.
- Web console: dependency lines on the run map end in an arrowhead.
- Web console: the run map is readable on long runs. The ruler and times show the date, cards are compact and no longer shrink to fit a tall run, and the "now" label stays readable.
- Web console: steps show their names instead of long ids, and each provider has one mark everywhere.
- On Linux, a worker no longer fails to start when `acp` may block sleep but the tmux session may not; the check now runs in the worker's own pane.
- A managed worker can no longer stop the dashboard with `acp dashboard --stop`.
- A native subagent that runs `acp role worker` no longer turns its orchestrator parent into a worker; the command now refuses.
- `acp close` stops the worker before freeing its write scope, and leaves the ticket as it is when the worker cannot be stopped.
- Uninstall warns when it cannot stop the dashboard.
- The web console no longer cuts off a slow quota reading after 10 seconds, and a cancelled dashboard command stops the programs it started.
- The console refetches only what changed, stays mostly quiet in a hidden tab and no longer re-renders everything every 5 seconds.
- All dashboard tabs share one `acp watch`, which no longer loads closed or dropped tickets.
- A response the console cannot read keeps the last good data and shows an error, and an empty ledger's graph is accepted.
- Uninstall stops the background dashboard.
- `acp completion` now replaces your shell rc file atomically, keeping its mode and any symlink.
- `acp config set`, `init` and `edit`, and `acp roles add` and `edit`, no longer replace a symlinked file and keep the file's mode.
- A slow dashboard keeps its state file, two `acp dashboard --ensure` runs no longer start over each other, and a reused process ID is not taken for the dashboard.
- Two `acp` processes no longer run the same vendor quota command at the same time.
- `acp quota --json` now includes `ceiling_pct`, like `acp state --json`.
- `acp update` no longer fails when the download takes longer than 15 seconds; the archive now has a 10 minute limit.
- A setup interrupted just after it finished no longer reports its own files as modified.
- `acp setup --rollback` leaves files behind a symlink alone and says so; it still removes ACP's hook entries from a linked settings file.
- A mouse or keyboard battery no longer counts as running on battery.
- Codex quota refresh reads recent sessions first, and a very long line no longer hides newer readings.
- A reworked ticket that depends on another reworked ticket no longer goes stale again.
- A message left half-sent by an interrupted process is marked failed instead of staying "sending".
- A damaged ticket record is reported as an error instead of being read as empty.
- A ticket closed, dropped or requeued while its worker was starting no longer leaves that worker running.
- Closing a ticket whose launch outcome was unknown now stops its worker.

## [0.19.0] - 2026-12-21

### Added
- Role files take an optional `tools` list (ADR 0075).
- `acp quota --refresh` reads every provider now, and the web Refresh button uses it.
- `acp watch --follow` keeps watching when every ticket has settled.
- `acp tick --json` prints the launched tickets and the delivered message count.
- `acp help --json` lists each command's flags and aliases.

### Changed
- The `acp-driver` skill is split into `acp-worker` and `acp-orchestrator`; `acp setup` removes the old copy it wrote.
- `acp role worker` replaces `acp role driver`, which still works. In `acp tui` the role picker key is `w`.
- The seven built-in agents are rewritten with the same sections, and each has only the tools it needs. Explorer, reviewer and orchestrator have no edit tools on Claude and Gemini; Cursor and Codex do not take a tool list.
- `acp setup -g` now also updates the Claude plugins, not only installs them.
- A read-only Claude agent's shell tool is now `Bash`, not `Bash(acp *)`.
- `acp launch` without `--cwd` records the current directory, so a queued ticket starts there even when another directory admits it.
- `acp config edit` and `acp roles edit` exit with a usage error when stdin is not a terminal, even with `EDITOR` set.
- In `acp help`, `pick` and `queue` are alias lines under their command and `tui` is listed under Frozen.

### Fixed
- A managed worker can no longer change ACP config, roles or the installation, which let it pick the command the next worker runs (ADR 0076).
- Claude workers have only `acp role`, `report`, `status`, `help` and `doctor` pre-approved, not every `acp` command.
- Write scopes are compared from each ticket's working directory: `/repo/src/**` and `src/**` now overlap, and the same relative path in two repositories or worktrees no longer does.
- `acp setup` no longer unlinks your symlinks, or removes files through them, when it removes files it no longer installs.
- `acp dashboard --ensure` and `acp setup -g` no longer signal a process that reused the dashboard's process id. A dashboard started by an older `acp` has to be stopped by hand once.
- The check for whether Linux allows a sleep block runs once per `acp` process.
- The researcher agent can write its note, inside its assigned write scope.
- Open web dashboard tabs no longer reload state every 5 seconds when no ticket is live.
- A failed quota read is retried after 1 minute, not 10.
- The five-hour and Sonnet meters on the web Usage page show the ceiling.
- The run map's time axis and Run timer stop when every step is done.
- Turning off a state filter that has no steps left keeps keyboard focus in the filter bar.

## [0.18.0] - 2026-12-21

### Added
- Live Claude quota: ACP reads `quota/claude-statusline.json` in the ACP home, a copy of the status line's `rate_limits` that your own status line script writes. While it is under 10 minutes old no `claude -p /usage` call is needed (ADR 0073).
- Claude's Sonnet weekly limit is shown in `acp quota` as `week (Sonnet)` and on the web Usage page when Claude reports it. It only holds Sonnet profiles.

### Changed
- Web console: the empty-run and error screens are now centred with a larger title.
- `acp dashboard` has no access token any more: open `http://127.0.0.1:6900/` directly, and a reload works. Old `?t=` links still load. Other users and processes on the machine can now read the dashboard API (ADR 0072).
- Web console: the state filters are toggle buttons, not tabs, so screen readers announce them correctly. Press the active filter again to show all steps.

### Fixed
- `acp state` and `acp doctor` say when sleep cannot be blocked, and `acp dashboard --ensure` no longer hangs on a port that never answers.
- With `keep_awake: yes`, Linux workers no longer die at a password prompt over SSH or on a headless machine: ACP blocks sleep only as far as the session is allowed to (sleep and idle, idle only, or not at all).
- The dashboard refuses `/api` requests that a browser marks as coming from another site.
- Web console: tickets with no dependencies were missing from every view, so a finished ledger could show "No ACP run is active." `acp state --json` and `acp status --json` now send `"deps": []`, not `null`.

## [0.17.0] - 2026-12-21

### Added
- Web console: Refresh button for quota on Usage; quota is read once a minute while the page is open. Logo and favicon. `npm --prefix web run dev` hot reload against a running dashboard (ADR 0070).
- `keep_awake` in `config.yml`: `acp setup -g` asks once whether to keep the computer awake while workers run. With `yes`, each worker runs under `caffeinate -i` (macOS) or `systemd-inhibit` (Linux). `acp doctor`, `acp state --json` (`power`), `acp launch` and the web console warn when on battery (ADR 0069).

### Fixed
- Claude quota no longer goes stale: ACP reads the `/usage` output directly, and the web page now triggers quota reads.
- Web console: Retry re-reads instead of reloading the page (a reload lost the token); errors show what `acp` said; empty and error panels are centred with padding on every page, including Pipeline; compact and comfortable density now change row height and text size.
- After `acp setup -g` or `acp update` the dashboard showed the old page: `--ensure` reused any running dashboard. The dashboard now records its build; `--ensure` and `setup -g` restart one from another build, and a port held by an old dashboard is named with the command to stop it (ADR 0067).
- `acp setup -g` replaces ACP's hooks in `settings.json` wherever they are, including a hook written with a full path or inside a group shared with your own commands, so the file keeps exactly one ACP entry per event and every other setting.
- Shell completion works in zsh (it failed with "command not found: compdef" when loaded before `compinit`) and now completes every command's flags, role names, ticket names and subcommands in bash, zsh and fish. Run `acp completion zsh` (or bash, fish) again to update the installed script.
- `acp update` refreshes the installed agents, skills and hooks by running the new binary's `acp setup -g` when you installed with it.

### Changed
- The GitHub release text is the CHANGELOG section of that version, with its date and the install and update commands, instead of a list of commit subjects.
- The web console follows the design pack layout, uses rem units and plain CSS over the tokens (no Tailwind), fits long runs on the run map and dims after 30 s without data (ADR 0067).
- The TUI tests are frozen: `make test` and CI skip `internal/tui` and the terminal dashboard PTY tests; `ACP_TUI_TESTS=1` runs them (ADR 0068).
- CI runs the web tests right after the web build and also when `testdata/web` changes; Dependabot watches `web/` with a 14-day cooldown.
- `web/dist` is no longer committed (ADR 0066). `make web` builds it, and `make build`, `make test`, `make cover`, `make setup`, CI and GoReleaser run it first. A checkout that did not build it still compiles and shows a "not built" page.

## [0.16.0] - 2026-12-20

### Changed
- The web console is rebuilt to the Graphite and Indigo design (ADR 0065): sidebar shell, an inbox of steps grouped by state, a Pipeline run map on a shared time axis, a Ledger, a Usage view, one inspector, a command palette (Ctrl K) and keyboard shortcuts, in dark and light. It is read-only: row actions show the `acp` command to copy. The 0.13.0 page and React Flow are removed.
- `acp state --json` adds `ceiling_pct` to quota rows, and `started_at` and `ended_at` to tickets.

## [0.15.0] - 2026-12-19

### Added
- `acp dashboard --ensure [--open] [--json]` prints the running dashboard's URL or starts the dashboard in the background first, so a button can open it without a terminal. The running dashboard records its URL in `<state>/dashboard.json` (0600) (ADR 0064).

## [0.14.1] - 2026-12-19

### Fixed
- `acp setup -g` no longer skips the Claude agent files when `claude` is on `PATH`. In 0.14.0 the step that leaves out the embedded Claude skill also left out `.claude/agents/acp-*.md`, so Claude got the plugin but none of the ACP agents. Only `.claude/skills/acp-driver` is left out now, and a test fails if anything else goes missing.

### Changed
- CI is two jobs instead of five and no longer runs on a push to `master` (the ruleset already requires an up-to-date branch); a nightly run adds the flake check, and caching stays the built-in caching of `setup-go` and `setup-node`. Only documentation paths skip the Go checks, a conflict marker check runs on every change, and `release.yml` starts on a `master` push only when `CHANGELOG.md` changes (ADR 0063).

## [0.14.0] - 2026-12-19

### Added
- For Claude, `acp setup -g` installs the `acp` plugin (the `acp-driver` skill) from the `krafterlabs` marketplace and stops writing its own copy of the skill when `claude` is on `PATH`; it falls back to the embedded skill if the install fails (ADR 0062).
- Cursor rules in `.cursor/rules/` (one always-on project rule and one per area, each pointing to `AGENTS.md` and the shared `.claude/rules/` file) and Claude rules for documentation and CI (`.claude/rules/docs.md`, `ci.md`).
- `acp setup -g` installs the Krafterlabs plugins from the `krafterlabs/skills` plugin marketplace through the `claude` command (`claude plugin marketplace add`, then `claude plugin install krafterlabs-core@krafterlabs`). It warns and exits 0 if `claude` is missing or offline, `--plan` shows the commands, `--no-marketplace` skips them and `--rollback` uninstalls the plugin (ADR 0060).

### Changed
- The dashboard is built with Vite in `web/` (React, TypeScript, Tailwind CSS, shadcn/ui and React Flow are set up, with tests); its build output `web/dist` is committed and embedded, and the server serves it under `/assets/` with a stricter Content-Security-Policy (no inline script). The page you see is still the 0.13.0 dashboard, moved to `web/index.html` with its script in `assets/legacy.js`; the React rebuild replaces it in a later release (ADR 0059). `make web` builds, `make web-check` fails on a stale build, and a `web` CI job runs both.

### Fixed
- CI no longer starts a `coverage` workflow that the organization's allowed-actions list rejected on every push (ADR 0061). The coverage floor is still enforced on every pull request, and `scripts/test-ci.sh` now fails if a workflow uses an action that is not allowed.
- Merge conflict markers that were committed in `AGENTS.md`, `docs/ADR.md` and `CHANGELOG.md`; a new archtest fails if one returns.

### Removed
- The Claude Code band (`acp-band`) is no longer embedded in `acp` or installed by `acp setup -g`. It moved to the `skills` repo (`claude plugin marketplace add krafterlabs/skills`, then `claude plugin install acp-band@skills`). The next `acp setup -g` removes the copy an older setup installed, unless you edited it. See ADR 0058.

## [0.13.0] - 2026-12-18

### Added
- `acp dashboard` serves a local web dashboard (default `http://127.0.0.1:6900`, set with `dashboard.port` or `--port`): agents on a lane board, queue, events, dependency graph, progress against quota and the effective settings, read-only in this version. It binds to loopback, needs a per-run token in the URL, checks Host and Origin, and runs `acp ... --json` for every read. The page is one embedded file (`web/index.html`, 21 KB) and the binary grows by about 0.5 MB, mostly the standard library HTTP server. Actions, queue control and the settings editor follow (ADR 0057).

## [0.12.0] - 2026-12-18

### Added
- `acp help --json` prints every command (name, group, description, usage, example) and the exit codes as JSON, so an agent can discover the CLI without parsing help text.
- `--json` on `acp report`, `acp close` and `acp rework`: prints the ticket, the action and the resulting state.
- `configs/example.yml` has a `grok` provider (generic adapter, runs `grok` headless with the brief file) and a `grok` profile; route a role to the `grok` profile to use it. Verified end to end with a docs ticket in a scratch ACP home.
- `acp setup --json`: prints the mode (plan, apply or rollback), the home and the changed paths.
- CI runs `govulncheck` as a pinned module tool (`go tool govulncheck`), so the check is reproducible and needs no `@latest` download.
- `acp stop --reason TEXT` drops live tickets the orchestrator owns and kills their recorded terminal. Pass ticket names, or `--all` for every live ticket that orchestrator owns (running, reported, blocked, uncertain).
- `acp watch` prints ticket state and activity changes one line at a time until every watched ticket is finished or waiting on its owner.
- Groundwork for per-agent cost (ADR 0055): `usage.ClaudeSession` reads one Claude session transcript (tokens by kind, model), and `usage.Cost` prices it. Nothing is shown yet.
- `profiles.<name>.weekly_ceiling_pct` holds new work for a model once its provider's weekly quota reaches it (default 70 on the Claude profiles; the provider ceiling stays 90). The route moves to the next model. Shown in `acp launch --preview` and as the queued reason.
- `providers.<name>.quota_source: grok` reads the plan's weekly usage from `grok usage --json` (shown in `acp quota`, used by the weekly ceiling), so Grok providers that run through the generic adapter have a weekly figure.
- With `--json` on the command line, failed `acp` commands print a machine-readable JSON error object on stderr after the usual text message.
- `acp watch` emits a `quota` event when a live ticket's provider weekly reading reaches its profile `weekly_ceiling_pct`, once per crossing.
- A top-level `pricing:` table in `config.yml` (model to input, output, cache write and cache read per million tokens) with `Ruleset.PriceFor`; no prices ship by default.
- `usage.GrokSession` reads one Grok session's token usage from `grok usage SESSION_ID --json`.

### Changed
- The example config has three bounded Grok providers: `grok-impl` (grok-4.7), `grok-write` (grok-4.6) and `grok-fast` (grok-4.5, read only), each with a session cap, a turn cap and a wall-clock timeout.
- The `acp-driver` skill covers blocking `launch --wait`, `help --json`, the `--json` flags and running Grok through a generic provider.
- `acp help` says plainly that `role` sets the session role (driver or orchestrator) and `roles` lists the agent roles you can launch.

### Fixed
- The example Grok providers set `quota_source: grok`, so `acp quota` and the weekly ceiling see Grok's weekly usage.
- `acp stop` runs a tick afterwards, so dependents of a stopped ticket go stale and queued work takes the freed slot.
- `acp watch` treats a stale ticket as settled, and with `--timeout` exits 3 only while a ticket is queued or reserved, otherwise 1.
- `acp rework` on a failed ticket no longer fails with "invalid state transition: failed -> stale"; it requeues the ticket.

## [0.11.1] - 2026-12-17

### Fixed
- The Claude Code band's `ACP TUI` button now tries a tmux window, the Claude Code terminal, then a new macOS Terminal window, and says which step failed instead of a bare message. The band runs `acp` with `~/.local/bin` on its `PATH`, so it works when Claude Code starts without it.

## [0.11.0] - 2026-12-17

### Added
- A band above the Claude Code prompt, installed by `acp setup -g` as the plugin `~/.claude/skills/acp-band`. It shows the running agents, the two providers nearest their quota ceiling and an `ACP TUI` button. On by default; `/acp-band on|off|fold` changes it. `acp setup -g --rollback` removes it.

## [0.10.0] - 2026-12-17

### Added
- `acp state --json` reports `running_agents`: the number of agents the dashboard shows as running (live sessions with no ticket, enrolled or found by the process scan). Tools that read the state, such as a status bar, can show the same count as the dashboard.

## [0.9.1] - 2026-12-17

### Fixed
- `acp status` sizes the name column to the longest name, so long ticket names no longer push the state, role and reason columns out of line.

## [0.9.0] - 2026-12-17

### Changed
- An agent's Status tab (Agents and Graph screens) now says what it was asked to do (the brief, first 1200 characters), what it reported, and how long a finished ticket took. The terminal is still read only once per selection.
- The Graph screen lays independent tickets out in columns that fill the width, so a whole orchestrator fits on one screen and its dependency chains are visible without scrolling. Boxes narrow to 34 columns only when a grid is drawn.
- Tickets are named, not numbered. New ticket IDs are UUIDv7 and stay internal: the dashboard, `acp status`, `graph` and the messages from `launch`, `close`, `report`, `rework` and `send` show the ticket's name. Every ticket command and `launch --after` accepts the name (or the full ID); `--json` still carries the ID. Names are lower-case slugs and are made unique (`parser`, `parser-2`); with no `--name` the role is used. Old `T…` tickets keep working.
- `acp role` with no argument says whether this terminal is enrolled and as what. `acp close` on an unknown ticket says `no ticket "x"`.
- A reported ticket (waiting for its owner to review and close it) shows as READY in its own color instead of WAIT. Dropped tickets are a calm gray.

## [0.8.0] - 2026-12-17

### Changed
- The dashboard Graph screen shows one orchestrator at a time instead of every ticket together. `[` and `]` switch between orchestrators; tickets with no orchestrator have their own entry.
- Boxes on the graph can be selected with the arrow keys. Enter opens the full details of any box (status, terminal output, dependencies and event log), including finished and dropped ones. `/` searches every orchestrator and jumps to the match.
- A running worker's box also says whether it is busy or idle.

### Fixed
- The usage limits are always on the line above the key hints, named `limits`. A provider with no reading yet says `no reading` instead of disappearing.

## [0.7.1] - 2026-12-17

### Added
- The dashboard shows when each usage window resets, for Claude, Codex and Antigravity.

### Fixed
- Tickets no longer sit in `WAIT` because you have Claude, Codex or Gemini windows open yourself. `max_sessions` now counts only the workers ACP launched, and a full provider says `waiting for a free slot (3/3 claude workers running)`.

## [0.7.0] - 2026-12-17

### Added
- ACP reads your 5 hour and weekly usage by itself and shows both in the dashboard and in `acp quota`, with reset times. Claude Code's comes from `~/.claude.json` (refreshed with `claude -p /usage` when it is old), Codex's from its session logs, and Antigravity's from `agy -p /quota` when the gemini provider is enabled. Nothing to set up.
- A provider's `quota_ceiling_pct` applies to whichever of the two windows is higher: a full 5 hour window holds new workers until it resets.

### Removed
- `acp quota record`. There is no manual quota input. Numbers recorded with it are ignored.

## [0.6.2] - 2026-12-16

### Changed
- Each box in the dashboard's Graph screen shows the role, app and model, and how the ticket went: how long it has been running, when it finished, why it was dropped, what it waits for, or that it needs your input.
- Workers are told how to avoid approval prompts: no reading environment variables to find their ticket, and one command per call.

### Fixed
- `acp launch --wait` kept waiting until its timeout when the worker was stopped at a permission prompt. It now returns with the worker's screen, says the ticket is waiting for input, and says how to resume the wait after you answer.
- `acp status TICKET` shows the worker's activity, and its screen when it is waiting for input.
- Claude's "allow external CLAUDE.md imports" dialog is recognized as waiting for input.

## [0.6.1] - 2026-12-16

### Changed
- The dashboard's Graph screen is a real graph: boxes left to right, from the agent to its tickets to what runs after them, with an arrow for every dependency. Scroll it with the arrow keys.
- Ticket IDs have their own column in the agent list, and agents are identified by process id. A ticket's owner is shown as the agent's name instead of a session id, ages read `9h ago`, and long values in the details wrap under their value.
- Ticket counts add up: Active, Done, Dropped and Failed sum to All. Running agents are counted separately.
- The status line no longer asks you to record a quota.

### Fixed
- The dashboard asked tmux for its session list twice on every refresh.

## [0.6.0] - 2026-12-16

### Changed
- The dashboard is redesigned around one full-width list of agents. Four screens are named at the top: Agents, Graph, Setup and Config (`1` to `4` or Tab). Details open with Enter and close with Esc ([ADR 0046](docs/ADR.md#0046-the-dashboard-is-one-list-with-named-screens)).
- Status filters are on screen: Active, Done, Dropped, Failed, All, switched with the left and right arrows.
- Each row shows the app (Claude Code, Codex, Gemini, ...), role, model and age.
- The Graph screen draws each ticket under the ticket it waits for.
- The Output tab of a finished worker shows its report instead of `terminal: target gone`.
- Quota without a recorded reading is one line instead of a column of `Unknown`.

### Added
- Agents running on the machine without an ACP role appear in the list, with their folder.
- Press `R` on a running agent to make it an orchestrator or a driver, or to remove its role. Managed workers are refused.
- Sub-agents appear under the agent or ticket that started them.
- A Setup screen shows, per app, whether the CLI is found and whether ACP's roles, skills and hooks are installed.

## [0.5.3] - 2026-12-16

### Changed
- The dashboard's Agents pane shows only active tickets. Press `a` to show finished ones (closed, failed, dropped); filtering still searches all of them, and the Health pane still counts them.

## [0.5.2] - 2026-12-16

### Fixed
- The dashboard filter did not match the state word on screen: filtering for `DONE`, `WAIT` or `HOLD` hid every ticket, because only the stored state name (`closed`, `queued`, `blocked`, ...) was searched. Both match now.

## [0.5.1] - 2026-12-16

Everything merged since 0.5.0 (#6, #7): the agents tree and Claude worker fixes, one `~/.acp` folder, completion install, and review fixes to `acp send` and the release workflow.

**Upgrade notes:** close open tickets before upgrading, or the move to `~/.acp` waits until they are closed. `ACP_HOME` is now flat (`$ACP_HOME/config.yml`); an existing split `ACP_HOME` must be moved by hand.

### Added
- The dashboard's Agents pane is a tree: every enrolled session, orchestrators included, shows as `live`, `ended` or `unknown` with the tickets it owns nested under it; finished tickets stay visible ([ADR 0042](docs/ADR.md#0042-the-agents-pane-is-a-tree-of-sessions-and-tickets)).
- `acp completion zsh|bash|fish` installs the completion when run on a terminal; piped or with `--print` it prints the script as before. `uninstall.sh` removes it ([ADR 0045](docs/ADR.md#0045-acp-completion-installs-when-run-on-a-terminal)).

### Changed
- Everything ACP owns (config, roles, ledger, briefs, setup state, caches) lives in `~/.acp`. The first data-changing command after upgrading copies the old data, verifies it and renames it into place; hooks and read-only commands never start the move, it refuses while any ticket is open, and the old folders are never modified ([ADR 0044](docs/ADR.md#0044-everything-acp-owns-lives-in-acp)).
- Read-only Claude workers launch in `default` mode with Edit, Write and NotebookEdit removed instead of plan mode, which blocked `acp report`. Tools the operator's own Claude settings allow run for them without a prompt ([ADR 0043](docs/ADR.md#0043-claude-workers-can-read-their-brief-and-report)).

### Fixed
- Every Claude worker stopped on a permission prompt to read its own brief; it now gets one allow rule for that file (ADR 0043). A state path containing whitespace still prompts.
- Dropped tickets showed as `STALE` in the dashboard and `acp status`; they show `DROP`.
- `acp send`: a send that failed before the text reached the pane left the worker shown as `working`, so its later messages never went out; it is now set back to `idle`. A failed paste no longer leaves the message text in a tmux buffer.
- A manual run of the release workflow on a branch other than `master` could tag and publish unmerged code; it now releases nothing.

## [0.5.0] - 2026-12-16

Everything merged since 0.4.0: the 0.5 review fixes, agent activity and `acp launch --wait`, `acp send`, the coverage floor and the CI changes.

### Added
- `acp send [--json] TICKET MESSAGE`: the owning orchestrator queues one line for a running worker; it is delivered at the worker's next idle turn reported by its hooks (on the next `acp send`, `acp tick` or `acp launch --wait` pass), one message per turn, never retried ([ADR 0040](docs/ADR.md#0040-acp-send-delivers-at-an-idle-turn)).
- Agent activity state for live tickets (`working`, `idle`, `waiting_input`, `unknown`) in `acp state` (human and `--json`, field `activity`) and the dashboard. Claude workers report it through new `UserPromptSubmit`, `Stop` and `PermissionRequest` hooks (`acp hook claude turn-start|turn-end|needs-input`), attributed by process evidence; without a hook reading ACP reads the pane and may report `waiting_input`, labelled a heuristic. Other providers show `unknown`. Run `acp setup -g` again to install the hooks ([ADR 0036](docs/ADR.md#0036-agent-activity-state-and-blocking-launch)).
- `acp launch --wait [--timeout D]` blocks until the ticket is reported or ends and prints the report (exit 0, 1, or 3 when still queued).

### Fixed
- A worker that enrolled before its launch was recorded got its own session ID, so `acp report` was refused for its ticket (the cause of the intermittent `TestFullFlowWithGenericProvider` failure). It now gets `run-<ticket>`.
- `acp tick` or `acp launch` running beside another launch could mark the new worker Blocked ("terminal lost"). Reconcile now judges only tickets that were Running before its terminal inventory.
- A state path containing `?`, `#` or `%` opened a different SQLite file; the DSN is built with `net/url`.
- `acp update` followed redirects from https to plain http; it now refuses them.
- The dashboard read the clock inside `View`; action error notices were shown without sanitizing.
- A relative `XDG_CONFIG_HOME` or `XDG_STATE_HOME` was used relative to the current directory; it is ignored now, and a relative `ACP_HOME` is made absolute.
- `install.sh` printed `(vX, pinnedvX)` for a pinned version.

### Changed
- A merge to `master` that adds a new version section to `CHANGELOG.md` now tags and publishes that release automatically; no manual tag is needed ([ADR 0041](docs/ADR.md#0041-a-merge-with-a-new-changelog-version-cuts-the-release)).
- Ledger migration 7 adds a `messages` table. Text sent to a tmux pane now travels on stdin as a bracketed paste instead of in tmux argv.
- CI fails when statement coverage drops below 77% (the target in `codecov.yml`) and a separate workflow uploads coverage to Codecov after each merge to `master`; the README shows CI and coverage badges ([ADR 0039](docs/ADR.md#0039-coverage-floor-and-codecov)).
- Tests run faster: the dashboard tests no longer wait on the cursor blink timer, and the end-to-end tests build the binary once. Two end-to-end tests that duplicated in-process tests were removed.
- Pull-request CI skips drafts and runs the three-pass `cmd/acp` race check only after merge; CI bookkeeping jobs run on the 1-core `ubuntu-slim` runner at a third of the per-minute price ([ADR 0038](docs/ADR.md#0038-lean-pull-request-ci)).
- All test data moved to the root `testdata/`, at the path of the package that uses it; `internal/archtest` rejects a `testdata` folder anywhere else ([ADR 0037](docs/ADR.md#0037-test-data-lives-in-the-root-testdata-folder)).
- Ledger migration 6 adds an `activity` table; older ledgers upgrade on open.
- Ledger migration 5 adds indexes on `events(ticket, ts)` and `deps(on_id)`.
- Config, installer and update writes go through one atomic write that fsyncs the file and its directory; install state directories are 0700.
- `install.sh` and `uninstall.sh` run from a `main` function, so a truncated download runs nothing (`scripts/test-truncation.sh`).
- CI checks out without persisted credentials, runs the `cmd-race` and `setup-dry-run` stages, and pins GoReleaser to v2.20.6; the release job does not restore the Go cache. `scripts/apply-settings.sh` also enables secret scanning and push protection.
- `internal/archtest` now has every check AGENTS.md names; `buildinfo`, `graph`, `update` and `usage` follow the foundation layout ([ADR 0035](docs/ADR.md#0035-convention-tests-scope-and-the-05-review-fixes)).

## [0.4.0] - 2026-12-16

### Added
- `acp config` (`show`, `path`, `validate`, `init`, `set`, `edit`) and `acp roles` (`list`, `path`, `add`, `edit`) with strict validation before atomic `0600` writes.
- `acp graph` (`text`, `--layers`, `--mermaid`, `--dot`, `--json`) and TUI Graph (`g`) and Config (`c`) views.
- `acp version --json` backed by `internal/buildinfo`, host CLI version probes in `provider` / `acp doctor`, and `acp_version` stamps in installed host files and `manifest.json`.
- Opt-in local usage collector (`internal/usage`, `usage.enabled`) for Claude and Gemini transcripts shown in the dashboard Config view (it does not feed quota severity).
- `acp update` (`--check`, `--force`, `--json`) with SHA-256 verification and `.acp.prev` backup (the last `--check` is cached for `acp doctor`).
- Human output mode for `acp state` and shell completions (`acp completion bash|zsh|fish`).
- TUI Agents summary line, `[##---]` stage meter with state word kept, snapshot-based ticket elapsed/started/updated times, and `?` help color legend.
- Embedded `internal/install/assets/hooks.json` for host hook definitions and optional `version`/`tags` metadata on role frontmatter.
- Real-binary scratch-home install/rollback/uninstall verification in `scripts/test-uninstall.sh`.

### Changed
- Repository and installer URLs moved to `krafterlabs/agent-control-plane`.
- `acp quota` defaults to `status` (including `--json`), displays all flags on `acp quota -h`, and separates `record` and `status` flag sets.
- `configs/default.yml` + `configs/embed.go` (`package configs`) replace `internal/config/default.yaml`, with `internal/constants`, `internal/types`, and `internal/utils` foundation packages added.
- `parse()` stops flag reordering at `--` and accepts negative numeric positionals; `tui`, `doctor`, `tick`, `state`, `setup`, `version`, `graph`, `completion`, and `update` reject extra positional arguments; `acp role orchestrator` reports `rework`.

### Fixed
- `acp graph` strips terminal escapes from ticket text; DOT labels are escaped once.
- `acp config set` reaches keys with dots through `::` (`models::gpt-5.1`); `acp config show --effective` prints real config keys.
- The dashboard recomputes usage at most once a minute; the collector counts lines inside the 24 hour window and each Claude message once.
- Pre-release versions order before their release in `acp update`; `acp roles edit` rejects a bad name before opening the editor.
- `uninstall.sh` falls back to `ACP_SETUP_LIVE=1` (or `--home "$ACP_INSTALL_HOME"`) when rolling back older `< 0.3.0` binaries that do not support `setup -g`.

## [0.3.0] - 2026-12-15

### Added
- `uninstall.sh`: removes hooks, agents, skills and the binary (`--yes`, `--dry-run`, `--purge`); also a release asset.
- Dashboard: provider, model, effort and state word on every Agents row and in the detail pane.
- `acp setup` installs agents, the driver skill and subagent hooks for Claude, Gemini, Cursor and Codex (Gemini has no hooks); roles are Markdown files, and your own go in `~/.config/acp/roles/`.
- `install.sh` at the repository root; it installs the latest release by default, downloads the archive and checksums in parallel, shows a progress bar on a terminal, prints each step, and ends with the exact next steps (`acp doctor`, `acp setup -g`).

### Changed
- CLI help is grouped and consistent: `acp -h`, `acp help COMMAND` and `acp COMMAND -h` print a description, usage, flags with defaults and an example to stdout with exit 0 (`tick -h`, `quota -h` and `launch -h` were broken).
- Contributing: `make hooks` (pre-commit and pre-push), `make verify` (named stages with timings; `make ci` is an alias), `make ship` and `make cover`. README is a short entry point; the CLI reference moved to `docs/HLD.md`.
- Repository setup scripts: `scripts/apply-ruleset.sh` (squash only, one bot approval, `ci-ok`) and `scripts/apply-settings.sh`.
- `acp setup -g` installs for every supported host in one command; `ACP_SETUP_LIVE` is gone and `make setup` just runs it. Without `-g` or `--home`, `--apply` refuses.
- Releases are tag-driven: pushing a tag `v*` builds with GoReleaser (linux and darwin, amd64 and arm64) and publishes the release with provenance attestations. The `VERSION` file is gone.
- CI is one Linux job plus a change filter and the `ci-ok` gate (tests and builds skip docs-only changes, and a bot approves after `ci-ok` passes), using community actions pinned to major versions; macOS binaries are cross-compiled.
- Docs are reduced to `docs/ADR.md`, `docs/HLD.md` and `docs/TODO.md`; operator facts moved into the README, and the config example is `configs/example.yml`.

### Fixed
- `acp setup -g --rollback` is a no-op at generation 0 and no longer refuses after `install.sh` replaced the binary.
- The default `review` profile is Claude Opus, medium, read-only, so reviewer and explorer launch on a default machine.
- Dashboard arrow keys walk the Agents pane and then the Queue pane, including in filter mode.

### Removed
- act and `make ci-local`, the `VERSION` file and the custom release scripts.

## [0.2.0]

Go only: Python is removed, and the remaining product gaps are closed.

### Added
- `acp setup` now installs agents for Cursor and Codex as well as Claude and Gemini, subagent hooks for Cursor and Codex (merged without touching other hooks), and one shared `.agents/skills` copy of the driver skill for Gemini, Cursor and Codex.
- Roles are Markdown files (`assets/roles/`); add your own in `~/.config/acp/roles/` with no rebuild. `acp doctor` checks them.
- `acp hook` accepts Cursor (`conversation_id`, `subagent_id`) and Codex payloads.
- Foreign capacity: live provider processes ACP did not launch count against each provider's `max_sessions`.
- Retention: `retention_days` (default 90, 0 keeps everything); `acp tick` deletes old closed tickets with their events and briefs.
- `scripts/no-python.sh` fails CI if Python files, shebangs or invocations appear; releases build with GoReleaser (`.goreleaser.yaml`).
- MIT `LICENSE` and `.github/CODEOWNERS`.
- CI runs only when code or workflow files change; releases started only when `VERSION`, `CHANGELOG.md` or build tooling changed (replaced in 0.3.0 by tag-driven releases).
- CI: `make ci` runs the Linux job locally; CI is Linux-only and macOS builds are cross-compiled (`make lint` vets darwin amd64 and arm64, GoReleaser builds the archives, `verify-dist.sh` checks the Mach-O format); `changes` uses plain `git diff` instead of a third-party action; goreleaser is pinned; `actionlint` runs in CI.
- Release: no second CI run; the plan job fails early on a missing changelog section or a HEAD off master; the release is created as a draft and published after all assets upload; only the highest stable version is marked Latest; notes came from this file (replaced in 0.3.0 by GoReleaser notes); provenance covers `checksums.txt` and `install.sh`; `scripts/smoke-install.sh` is shared by CI and release.

### Changed
- Installed hooks call `$HOME/.local/bin/acp`, so a minimal hook `PATH` is fine. Upgrading replaces old bare-`acp` hooks with one entry per event.
- tmux is found in `/opt/homebrew/bin`, `/usr/local/bin` and `/usr/bin` when it is not on `PATH`.
- CI: two jobs (Linux, macOS) plus a gate, with Go cross-compiling all four targets; release adds one macOS verify job.

### Fixed
- A worker whose pane died or could not be verified could enroll as orchestrator; enrollment now fails closed.
- `Rework` required an owner only in some paths; it now matches `Close`.
- `settings.json` mode is preserved; tmux text starting with `-` is sent literally; a split pane is no longer a second worker.

### Removed
- Python and Textual, including `--ignore-legacy`, the legacy-install guard, the baseline document and Python-era docs ([ADR 0022](docs/ADR.md#0022-go-only)).

## [0.1.0]

First release of the Go port.

### Added
- Scheduler: submit, preview, admission, reconcile, close and rework, with write-scope leases, capacity limits, priority inheritance and dependency joins.
- SQLite ledger (WAL, mode 0600), process-evidence session identity, role enforcement and quota records.
- Providers: Claude, Gemini and generic adapters with canary checks of required CLI flags.
- Terminals: tmux (isolated socket) and an in-memory fake. Brief text travels in a private 0600 file, never in argv or the environment.
- Bubble Tea dashboard (`acp tui`) with agents, queue and health panes, detail tabs, color themes and `NO_COLOR` support.
- Installer (`acp setup`) with plan, apply and rollback by generation; hooks and skills for Claude and Gemini.
- Commands: `role`, `launch`, `status`, `report`, `close`, `rework`, `quota`, `tui`, `doctor`, `tick`, `setup`, `state --json`, `version`.
- `install.sh` moved to the repository root: `curl -fsSL https://raw.githubusercontent.com/0xStackRover/agent-control-plane/master/install.sh | sh` installs the latest release and prints the version (`ACP_VERSION` pins it).
- Release archives for Linux and macOS on amd64 and arm64, `checksums.txt`, build provenance attestations and `install.sh`.

### Known limits
- Sessions ACP did not launch are not counted against capacity.
- Gemini CLI flags are provisional (no Gemini CLI was available to verify them).
- The macOS amd64 binary is cross-compiled and format-checked only.
