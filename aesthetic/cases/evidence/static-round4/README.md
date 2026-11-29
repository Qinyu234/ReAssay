# Version B Static Evidence — Round Four

Captured on 2026-11-29 from the current TypeScript build after the coherent
accessibility and direction revision. These are tokenless preview states: the
local token is absent, so the pages show an honest unauthorized notice rather
than invented records. They are for static-direction review only and cannot
prove live API behavior, mutations, or delivery evidence.

## Build and capture contract

- Source: `web/src/*.ts`, compiled with `tsc -p web/tsconfig.json`.
- Generated output: 29 flat `web/*.js` files, byte-identical to a fresh strict
  compile; strict typecheck passes.
- Browser: headless Microsoft Edge, device scale factor 1, touch emulation for
  phone classes.
- Served as static files with the token placeholder removed. No provider,
  network, or external asset is contacted by the client.
- Console errors: none. Failed same-origin requests: none.

## Matrix

| Class | CSS viewport | Themes | Pages | Extra states |
|---|---|---|---|---|
| Desktop laptop | 1280x800 | Light, Night | Edit, Brief, Assay | Brief Tape and Lineage in Light |
| Desktop large | 1920x1080 | Light | Edit, Brief, Assay | — |
| Phone portrait | 390x844 | Light, Night | Edit, Brief, Assay | Brief Tape and Lineage in Light |
| Phone landscape | 844x390 | Light | Edit, Brief, Assay | — |

`metrics.json` records viewport, document width/height, overflow flags, resolved
theme, color scheme, page title, and capture-time console errors for every
artifact. Desktop and landscape captures have no horizontal or vertical page
overflow. Portrait uses the intended single-column body scroll.

## Changes represented

- Nord is documented as semantic values only; `WEB_VISUAL_BRIEF.md` now matches
  `aesthetic/decisions/nord-theme.md` instead of a conflicting warm-neutral
  token table.
- The graphical `+` New session button appears in the Brief Work rail with a
  full accessible name.
- The Files drawer no longer intercepts keys while a native dialog is open;
  Edit and Assay drawers carry dialog semantics and close on route change.
- Scrollable evidence regions are keyboard focusable; the Tape uses one tab
  stop with arrow-key movement; view tabs and drawer close controls keep focus
  across polling re-renders.
- Landscape composer primary actions remain visible; phone cursor ticks meet
  the 44px target rule; sub-600px landscape reflows into the single-column
  layout instead of clipping.
- Lineage states explicitly that no graph is recorded and points back to
  Dialogue and Tape.

## Limitations

- No real server-backed records appear in this round. Real-data desktop and
  phone acceptance remains a separate gate in `WEB.md` §7.
- Native race/memory checks, full keyboard traversal, dialog focus return,
  200% desktop zoom, reduced motion, and long-content runtime checks are not
  exercised by screenshots alone.
- The three-model independent score and the user's visual-direction judgment
  are recorded in `aesthetic/cases/sites/reassay.md`, not inferred from these
  artifacts.
