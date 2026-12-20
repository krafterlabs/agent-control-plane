# PROMPT: build the ACP Console from this design pack

You are an AI engineer. This folder is a finished design spec for the ACP Console, a local dashboard (`127.0.0.1:6900`) that supervises several coding agents: their state, quota, cost, queue, events and steps. Build it. Do not redesign it.

## 1. Read these files, in this order

| # | File | Read it for |
|---|---|---|
| 1 | `AGENT-BRIEF.md` | The rules, the locked decisions and the definition of done. Read it first and again before you finish. |
| 2 | `DESIGN.md` | Intent, the token summary (YAML), component rules, do's and don'ts. |
| 3 | `DESIGN-SYSTEM.md` | How the system is structured: variable collections, state mapping, provider glyphs, components with variants, patterns, screens. |
| 4 | `tokens.json` | The exact values (W3C DTCG) for colour, type, space, radius, shadow and motion, in light and dark. The single source of truth. |
| 5 | `UX-SPEC.md` | Who uses it, flows, the inspector, every state, layout and reflow, motion, accessibility, build notes, open questions. |
| 6 | `preview.html` | The intended result. Open it in a browser (it works offline). Use it for look and feel and behaviour; do not copy its code. |

`preview.html` embeds a third-party graph library and is large. Do not read it as text; run it.

## 2. Target stack (fill in before you start)

```
framework:          # e.g. React, Vue, Svelte, Solid, Angular, plain TypeScript
language:           # e.g. TypeScript
build tool:         # e.g. Vite
styling:            # e.g. CSS variables, Tailwind, CSS modules
component library:  # e.g. shadcn/ui on Radix, none
state / data:       # e.g. Zustand, TanStack Query, plain store
table library:      # e.g. TanStack Table, native table
run map library:    # e.g. Cytoscape.js, React Flow with ELK/dagre
```

If a line is blank, pick the lightest option that fits the others and record the choice in your report.

### How the stack maps onto the pack

- **Tokens:** generate CSS custom properties (or your framework's theme object) from `tokens.json`. Light and dark are modes of the semantic layer only. Components use semantic tokens, never primitives and never raw values. If you need a value that does not exist, propose a token; do not invent one.
- **Components:** build the components named in `DESIGN.md` (`button-primary`, `strip-tile`, `inbox-row`, `group-header`, `chip-status`, `quota-meter`, `step-node`, `sidebar`, `menu`, `filter-bar`, `inspector`, `toast`, `command-palette`, `dialog`, `run-card`) on your framework's primitives, with the variants in `DESIGN-SYSTEM.md`.
- **Run map (Pipeline view):** one view with a shared time axis and one card per step at its start time. The pack's reference approach is Cytoscape.js for graph, edges, viewport and hit-testing, with HTML cards over it; any library that gives zoom at the cursor, drag pan, a minimap, hit-testing and curved edges is acceptable. Keep the layout a pure function (steps and now in, positions out) with unit tests, and keep the library behind a small module so it can be swapped.
- **Tables and lists:** one filter, sort and group state shared by every data view. Lists never re-sort under the pointer.
- **Preferences:** persist theme, density, filters, sort, group, view and sidebar state locally.
- **Offline:** the app is served from `127.0.0.1` and loads nothing remote: no fonts, scripts, analytics or CDN assets.

## 3. What is locked and what is yours

**Locked (change only after asking):** the decisions in `AGENT-BRIEF.md` (inbox first, four views, state shown as glyph plus word plus colour, providers by glyph and name, one inspector, actions that really act with Undo, confirmation for Pause and Close, `Cmd+K` / `Ctrl+K` palette, one run map that always fits the whole run until the user pans or zooms, curved arrows with a legend, dark first with light parity), and every value in `tokens.json`.

**Yours:** framework, file layout, state management, library choices within the stack above, test setup, naming of code symbols.

## 4. How to work

1. Set up the project and the token pipeline first. Check that both themes render a sample.
2. Build the shell: sidebar (full, rail, drawer), header with the palette button, content area, docked inspector.
3. Build every state in `UX-SPEC.md` (loading, empty, calm, disconnected, stale, partial, error, threshold) before polishing visuals.
4. Build the views in this order: Inbox, Pipeline, Ledger, Usage. After each, compare it with `preview.html` at 700, 1100 and 1440 px in both themes.
5. Add the command palette, confirmations, toasts with Undo, and persisted preferences.
6. Show only data ACP really provides. Where an inspector field has no source, leave it out and list it in your report. Never fake values. If ACP cannot take commands, keep the buttons but show the equivalent `acp` command to copy, and drop Undo.

## 5. Definition of done

- Matches `preview.html` at 700, 1100 and 1440 px in both themes, with no horizontal page scroll in any view.
- Contrast pairs in `tokens.json` still pass after your build.
- A keyboard-only run through the main flows works, with a visible focus ring.
- Works with no network and with ACP stopped (the Disconnected state).
- Respects `prefers-reduced-motion`.
- Layout function and edge geometry have unit tests, and they pass.

## 6. Report back

When you finish, send: what you built and the stack you chose; everything that differs from the spec and why; inspector fields with no data source; any token you proposed; how to run it and the tests; anything you could not verify.
