# Design system spec: ACP Console

How the system is built as a Figma file would carry it, so an agent can recreate or consume it. Values live in `tokens.json`; intent lives in `DESIGN.md`; this file names things and says how they are structured.

## File structure
| Figma page | Contents | Status labels |
|---|---|---|
| Cover | Name, version, owner, changelog link | none |
| Foundations | Colour, type, spacing, radius, elevation, motion, grids, glyphs | Ready |
| Components | One frame per component with all variants | Draft, Ready, Deprecated |
| Patterns | Compositions: inbox group, strip, provider lane, quota stack, inspector | Draft, Ready |
| Screens | Inbox, Pipeline, Ledger, Usage at Desktop, Laptop, Narrow in Dark and Light | Draft, Ready |
| Archive | Retired work, never referenced | none |

## Variables
Collections are the unit of modes. The names below are the Figma names; the token path is in `tokens.json`.

| Collection | Modes | Contains | Token path |
|---|---|---|---|
| Primitives | Value | raw palette: `neutral/0` to `neutral/950`, `accent/300`, `accent/600`, `green/700`, `amber/700`, `red/700` and their 300 pairs | `color.palette.*` |
| Semantic | Light, Dark | roles that alias Primitives: `bg/base`, `bg/raised`, `text/primary`, `text/muted`, `border/subtle`, `accent/base`, `accent/on`, `focus/ring`, `success`, `warning`, `danger` | `color.light.*`, `color.dark.*` |
| Type | Value | `font/family/sans`, `font/family/mono`, `font/size/xs` to `font/size/display`, `font/weight/*`, `font/lineHeight/*` | `font.*` |
| Space | Value | `space/1` (4px) to `space/8` (32px) | `space.*` |
| Radius | Value | `radius/sm`, `radius/md`, `radius/lg`, `radius/xl`, `radius/pill` | `radius.*` |
| Motion | Value | `duration/instant` to `duration/slow`, `easing/standard`, `easing/enter`, `easing/exit` | `motion.*` |

Rules: components bind to Semantic, never to Primitives. Primitives are not published for use in screens. A new role is added to both modes in the same change.

### State mapping (semantic, not new tokens)
| State | Role used | Glyph | Word |
|---|---|---|---|
| Running | `accent/base` | `●` (pulsing dot) | Running |
| Needs you | `warning` | `?` in a circle | Needs you |
| Blocked | `danger` | `✕` | Blocked |
| Done | `success` | `✓` | Done |
| Queued, Waiting | `text/muted` | `○` | Waiting |
| Paused | `text/muted` | `❚❚` | Paused |
| Over quota ceiling | `warning` | `▲` | Past ceiling |

### Provider glyphs (identity without colour)
Each provider has a fixed glyph shown before its name, never a colour: claude `◆`, grok `▲`, gemini `✦`, codex `■`. New providers get the next free shape; the list lives in `Foundations`.

## Styles
| Kind | Names |
|---|---|
| Text | `Text/Status`, `Text/Heading`, `Text/Body`, `Text/Label`, `Text/Mono` (each built from Type variables) |
| Effect | `Elevation/Sm` (light only); dark mode uses surface colour and border instead |
| Grid | `Grid/Desktop`, `Grid/Laptop`, `Grid/Narrow` |

## Layout grids
The shell is built from three nested layouts. Only the sidebar, the rail and the inspector have widths; everything else is fluid.

| Level | Rule |
|---|---|
| App shell | `Sidebar` 248 (full, from 1200), 64 (rail, 900 to 1199), off-canvas drawer 288 max (below 900); content is an inset card that takes the rest and scrolls inside the viewport |
| Page | padding `clamp(space/4, 3vw, space/8)`, inspector docked at `clamp(300, 26vw, 380)` from 1100 and floating below it |
| View | measures its own width (container queries): the strip tiles go from three across to one column, rows drop secondary columns |

| Name | Frame width | Shell | Notes |
|---|---|---|---|
| Desktop | 1440 | sidebar full, inspector docked on selection | strip of three tiles over the grouped list |
| Laptop | 1100 | rail, inspector docked on selection | list drops the context column |
| Narrow | 700 | drawer, no inspector column | single column; inspector is a floating sheet |

Spacing between related items `space/2` to `space/3`, between sections `space/6` to `space/8`. All frames use auto layout; the Pipeline canvas computes node positions from stage, lane and row, so none are placed by hand.

## Naming conventions
| Thing | Pattern | Example |
|---|---|---|
| Token path (code) | dotted, lowercase, camelCase only inside a segment | `color.light.bg.base`, `font.lineHeight.base` |
| Figma variable | slash path, lowercase | `bg/base`, `font/size/md` |
| CSS custom property | `--` plus the token path with dashes | `--color-bg-base`, `--space-4` |
| Component (Figma) | `Group/Name`, PascalCase words | `Button/Primary`, `Inbox/Row` |
| Component (code) | kebab-case of the Figma name, used as the key in `DESIGN.md` `components` | `button-primary`, `inbox-row` |
| Variant property | Title Case name, PascalCase value | `Size=Md`, `State=Hover` |
| Boolean property | `Has` or `Show` plus noun | `Has actions`, `Show ceiling` |
| Layer | lowercase noun, no numbering, role not appearance | `label`, `value`, `glyph` |
| Frame (screen) | `Screen/Mode/Breakpoint` | `Inbox/Dark/Desktop` |
| Icon | `icon/name`, one size per component set | `icon/pause` |

Avoid: `Frame 12`, `Group`, `Rectangle 4`, colour or size words in names, abbreviations the team does not use.

## Components
| Component | Code name | Status | Variants |
|---|---|---|---|
| `Button/Primary` | `button-primary` | Ready | Size (Sm, Md), Tone (Primary, Quiet, Danger), State (Default, Hover, Pressed, Focus, Disabled, Loading) |
| `Strip/Tile` | `strip-tile` | Ready | Span (Wide, Standard), Has ceiling mark, State (Default, Loading, Error, Stale) |
| `Inbox/Row` | `inbox-row` | Ready | State (Needs you, Blocked, Paused, Running, Queued, Done), Has actions, Selected |
| `Group/Header` | `group-header` | Ready | Open, Folded; Has count |
| `Chip/Status` | `chip-status` | Ready | State (Running, Needs you, Blocked, Done, Waiting, Paused) |
| `Quota/Meter` | `quota-meter` | Ready | Level (Under, Near, Past ceiling), Show ceiling |
| `Step/Node` | `step-node` | Ready | State (six states of Chip/Status), Selected, Dimmed by filter |
| `Sidebar` | `sidebar` | Ready | Mode (Full, Rail, Drawer); items: Nav item (Default, Current, Has badge), Provider shortcut (Default, Pressed, Past ceiling) |
| `Menu` | `menu` | Ready | Trigger (Label and value, Icon only), Item (Radio, Plain), Has counts |
| `Filter/Bar` | `filter-bar` | Ready | Tabs, Provider, Sort and direction, Group, Search, Has clear |
| `Inspector` | `inspector` | Ready | Mode (Docked, Sheet), Section (Properties, Needs you, Activity) |
| `Toast` | `toast` | Ready | Has Undo, Tone (Info, Warning) |
| `Command/Palette` | `command-palette` | Ready | Mode (Recent, Results, Empty), Item (Action, Go to, Step, Filter), Has shortcut |
| `Dialog` | `dialog` | Ready | Kind (Confirm, Shortcuts), Tone (Default, Destructive) |
| `Run/Card` | `run-card` | Ready | State (six states), Selected, Dimmed by filter, Traced or faded (hover) |

### Button/Primary
- **Purpose:** the single primary action in a view or row.
- **Anatomy:** container, optional leading glyph, label.
- **Properties:** Size (Sm, Md), Tone, State, Has icon (boolean).
- **Auto layout:** horizontal, padding `space/3` by `space/4`, gap `space/2`, hug width; min target 32 on desktop pointer, 44 on touch.
- **Tokens:** background `accent/base`, label `accent/on`, radius `radius/md`, text `Text/Label`, focus ring `focus/ring` 2px offset 2px.
- **States:** Hover darkens one step over `duration/instant`; Pressed offsets 1px; Disabled stays readable and says why in adjacent text; Loading keeps width and replaces the label with a spinner.
- **Content:** verb first, two words at most ("Answer", "Run again", "Close").
- **Accessibility:** native button; Loading sets `aria-busy`.
- **Code:** one component, props `size`, `tone`, `loading`, `icon`.

### Strip/Tile
- **Purpose:** one summary number set above the inbox: Weekly quota (wide, hero), Cost today, Queue. The only bento element; it is context, never a second list.
- **Anatomy:** container, title (`Text/Label`, `text/muted`), content slot (meters, stacked bar, or a sentence).
- **Auto layout:** vertical, padding `space/4`, gap `space/2`; the strip is a container-query grid: three across (wide spans two) when the view is wide, one column when narrow.
- **Tokens:** surface `bg/raised`, border `border/subtle`, radius `radius/lg`.
- **States:** Loading shows skeletons the size of final content; Error shows cause and Retry inside the tile; Stale adds "Updated 4 min ago" in `warning` with a glyph.

### Inbox/Row
- **Purpose:** one step in the list, with the action it most likely needs next to it.
- **Anatomy:** state icon, step id (mono), latest action, provider glyph and name, context mini-bar, took, cost, primary action, secondary action on hover.
- **Primary action by state:** Needs you gives Answer, Blocked gives Run again, Paused gives Resume, Running gives Pause. Queued and Done have none; Done shows Close on hover only when not yet closed.
- **Auto layout:** horizontal, 40px high in compact density, padding `space/3`; secondary columns hide when the container is narrow.
- **States:** Selected opens the inspector on that step; after an action the row moves state in place and a `toast` offers Undo.
- **Order:** by the chosen Sort; the default is Needs first, then oldest.

### Group/Header
- **Purpose:** collapsible section label for the inbox (state, provider, or none).
- **Anatomy:** disclosure icon, name, count. Done starts folded. Toggling is a native button with `aria-expanded`.

### Inspector
- **Purpose:** everything about one step, without leaving the list.
- **Anatomy:** header (ticket, previous, next, close), id, latest action, Properties list, Needs you box, Activity timeline.
- **Modes:** Docked at 300 to 380px from 1100px viewport width; Sheet below. Border, not shadow, when docked.
- **Needs you box:** question and answer field with Send answer; or the failure cause with Run again and Close; or Resume. Tinted with the warning role.
- **Accessibility:** a region labelled with the step id; Esc closes and returns focus to the origin.

### Toast
- **Purpose:** confirm an action and offer Undo for 6 seconds.
- **Anatomy:** message, Undo button. Polite live region; never the only confirmation, because the row also changes state.

### Sidebar
- **Purpose:** where you are and what you can narrow to, in one place.
- **Anatomy:** header (logo, name, bound address, collapse toggle with its shortcut beside the logo), view list (Inbox, Pipeline, Ledger, Usage), provider list, foot (connection, Theme menu, Density menu).
- **Modes:** Full 248px with labels; Rail 64px with icons only (labels move to tooltips and `aria-label`, badges become dots); Drawer opens from the left over a scrim with a focus return to the header button.
- **Nav item:** icon, label, optional badge. Current is shown by a 3px edge bar, a tint and bold text, with `aria-current="page"`. Badge: Inbox counts items that need you or are blocked.
- **Provider shortcut:** glyph, name, weekly use. Pressed filters every data view to that provider; a second click clears it. A provider past its ceiling shows `▲` and the warning colour.
- **Behaviour:** the user's own collapse choice wins over the width-based default; `[` toggles it.

### Menu
- **Purpose:** every dropdown (Theme, Density, Provider, Sort, Group).
- **Anatomy:** trigger button (label muted, value bold, caret), popover of radio items with an optional count.
- **Rules:** the popover is positioned against the viewport so no parent can clip it, flips above the trigger when there is no room below, closes on outside click, scroll, resize and Escape (focus returns to the trigger). Arrow keys move between items, Enter picks, the checked item has a check mark and focus on open. Roles: trigger `aria-haspopup="menu"` and `aria-expanded`; items `menuitemradio` with `aria-checked`.

### Filter/Bar
- **Purpose:** the one shared way to narrow and order every data view (Inbox, Pipeline, Ledger).
- **Anatomy:** state tabs with counts, Provider menu, Sort menu, direction toggle, Group menu (Inbox only), step-id search, Clear.
- **Rules:** one state for all views; the sidebar's Needs you badge and the quota ceiling warning ignore it; the Pipeline dims non-matching nodes instead of removing them so the flow stays readable; tables sort by clicking a column header (`aria-sort`, arrow glyph) and the Sort menu reflects the same key; empty results say "No steps match these filters" with the clear action.

### Chip/Status
- **Purpose:** state word plus glyph; the only place state colours appear in tables.
- **Tokens:** border and text from the state's role (see State mapping), pill radius, `Text/Mono`.

### Quota/Meter
- **Purpose:** weekly use per provider against the user's ceiling.
- **Anatomy:** provider glyph and name, bar, ceiling tick, percent, optional cost.
- **Tokens:** track `border/subtle`, fill `accent/base` under ceiling and `warning` past it, tick `text/primary` 2px.
- **Accessibility:** `role="meter"` with `aria-valuenow`, and text "claude 76% of weekly, ceiling 70%".

### Step/Node
- **Purpose:** one step on the run map, readable without opening it. On the map it is the `run-card`.
- **Anatomy:** state icon, step id (mono), cost; provider glyph, name and role; state word and time taken; a duration bar along the foot.
- **Size:** width follows the step's duration on the time axis, minimum 176px; height 76px.
- **Tokens:** surface `bg/raised`, 3px left edge in the state role (needs and blocked also get an 8% tint), radius 10px; Selected adds a 2px `focus/ring` outline.
- **Edges:** 1.5px `text/muted` arrows at about 40% opacity; on hover the chosen card's upstream and downstream arrows turn `accent/base` and everything else fades. Dashed arrow = target not started.

### Run/Card
- **Purpose:** the unit of the single run map: a step placed on a shared time axis, one row per step, ordered by start.
- **Rules:** x is start time, width is duration; the ruler and gridlines stay fixed to the canvas while cards pan and zoom; queued steps sit just after the "now" line; filters dim non-matching cards instead of removing them.
- **Zoom levels:** at 55% and below, cards show icon, id and the duration bar only.
- **Accessibility:** the canvas is a focusable application region (arrow keys pan, `+`/`-` zoom, `0` fits); the Ledger is the table equivalent.

### Command/Palette
- **Purpose:** the one way to jump, search and act without the pointer; opens with `Cmd+K` or `Ctrl+K` from anywhere, also `/`.
- **Anatomy:** input, grouped results (Recent, Actions, Go to, Steps, Filter), each with title, short description and its shortcut, a footer teaching the navigation keys.
- **Rules:** never opens empty (Recent first); matching prefers the title, then the description; arrow keys move, Enter runs, Esc closes and returns focus to the opener; the actions for a step (Pause, Resume, Run again, Answer) go through the same confirmation as the buttons. Roles: dialog with a combobox input and a listbox. A visible `Cmd+K` hint stays in the header.

### Dialog
- **Purpose:** confirm a consequential action, or show the shortcut list.
- **Confirm:** title names the step and action ("Pause fix-api?"), body says what it has done so far (time run, context used) and what happens next, Cancel and the action button; focus starts on the action button, Esc cancels. Used for Pause and Close.
- **Shortcuts:** grouped list (Anywhere, Go to, In the inbox) opened with `?`.
- **Accessibility:** `alertdialog` for confirm, focus trap, focus returns to the opener.

## Patterns and widgets
| Pattern | Made of | Rules |
|---|---|---|
| Page header | title, one-sentence status, jump palette | one `h1` per view; the status sentence counts what needs you |
| Inbox | `filter-bar` + `group-header` + `inbox-row`s | grouped by state by default; Done folded; empty state: "Nothing needs you. Agents will ask here." |
| Summary strip | `strip-tile`s | quota hero first, then cost and queue; reflows to one column |
| Run map | `run-card`s on one time axis + summary bar + minimap + zoom controls | one view: time left to right, one row per step, arrows for dependencies; no stage grouping and no provider lanes |
| Quota stack | `strip-tile` of `quota-meter`s | ceiling visible on each; the past-ceiling provider also appears in an alert above the list |
| Inspector | `inspector` sections: Properties, Needs you, Activity | opens from any row, node or table row; one selection at a time |
| Action feedback | `inbox-row` + `dialog` + `toast` | Pause and Close ask first; the row changes at once and the toast offers Undo |
| Command access | `command-palette` + header button | `Cmd+K`, `/`; every item shows its shortcut |

Widgets (glanceable surfaces): none in this version. A menu-bar widget showing the status sentence is a possible later addition.

## Screens
| Frame | Modes | States to include |
|---|---|---|
| `Inbox/Dark/Desktop`, `Inbox/Light/Desktop` | Dark, Light | Default, Loading, Calm (nothing needs you), Disconnected, Stale, Group folded |
| `Pipeline/Dark/Desktop`, `Pipeline/Light/Desktop` | Dark, Light | Run map (fitted, zoomed in), Filtered, Step selected, Empty |
| `Palette/Dark/Desktop`, `Palette/Light/Desktop` | Dark, Light | Recent, Results, No match, Shortcuts help, Confirm pause |
| `Ledger/Dark/Desktop`, `Ledger/Light/Desktop` | Dark, Light | Default, Sorted, Empty (run just started) |
| `Usage/Dark/Desktop`, `Usage/Light/Desktop` | Dark, Light | Default, Past ceiling |
| `Inbox/Dark/Narrow`, `Inbox/Light/Narrow` | Dark, Light | Default, Loading, Drawer open |
| `Inbox/Dark/Laptop`, `Inbox/Light/Laptop` | Dark, Light | Rail, Inspector docked |

## Handoff
- Every component frame carries its code name, status and a link to its section above.
- Spacing and sizes are expressed as variables, never as raw numbers; annotate any exception.
- Specs for behaviour (states, motion, keyboard) are in `UX-SPEC.md`; build options are in its "Build notes".
- Changes: edit `tokens.json` first, regenerate the preview, update the affected component section, bump the version on the Cover page.
