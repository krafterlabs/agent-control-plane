---
version: alpha
name: ACP Console
description: Dark-first, calm, dense inbox console for one developer supervising several coding agents on their own machine.
colors:
  primary: "#4A55D0"
  bg-base: "#F6F7F9"
  bg-raised: "#FFFFFF"
  text-primary: "#15171C"
  text-muted: "#596072"
  border-subtle: "#DEE1E8"
  accent-base: "#4A55D0"
  accent-on: "#FFFFFF"
  focus-ring: "#4A55D0"
  success: "#1B7F46"
  warning: "#95650F"
  danger: "#C0392F"
typography:
  status:
    fontFamily: system-ui
    fontSize: 24px
    fontWeight: 600
    lineHeight: 1.2
  heading:
    fontFamily: system-ui
    fontSize: 18px
    fontWeight: 600
    lineHeight: 1.2
  body-md:
    fontFamily: system-ui
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.5
  label-md:
    fontFamily: system-ui
    fontSize: 13px
    fontWeight: 500
    lineHeight: 1.2
  mono-sm:
    fontFamily: ui-monospace
    fontSize: 12px
    fontWeight: 400
    lineHeight: 1.5
rounded:
  sm: 4px
  md: 8px
  lg: 12px
  pill: 999px
  xl: 16px
spacing:
  xs: 4px
  sm: 8px
  md: 16px
  lg: 24px
  xl: 32px
motion:
  fast:
    duration: 140ms
    timingFunction: "cubic-bezier(0.2, 0, 0, 1)"
  base:
    duration: 220ms
    timingFunction: "cubic-bezier(0.2, 0, 0, 1)"
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.accent-on}"
    typography: "{typography.label-md}"
    rounded: "{rounded.md}"
    padding: 12px
  strip-tile:
    backgroundColor: "{colors.bg-raised}"
    textColor: "{colors.text-primary}"
    typography: "{typography.status}"
    rounded: "{rounded.lg}"
    padding: 16px
  inbox-row:
    backgroundColor: "{colors.bg-raised}"
    textColor: "{colors.text-primary}"
    typography: "{typography.body-md}"
    rounded: "{rounded.md}"
    padding: 12px
  group-header:
    backgroundColor: "{colors.bg-base}"
    textColor: "{colors.text-muted}"
    typography: "{typography.label-md}"
    rounded: "{rounded.md}"
    padding: 8px
  chip-status:
    backgroundColor: "{colors.bg-raised}"
    textColor: "{colors.text-muted}"
    typography: "{typography.mono-sm}"
    rounded: "{rounded.pill}"
    padding: 4px
  quota-meter:
    backgroundColor: "{colors.bg-raised}"
    textColor: "{colors.text-primary}"
    typography: "{typography.label-md}"
    rounded: "{rounded.sm}"
    padding: 8px
  step-node:
    backgroundColor: "{colors.bg-raised}"
    textColor: "{colors.text-primary}"
    typography: "{typography.label-md}"
    rounded: "{rounded.md}"
    padding: 8px
  sidebar:
    backgroundColor: "{colors.bg-base}"
    textColor: "{colors.text-muted}"
    typography: "{typography.label-md}"
    rounded: "{rounded.md}"
    padding: 12px
  menu:
    backgroundColor: "{colors.bg-raised}"
    textColor: "{colors.text-primary}"
    typography: "{typography.label-md}"
    rounded: "{rounded.lg}"
    padding: 4px
  filter-bar:
    backgroundColor: "{colors.bg-raised}"
    textColor: "{colors.text-primary}"
    typography: "{typography.label-md}"
    rounded: "{rounded.lg}"
    padding: 12px
  inspector:
    backgroundColor: "{colors.bg-raised}"
    textColor: "{colors.text-primary}"
    typography: "{typography.body-md}"
    rounded: "{rounded.lg}"
    padding: 16px
  toast:
    backgroundColor: "{colors.bg-raised}"
    textColor: "{colors.text-primary}"
    typography: "{typography.label-md}"
    rounded: "{rounded.lg}"
    padding: 12px
  command-palette:
    backgroundColor: "{colors.bg-raised}"
    textColor: "{colors.text-primary}"
    typography: "{typography.body-md}"
    rounded: "{rounded.xl}"
    padding: 16px
  dialog:
    backgroundColor: "{colors.bg-raised}"
    textColor: "{colors.text-primary}"
    typography: "{typography.body-md}"
    rounded: "{rounded.xl}"
    padding: 24px
  run-card:
    backgroundColor: "{colors.bg-raised}"
    textColor: "{colors.text-primary}"
    typography: "{typography.label-md}"
    rounded: "{rounded.md}"
    padding: 8px
---

## Overview
ACP Console is an **inbox for the agents you supervise**. It runs on `127.0.0.1:6900` beside the terminal and is built for active supervising: a developer keeps it open, watches several agents work and steps in when one needs them. It is an app shell, not a page: a **sidebar** for where you are and what you can narrow to, a slim header with the page title and a one-sentence status, a content card that scrolls inside the shell, and an **inspector** that docks on the right only when a step is selected.

The default view, **Inbox**, is one grouped list. Rows that need a human come first ("Needs you", "Blocked"), then running work, then queued, then done (collapsed). Each row carries its own action (Answer, Run again, Resume, Pause), so the common case never opens anything. A strip of three tiles above the list (weekly quota, cost today, queue) is the only summary; it is context, not a second list.

The one bold move is **the row action**: the primary button sits on the row and really acts, with a toast and Undo. Everything else is quiet. Providers are told apart by glyph and name, not by colour, so colour stays reserved for state.

References for the feel: Linear (inbox list, keyboard first, inset content card), Vercel dashboard (resizable sidebar, projects as filters), GitHub Actions and Temporal (staged pipeline with grouped parallel work).

## Colors
Theme **Graphite and Indigo**, dark first: neutral graphite surfaces (`bg-base` in dark is `#0E1014`, raised `#1D2027`) and one indigo accent (`#A3ABFF` on dark, `#4A55D0` on light). Light has full parity from the same roles. Indigo (`primary`) means *activity and focus*: a running step, the active nav item, the focus ring. Amber (`warning`) means a human is needed or a limit is near. Red (`danger`) means blocked or failed. Green (`success`) means done. Muted grey means queued, paused or idle. Light values are above; dark values live in `tokens.json` under `color.dark`. Every text pair is declared in `contrastPairs` and checked by the validator.

**Tints.** Chips, rows needing attention and the active nav item sit on a tint: the state role at 5 to 10 percent over `bg-raised` (CSS `color-mix`). The text on a tint is the role's own colour or `text-primary`, so the declared contrast pairs still hold. No new colour tokens are needed.

**Surfaces.** Three levels: `bg-base` is the frame (sidebar and gutters), `bg-raised` is the content card, menus and the inspector, and a tint marks state. Depth comes from the 1px `border-subtle`, not from shadow in dark mode.

## Typography
System UI stack, no network fonts. `status` (24px) is for the big number in a strip tile. `heading` is the page title, `body-md` carries content, `label-md` names steps, tabs and buttons. `mono-sm` is only for things that are literally identifiers or clock times: step ids, `12:31`, the bound address. Numerals are tabular everywhere so counters never jitter.

## Layout
**App shell.** The sidebar sits on the frame; the content is an inset rounded card that scrolls inside the viewport, so the header never moves, even when the content is wider than the window. Sidebar 248px with four views (Inbox, Pipeline, Ledger, Usage) and an attention badge, then Providers with weekly use (a click filters every view), then connection, Theme and Density at the foot. The active view is marked by a 3px edge bar, a tint and bold text. A toggle beside the logo (shortcut `[`) collapses it; the choice is remembered.

**Responsive by container.** Full sidebar from 1200px, 64px icon rail from 900 to 1199px with tooltips, off-canvas drawer below 900px. Nothing else has a fixed width except the inspector's clamp. The strip tiles and the list measure their own container, not the window.

**Inbox.** Sub-bar: tabs by state with counts, Provider menu, Sort menu with direction toggle, Group menu (state, provider, none), step-id search, Clear. Groups collapse; Done starts collapsed. Rows are 40px in compact density.

**Inspector.** Master-detail: docks at 300 to 380px from 1100px viewport width, floats as a sheet below, takes no space until a step is selected. Properties first, then the "Needs you" box with the answer field or the recovery actions, then Activity.

**Pipeline (the run map).** One view, not two. Under a summary bar (run elapsed, cost so far, start time, counts by state) sits a pan-and-zoom canvas. Time runs left to right on a ruler; every step is a **node card** placed at its start time on its own row, as wide as it ran (never narrower than a readable minimum), with a thin bar along its foot showing the true duration. Curved arrows (S-shaped, leaving the right of a card and entering the left of the next) link a step to the steps it waits on; a dashed arrow leads to a step that has not started. There is no grouping into Plan, Build or Review: order comes from time and dependency. A dashed "now" line crosses the canvas; queued steps sit just after it. The card shows state icon and id, cost, provider glyph and role, state word and time taken. Hovering a card traces everything it waits on and everything waiting on it and fades the rest; clicking opens the inspector. Drag pans, `Ctrl` or `Cmd` plus scroll (or pinch) zooms at the cursor, plain scroll pans, arrow keys pan, `+` and `-` zoom, `0` fits; zoom buttons, a minimap and a one-to-one button sit on the canvas. It always shows the whole run: it fits on open and refits whenever the window, sidebar or inspector changes, until the user pans or zooms by hand; the Fit button returns to that mode. Steps that do not overlap in time share a row so the whole run fits at a readable size. Zoomed far out, cards drop to icon and id. A legend under the map explains states, providers, how to read a card and the lines.

**Command palette.** `Cmd+K` (`Ctrl+K` elsewhere) or `/` opens a centred dialog from anywhere. It never opens empty: Recent steps first, then Actions, Go to. Typing matches step ids, views, actions (including "pause fix-ui") and provider filters. Each item shows its shortcut; `?` opens the full list.

## Elevation & Depth
Flat. The content card is separated from the frame by a 1px `border-subtle` line and a slightly lighter surface. Menus and toasts are the only things that float, and they use a border plus a soft shadow in light mode only.

## Shapes
16px for the content card, 12px for tiles, menus and the inspector, 8px for rows, nodes and buttons, 4px for meters, pill chips.

## Motion & Micro-interaction
Press feedback 80ms; menus, the drawer and the sidebar width 140 to 220ms; running steps pulse their status dot every 2s (the dot only). Lists update in place after first load. All motion is removed under reduced motion; state is still carried by glyph and text.

## Voice & Content Strategy
Say what happened and what to do: "Terminal lost at 12:31. Close it as failed or run it again." Steps are named by step id. Times are 24-hour local. Costs show currency, quota shows both percent and ceiling.

## Components
Sidebar (nav item, provider shortcut, footer controls), page header with the palette button, command palette, dialog (confirm, shortcuts), run map card, filter bar, menu, group header, inbox row with its actions, strip tile, chip status, quota meter, step node inspector, toast, sortable table, button. Variants and states are in DESIGN-SYSTEM.md and UX-SPEC.md.

## Do's and Don'ts
- Do show the bound address, connection state and last-updated time in the sidebar foot.
- Do pair every status colour with its glyph and word.
- Do let the user act from the row (Answer, Resume, Run again, Pause) and confirm with a toast that offers Undo; ask first before Pause and Close, saying how long the step has run.
- Do show the shortcut next to every palette item and keep `?` as the full list.
- Do keep one filter, sort and group state for every data view; show it as removable tags with a count.
- Do open dropdowns in a menu over the page, never inside a clipping container.
- Don't give each provider its own colour; use glyph plus name.
- Don't let a filter hide the "Needs you" count or the quota ceiling warning.
- Don't reorder rows under the cursor; sorting applies when the user changes it.
- Don't hard-code widths or margins: use tokens, `clamp()` and container queries.
- Don't hard-code colours: use tokens.
