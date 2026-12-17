# acp-band

A one-row band above the Claude Code prompt for the ACP control plane.

Left: running agents, counted as top-level `claude` processes from `ps` (a `claude` whose parent is another `claude` is not counted). If `ps` fails it falls back to `acp state --json` (running_agents, else running tickets plus native subagents).
Middle: the two providers closest to their `quota_ceiling_pct` (`acp quota status --json`), marked with △ near and ▲ at the ceiling; dimmed with `~` when the data is over a minute old.
Right: an `ACP TUI` button (runs `acp tui` with the terminal handed over; also `/acp`). `/acp-band fold` collapses it to a chip.

Enabled by default. Turn it off in the plugin config (`enabled`) or with `/acp-band on|off|fold`, which is remembered across sessions and wins over the config. Off makes no `acp` calls.
Data is polled every 5 seconds and cached; a failed or slow (over 1.5s) call keeps the last values.
Update with `./install.sh [BASE_DIR]`: it compares versions and copies code only, leaving your options alone.
