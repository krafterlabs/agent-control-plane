# UX spec: ACP Console

Surface: dashboard (glance first, then drill-down). Platforms: desktop browser served from `127.0.0.1:6900`; usable from 700 to 1920 wide. Feel: calm, dense-precise. Density: compact (13px labels, 32px rows) with a `Density` switch to comfortable.

## Usage scene
One developer runs several coding agents (claude, grok, gemini, codex) on their own machine through ACP, each on a step of a pipeline: plan, fix, review, merge. The console sits on a second screen or a browser tab beside the terminal and is glanced at between other work. Sessions are long and interrupted. Peak need: "is anything waiting on me, and is the run healthy?" within five seconds. After that: "what is this agent doing and what context does it have?"

## Top jobs
1. Know whether any agent needs me (the sidebar badge, the header sentence, the top group of the inbox).
2. Act on it in place: answer a question, resume a paused step, close or re-run a blocked one, pause a runaway.
3. See how the run is going: which steps are live, how long they took, what is queued next.
4. Understand one agent: its ticket, brief, last actions and context use (the inspector).
5. Stay inside quota and budget: weekly use against my ceiling, cost today.

## Flows
1. **Glance**: open, read the header sentence and the badge, leave. No interaction required.
2. **Unblock**: click a row's primary action (Answer, Resume, Run again). The row changes state in place, a toast offers Undo for 6 seconds. Answer opens the inspector with the field focused.
3. **Investigate**: click a row, node or table row. The inspector opens (docked or sheet) with Properties, the Needs you box and Activity; `Esc` closes it and returns focus.
4. **Narrow down**: tabs by state, Provider menu, Sort and direction, Group, step-id search. One state is shared by Inbox, Pipeline and Ledger; Clear resets it. Clicking a provider in the sidebar sets the same filter.
5. **Trace the run**: Pipeline, one map. Cards sit on a shared time axis, so when each step ran, how long, what it cost and who waited on whom are all visible together. Pan by dragging, zoom with `Ctrl` or `Cmd` plus scroll or the buttons, jump with the minimap, hover to trace dependencies, click for detail.
6. **Review afterwards**: Ledger lists every step with role, provider, state, start, end, took, waited and cost, sortable by column; "What happened" is the event timeline.
7. **Command**: `Cmd+K` (`Ctrl+K`), or `/`, opens the palette: Recent steps, Actions, Go to. Type a step id, a view, or an action such as "pause fix-ui"; Enter runs it. `?` lists every shortcut.
8. **Confirm**: Pause and Close ask first ("Pause fix-api? It has run for 18 min and used 44% of its context..."). Resume, Run again and Answer do not, because they are easy to undo.

## Screens and layout
- **Shell:** sidebar (full, rail or drawer) on the frame; content is an inset card; header has the page title, a one-sentence status and the jump palette. Layout choices: app shell with collapsible sidebar, master-detail through the inspector, a three-tile summary strip, a grouped inbox list, a staged canvas for the pipeline.
- **Inbox:** alert if a provider is past its ceiling, summary strip (Weekly quota wide, Cost today, Queue), sub-bar (tabs, Provider, Sort, Group, search, Clear), grouped list (Needs you, Blocked, Running, Queued, Paused, Done folded).
- **Pipeline (run map):** summary bar (run elapsed, cost so far, start, counts by state), then one pan-and-zoom canvas: a fixed time ruler, a dashed "now" line, a card per step at its start time on its own row, dependency arrows, a minimap and zoom controls. No grouping by phase. Hover traces upstream and downstream; click opens the inspector; it always shows the whole run: it refits on every layout change until the user pans or zooms, and the Fit button returns to that mode; dependency arrows are curved; a legend under the map covers states, providers, card anatomy and lines.
- **Ledger:** sortable table plus the event timeline, same filters.
- **Usage:** Weekly quota with the ceiling mark, Cost today per provider, Queue with what each waits for.
- **Laptop (900 to 1199):** icon rail with tooltips; inspector docks from 1100.
- **Narrow (<900):** drawer sidebar behind a menu button; inspector is a floating sheet; rows drop secondary columns.
- Gutter `space.4`; tile padding `space.4`; radius `radius.lg`.

## The inspector (context)
Opens for one step at a time. Sections, in order:
| Section | Shows |
|---|---|
| Context | step id, provider and model, role, ticket (`ACP_TICKET`), brief file link, working directory, parent and child steps, context window used (percent), started, waiting on |
| Activity | latest actions as a list with times (read, edited, ran tests), current command, last message from the agent |
| Output | the report when done, the question when Needs you (with an answer field), the failure cause when Blocked (with Close as failed / Run again), diff or file list when the agent changed files |
Fields the data source cannot supply are left out, not shown empty.

## States
| State | Behaviour |
|---|---|
| Loading | Skeleton blocks the size of final content; no spinners |
| Empty (no run) | Inbox explains: "No ACP run is active. Start one with `acp` and it will appear here." with the command copyable |
| Calm | The header sentence says "Nothing needs you", the badge disappears and the Needs you group shows its empty text |
| Disconnected | A banner in the header: "Lost connection to ACP at 12:52. Retrying." Data stays on screen, greyed, labelled stale; actions are disabled with the reason |
| Stale | Tile footer "Updated 4 min ago" in `warning` with a glyph after 30 s without data while connected |
| Partial | A failing panel shows its own error and Retry; other panels stay live |
| Error | Plain-language cause plus the action; never a blank page |
| Threshold | Quota: Near ceiling at 10 points under the ceiling (warning, glyph, word); Past ceiling at or above it (warning plus "New claude work waits"). Step runtime: no threshold unless the user sets one |

## Interaction and motion
Hover and press 80ms. The sidebar animates between explicit widths; menus 140ms; the inspector 220ms. Running dots pulse every 2s. Lists update in place and never re-sort while the pointer is inside them.

**Shortcuts** (shown next to the matching palette item, and in the `?` dialog): `Cmd+K` or `Ctrl+K` or `/` palette; `?` shortcut list; `[` sidebar; `t` theme; `g` then `i`, `p`, `l`, `u` for Inbox, Pipeline, Ledger, Usage; `j` and `k` move selection; `Enter` opens the inspector; `Esc` closes the top layer (dialog, menu, drawer, inspector). `Cmd+K` is the only shortcut that works while typing in a field. Reduced motion: no slides or pulses.

Browser notifications and a tab-title count ("(2) ACP") are on by default for Needs you and Blocked, off for everything else.

## Accessibility
Contrast declared in `tokens.json` (text 4.5:1, UI 3:1) in both themes. State is never by colour alone: glyph, word and colour together; providers by glyph and name. Visible 2px focus ring. Panels are regions with headings; the status sentence is a polite live region; new attention items are announced once. The canvas has a keyboard mode (arrow keys move between nodes along edges) and a table equivalent (Steps and Ledger). Touch targets 44px on touch layouts. Layout holds at 200% text size.

## Content and voice
Sentences that state the finding and the next move ("Its terminal vanished at 12:31. Close it as failed or run it again."). Step ids in mono, times in 24-hour local time, durations as "8 min", costs with currency, quota as "76% of weekly, ceiling 70%". No jargon in empty or error states.

## Build notes
Options, not mandates. Check current versions and licences at build time.
- Framework: any; the spec is framework-agnostic. Light option: one server-rendered HTML page plus vanilla JS, served by the ACP process, since it only talks to `127.0.0.1`.
- Live data: server-sent events with a 5 s polling fallback; keep the last good payload for the Disconnected state.
- Tokens to CSS: Style Dictionary, or a small script emitting CSS custom properties named `--color-bg-base`, `--space-4`, etc.

- **Component stack (recommended if the app is React):** Vite + React + TypeScript; shadcn/ui on Radix primitives for Sidebar, Dialog, AlertDialog, DropdownMenu, Tabs and Tooltip; `cmdk` (the shadcn Command component) for the palette, bound to `Cmd+K`/`Ctrl+K`; TanStack Table for the Ledger (sorting, filtering, column state); Lucide for icons. Light option: server-rendered HTML with vanilla JS, as `preview.html` does.
- **Run map (what the preview uses):** [Cytoscape.js](https://js.cytoscape.org/) (MIT, no framework dependency, canvas rendering, maintained, Mocha test suite) for graph model, edges, viewport and hit-testing, wrapped in a small module (`acp-runmap`, source beside the pack) built with Vite library mode into one classic script. Cards are plain HTML positioned from the same viewport so the host's tokens style them; layout is a pure, unit-tested function (time to x, one row per step). It works from `file://`, a script tag, or inside React, Vue or Svelte. Cytoscape's canvas renderer slows past a few thousand edges; for much larger runs switch to its WebGL renderer preview or fold steps into groups. **Alternative:** React Flow (`@xyflow/react`) with ELK or dagre if the app is React-only and nodes need heavy editing; it has no layout of its own, so the time-axis placement above would be reused.
- **Conventions:** tokens are the only source of colour, space, radius and type (Style Dictionary or a small script emits `--color-bg-base`-style CSS variables); components bind to semantic tokens, never primitives; state is always icon, word and colour; one filter, sort and group state shared by every view; every destructive or hard-to-undo action asks first, every other action offers Undo; every palette item shows its shortcut; nothing hides content under a fixed width, so layout comes from container queries and `clamp()`; check at 700, 1100 and 1440 px in both themes before showing.
- Charts: none needed in v1 besides the quota meter and sparkline-free lists; add inline SVG sparklines later for cost per hour.
- Icons: inline SVG sprite for the state glyphs; no icon font.
- Fonts: system stack, no web fonts; works fully offline.
- Checks: axe-core, a keyboard pass, Playwright screenshots of `preview.html` at 700, 1100 and 1440 in light and dark.

## Open questions
- Which context fields does ACP actually expose per agent (context window use, working directory, last action)? The inspector lists what we want; the data owner confirms what exists.
- Is the 70% ceiling per provider or global, and is "Near" at 10 points under it right?
- Can the dashboard send actions (Answer, Resume, Close, Run again, Pause) to ACP? The design assumes yes (the buttons act, with Undo). If v1 is read-only, rows show the equivalent `acp` command to copy instead, and Undo goes away.
- Should Pipeline node positions persist across runs or per run?
