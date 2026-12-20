# Agent brief: ACP Console

You are building a UI from a finished design spec. Do not redesign it. Read in this order, then build.

## Read first
1. `DESIGN.md`: intent, tokens in YAML front matter, component rules, do's and don'ts.
2. `DESIGN-SYSTEM.md`: how the system is structured like a Figma file: variable collections, state mapping, provider glyphs, styles, grids, naming, components with variants and auto-layout, patterns, screens.
3. `tokens.json`: the exact values (W3C DTCG). This is the single source of truth for colour, type, space, radius, shadow and motion, in light and dark.
4. `UX-SPEC.md`: who uses it, flows, the inspector, states, layout and reflow, motion, accessibility, build options, open questions.
5. `preview.html`: open it locally to see the intended result. It is the reference for look and feel, not code to copy.

## Rules
- Use tokens, never raw values. If a value you need does not exist, propose a token; do not invent a colour.
- Implement every state in UX-SPEC.md (loading, empty, calm, disconnected, stale, partial, error, threshold) before polishing visuals.
- If ACP cannot take commands, keep the buttons but show the equivalent `acp` command to copy, and drop Undo.
- Support light and dark and `prefers-reduced-motion`.
- Keep it offline-capable: the page is served from `127.0.0.1` and loads nothing remote: no fonts, scripts, analytics or CDN assets.
- Choose libraries from UX-SPEC.md "Build notes" or a lighter equivalent; record any deviation and why.
- Show only data ACP really provides. Where a field in the inspector has no source, omit it and list it in your report; do not fake values.

## Locked decisions (do not change without asking)
- Inbox first: one grouped, filterable, sortable list of steps; rows carry their action. There is no separate "attention" list or "live agents" list repeating the same items.
- Dark first (Graphite and Indigo), light with full parity; the user's choice is remembered.
- State is always glyph plus word plus colour; providers are told apart by glyph and name, never by their own colour.
- One indigo accent for activity and focus; warning means a human is needed or a limit is near; danger means blocked or failed.
- Sidebar shell: full, rail and drawer, collapsible, remembered; content is a scrolling inset card so the header never moves.
- Four views: Inbox, Pipeline, Ledger, Usage; one inspector, one selection at a time.
- Actions really act and offer Undo through a toast; Pause and Close ask for confirmation first.
- `Cmd+K` / `Ctrl+K` opens the command palette from anywhere; every palette item shows its shortcut; `?` lists them.
- Pipeline is ONE run map: a shared time axis, one row per step, cards at their start time, dependency arrows, pan and zoom with a minimap. No Graph/Timeline split and no grouping by stage or provider. It always shows the whole run (fits on open and on every layout change) until the user pans or zooms, with curved dependency arrows and a legend under it.
- Lists never re-sort under the pointer.
- Tabular numerals for all changing numbers; mono face only for ids and times.

## Definition of done
- Matches `preview.html` at 700, 1100 and 1440 px in both themes, with no horizontal page scroll in any view.
- Contrast pairs in `tokens.json` still pass after your build (re-compute if you touch colours).
- Keyboard-only run through Glance, Unblock, Investigate and Narrow down works with a visible focus ring.
- Works with no network access and with ACP stopped (Disconnected state).
- Report what differs from the spec and why, and which inspector fields had no data source.
