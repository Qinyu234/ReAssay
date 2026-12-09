# 04 · Visual Design

Scope: typography, spacing, color tokens, borders, iconography, component styling, and state indication for the three workspaces. The target is mature professional desktop software: clear hierarchy, restrained color, precise alignment, compact controls.

## Principles

| Principle | Application |
|---|---|
| Hierarchy by structure | Region, density, and alignment carry hierarchy before color does. |
| Color carries meaning | A hue appears only when it encodes a typed state. |
| Compact by default | Controls are small and dense; whitespace separates groups, not elements. |
| Consistency across workspaces | Shared patterns behave identically; workspace-specific interaction is still allowed. |
| No decoration | No gradients, no oversized cards, no decorative headers, no invented navigation. |

## Typography

| Token | Value | Use |
|---|---|---|
| `--font-ui` | system UI stack | All interface text. |
| `--font-mono` | monospace stack | Documents, source view, paths, identifiers, event ids. |
| `--fs-xs` | 11px | Metadata, badges, timeline labels. |
| `--fs-sm` | 12px | Secondary text, tree rows, table cells. |
| `--fs-md` | 13px | Default interface text. |
| `--fs-lg` | 15px | Panel titles, document headings in reading view. |
| `--lh-tight` | 1.25 | Titles and single-line controls. |
| `--lh-doc` | 1.6 | Document reading view. |
| Dense label | 10px to 11px, uppercase, 0.08em tracking | Section headers and dense metadata. |
| Document source line box | 20px | One logical line of source, including its number. |
| Tabular numbers | `font-variant-numeric: tabular-nums` | Identifiers, paths, trace ids, durations, counters. |

Document reading uses a measure of 72 to 88 characters per line; line numbers stay outside the measure.

## Spacing and sizing

| Token | Value | Use |
|---|---|---|
| `--sp-1` | 2px | Inline gaps inside a control. |
| `--sp-2` | 4px | Dense list rows, badge padding. |
| `--sp-3` | 8px | Panel padding, group separation. |
| `--sp-4` | 12px | Section separation inside a panel. |
| `--sp-5` | 16px | Document padding. |
| `--ctl-h` | 24px | Standard control height. |
| `--ctl-h-sm` | 20px | Compact controls, tab strip. |
| `--row-h` | 22px | Tree rows, list rows, table rows. |
| `--ceiling-h` | 36px | Global header. |
| `--rail-w` | 36px | Collapsed panel rail. |
| `--radius` | 3px | Controls and panels; no large radii. |

## Color tokens

| Token | Value | Meaning |
|---|---|---|
| `--bg-0` | `#16181d` | Application background. |
| `--bg-1` | `#1d2026` | Panel background. |
| `--bg-2` | `#242830` | Raised surface, tab strip, table header. |
| `--bg-3` | `#2d323c` | Hover and active row. |
| `--line` | `#333945` | Hairline separators. |
| `--line-strong` | `#454c5a` | Panel edges, focused control border. |
| `--text-0` | `#e6e8ec` | Primary text. |
| `--text-1` | `#b3b8c2` | Secondary text. |
| `--text-2` | `#858c99` | Metadata, disabled text. |
| `--accent` | `#4c8dff` | Selection, focus, primary action. |

## State colors

| State | Token | Value | Shape |
|---|---|---|---|
| running | `--st-run` | `#a371f7` | Filled dot, animated span on the timeline. |
| blocked | `--st-blocked` | `#d29922` | Ring with a bar. |
| pending | `--st-pending` | `#58a6ff` | Hollow dot. |
| completed | `--st-done` | `#3fb950` | Filled dot. |
| failed | `--st-fail` | `#f85149` | Filled square. |
| authorized | `--st-auth` | `#3fb950` | Outlined shield or check on a neutral surface. |

Rules: a state is never expressed by color alone; every state also has a distinct shape or label, and in a list or table it is a dot plus a word. Failed attempts stay visible after a later success.

## Components

| Component | Specification |
|---|---|
| Panel | Header 24px with title, role badge, and mode controls; body scrolls independently; 1px `--line` edges. |
| Rail entry | 36px wide, icon plus badge; tooltip names the panel and its role. |
| Tab strip | 20px tabs, active tab raised to `--bg-1` with a 2px `--accent` top edge; dirty marker is a dot. |
| Tree row | 22px height, 12px text, disclosure triangle, status marker column, trace marker column. |
| List row | 22px height; primary label, secondary metadata right-aligned; status marker leading. |
| Table | 22px rows, sticky header, right-aligned numerics, no zebra striping. |
| Card (interactive) | Used only for decisions that require a human; 1px `--line-strong` border, `--bg-2` surface, explicit actions, no shadow. |
| Tool block | Compact block inside the conversation with name, target, duration, and status; expandable detail. |
| Timeline span | 6px height on a 18px track row; selected span gets a 1px outline and a label. |
| Input | 24px single-line; instruction input grows to a maximum of 6 lines. |
| Button | 24px height; primary uses `--accent` fill; destructive requires a typed confirmation. |
| Primary action | At most one accent-filled control per region; every other control is neutral. |
| Overlay and menu | The only surfaces allowed a shadow; everything else is flat. |
| Tooltip | Carries detail such as trace id, HLC, or claim scope; never the only carrier of a state. |
| Affirm and deny | Equal visual weight on a decision card; neither is pre-highlighted. |

## Iconography

Icons are 14px line icons with a 1.5px stroke, drawn on a 16px grid. Icon use is limited to: workspace switch, panel mode controls, tree disclosure, status shapes, timeline controls, and search. No decorative icons.

## Density rules

| Rule | Statement |
|---|---|
| No oversized cards | A card appears only for a pending human decision. |
| No large headers | Panel titles are 12px to 13px, not display type. |
| Whitespace separates groups | Gaps inside a group are 2px to 4px; between groups 8px to 12px. |
| Alignment over borders | Use shared edges and columns before adding separator lines. |
| Fixed chrome | Ceiling and bottom region never scroll. |

## Rejected patterns

| Pattern | Reason |
|---|---|
| Generic AI dashboard layout | Hides the working surface behind summary tiles. |
| Excessive rounded cards | Reads as consumer software and wastes density. |
| Oversized buttons and decorative headers | Consume the primary surface. |
| Gradients and shadows for emphasis | Emphasis must come from state and structure. |
| Invented navigation structures | The three workspaces and four roles are sufficient. |
| Color-only state | Not readable for all users and not verifiable. |

## Render-layer note

Render-layer constraints (luminance bands, contrast, motion limits, first-paint theme resolution) are a separate research track and are not pinned here. The prototype in [`../prototype/index.html`](../prototype/index.html) uses the tokens above as working values only.

## Related

[Reference analysis](00-reference-analysis.md) · [Information architecture](01-information-architecture.md) · [Wireframes](02-wireframes.md) · [Interaction specification](03-interaction-spec.md)
