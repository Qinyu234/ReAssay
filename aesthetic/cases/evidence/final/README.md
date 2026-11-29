# Final Version B Evidence

Captured on 2026-11-29. This evidence combines real API records with exact
layout captures. It is for static-direction review; it does not prove every
runtime interaction or whole-system gate.

## Real-data artifacts

Real token-injected server data: one Workspace with one recorded operation and
a recorded path, one Project with Workspace membership, one Configuration with
one immutable revision, one active Session with append and completed mock send,
and one archived Session.

| Page | Artifact | Viewport | State |
|---|---|---|---|
| Edit | `real-edit.png` | 1000x701 export of 800x626 CSS viewport | Authoritative records loaded; recorded path and Evidence Book visible |
| Brief | `real-brief.png` | 1000x701 export of 800x626 CSS viewport | Authoritative records loaded; Work rail, active/archived sessions, Dialogue, composer |
| Assay | `real-assay.png` | 1000x701 export of 800x626 CSS viewport | Authoritative records loaded; Configs, latest revision, Traits, unavailable Experiments |

## Exact-layout artifacts

Tokenless preview without CSP, used to validate layout geometry at exact CSS
viewports. These do not prove live API behavior.

| Viewport | Edit | Brief | Assay |
|---|---|---|---|
| Desktop 1280x800 | `layout-desktop-edit.png` | `layout-desktop-brief.png` | `layout-desktop-assay.png` |
| Phone portrait 390x844 | `layout-portrait-edit.png` | `layout-portrait-brief.png` | `layout-portrait-assay.png` |
| Phone landscape 844x390 | `layout-landscape-edit.png` | `layout-landscape-brief.png` | `layout-landscape-assay.png` |

## Verified in this pass

- `gofmt`, lint, vet, and all mirrored Go tests pass.
- No console errors during module load or theme switching.
- Nord System/Light/Night switching updates tokens, `color-scheme`, and
  `theme-color`.
- Edit exposes a recorded-path tree, path-filtered History/Trace, and Evidence
  Book with honest unavailable labels.
- Brief uses a Project/Session Work rail in landscape and a Work drawer plus
  compact session selector in portrait.
- Assay uses Configs / latest revision / Traits hierarchy and a closed older
  revision disclosure.
- The New action is a graphical `+` button with a full accessible name.

## Limitations

- TypeScript compilation and generated-asset parity remain BLOCKED without
  `tsc`; generated JS was manually kept in sync.
- Real-data captures use the browser's available 800x626 viewport, not exact
  1280x800 or 390x844. Exact-layout captures are tokenless.
- Native race, memory workload, full keyboard traversal, dialog focus,
  200% zoom, reduced motion, and long-content runtime checks remain not
  exercised here.
