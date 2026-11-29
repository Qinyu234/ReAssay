# Web Visual Versions and Token System

Status: Version B is active. Version A is retained as an alternate direction.
Read `WEB.md`, `aesthetic/cases/references/README.md`, and the
`reassay-frontend` skill first.

## Screen scope

- Desktop: common laptop and large desktop widths; 200% zoom remains an
  accessibility check inside this class.
- Phone: narrow touch layout with bottom page navigation and one primary task
  column.
- Tablet and ultra-wide are not separate design targets.

## Version A — Quiet Precision

Dense, dark, rounded, evidence-first. It removes TUI styling while preserving a
compact operator workbench. It remains a valid alternate, but user feedback
requests a more approachable default.

## Version B — User-First Calm

### Eight-line brief

1. Audience and primary job: engineers and researchers complete everyday tasks
   quickly, then inspect authoritative evidence when needed.
2. Dominant aesthetic direction: **User-First Calm**. Soft neutral surfaces,
   generous task spacing, rounded containers, clear primary actions, and
   progressive disclosure. It must not resemble a terminal emulator or TUI.
3. The one memorable quality: the interface feels calm and direct, while sequence
   and causal evidence remain available without dominating the default view.
4. Typeface roles and scale: system sans for all interface copy; monospace only
   for IDs, paths, sequence numbers, HLC values, and code. Desktop base 15px,
   metadata 13px, section title 17px, page title 28px. Phone base 16px, metadata
   14px, section title 18px, page title 24px. Copy is short and task-led.
5. Color roles and contrast: Nord semantic roles with Night as the primary
   default — Polar Night canvas and surfaces, Snow Storm text, one Frost
   accent. Success, warning, and danger colors appear only for real state.
   WCAG AA minimum with APCA as an additional check. No gradients or glass.
6. Layout and density strategy: desktop uses a slim navigation rail, a spacious
   primary canvas, and contextual details that collapse by default. Phone uses
   bottom navigation, one task column, large primary actions, and accordions for
   advanced evidence. Density comes from alignment, not stacked borders.
7. Motion strategy: 120–180ms transitions tied to selection, disclosure, and
   focus. Prefer `transform`/`opacity`; short color or border transitions are
   allowed for state feedback. Never animate layout properties or use
   `transition: all`. `prefers-reduced-motion` removes non-essential motion.
8. Accessibility and resilience: native semantics, visible unobscured focus,
   24px desktop and 44px phone targets, 16px phone inputs, polite live status,
   long-content wrapping, DOM/`textContent`-only rendering, and no color-only
   status.

### Version B tokens

Nord supplies semantic color values only, as recorded in
`aesthetic/decisions/nord-theme.md`. Token roles are fixed; the System, Light,
and Night modes change values without changing layout, hierarchy, density,
order, or evidence. Night is the primary default direction with Polar Night
surfaces and Snow Storm text; Light uses the same roles with Snow Storm
surfaces and Polar Night text.

| Token | Light | Night | Use |
|---|---|---|---|
| `--bg` / `--canvas` | `#e5e9f0` (Snow Storm 1) | `#2e3440` (Polar Night 0) | canvas |
| `--surface` | `#eceff4` (Snow Storm 2) | `#3b4252` (Polar Night 1) | primary regions |
| `--surface-raised` | Frost 1 18% over Snow Storm 2 | `#434c5e` (Polar Night 2) | selected rows and inputs |
| `--surface-hover` | Frost 2 24% over Snow Storm 2 | `#4c566a` (Polar Night 3) | hover and active rows |
| `--line` | Polar Night 3 22% over Snow Storm 2 | `#4c566a` | quiet dividers |
| `--line-strong` | Frost 3 65% over Polar Night 0 | `#88c0d0` (Frost 1) | active boundaries |
| `--text` | `#2e3440` (Polar Night 0) | `#eceff4` (Snow Storm 2) | primary prose |
| `--muted` | `#434c5e` (Polar Night 2) | `#e5e9f0` (Snow Storm 1) | secondary metadata |
| `--faint` | `#4c566a` (Polar Night 3) | `#d8dee9` (Snow Storm 0) | tertiary metadata |
| `--accent` | `#5e81ac` (Frost 3) | `#8fbcbb` (Frost 0) | focus, cursor, selected navigation |
| `--accent-strong` | Frost 3 65% over Polar Night 0 | `#88c0d0` (Frost 1) | hover and active accent |
| `--warn` | Aurora Orange 50% over Polar Night 0 | `#ebcb8b` (Aurora Yellow) | unresolved / stale |
| `--danger` | Aurora Red 65% over Polar Night 0 | Aurora Red 50% over Snow Storm 2 | failed / irreversible |
| `--ok` | Aurora Green 35% over Polar Night 0 | `#a3be8c` (Aurora Green) | responded / reversible |
| `--mono` | `ui-monospace, SFMono-Regular, Consolas, "Liberation Mono", monospace` | same | data and code |
| `--sans` | `system-ui, -apple-system, "Segoe UI", sans-serif` | same | interface and prose |
| `--space` | `4px` | same | spacing grid |
| `--radius-sm` | `8px` | same | chips and small controls |
| `--radius-md` | `10px` | same | inputs, rows, and grouped controls |
| `--radius-lg` | `16px` | same | panels and dialogs |
| `--motion-fast` | `120ms ease-out` | same | selection and hover |
| `--motion-panel` | `180ms ease-out` | same | disclosure and view changes |

### Version B composition

- **Global**: System / Light / Night theme control with aligned `color-scheme`
  and `theme-color`, slim desktop navigation, minimal top chrome, rounded
  surfaces, one primary action per task region. Night is the primary default;
  Light keeps the same roles and structure, and System follows the platform.
- **Edit**: workspace rail, spacious source canvas, history below, trace and
  terminal as secondary rounded regions. No command-list chrome.
- **Brief**: Dialogue is the default view. Composer is primary; sequence and
  request key move into an Advanced disclosure. Tape and Lineage remain one
  click away. Details collapse on phone.
- **Assay**: configuration list, latest revision summary, older revisions in a
  disclosure, and traits as short sections. Unavailable features use one line.

### Hard quality gates

- No terminal-frame styling, square panel corners, or a border around every row.
- No paragraph-long helper copy in the primary workflow.
- One accent hue plus semantic state colors; no decorative multicolor chips.
- No `[object Object]`, false live/sample claims, or inferred lineage.
- Real provenance, delivery evidence, sequence boundaries, and archived state
  remain visible and authoritative.
- No archived mutation controls remain enabled.
- No page-level horizontal overflow on desktop or phone.
- Long IDs and user content wrap or truncate with full text available.
- HungerG, Hy4 flash, and DeepSeek V4.1 Flash independently score at least 9/10
  with no high/medium findings. No averaging or majority vote.
