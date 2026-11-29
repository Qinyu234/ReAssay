# Version B Static Evidence — Round Seven

Captured on 2026-11-29 from the final current TypeScript build after the
round-six medium findings were addressed. Same tokenless preview method and
build contract as `../static-round6/README.md`. A fresh strict compile of
`web/src/*.ts` reproduces all 29 flat `web/*.js` files byte-identically;
`go run ./test/lint`, `go vet ./internal/... ./test/lint` and `test/run.ps1`
pass.

## Matrix

28 PNGs at exact CSS viewports: desktop 1280x800 (Light and Night), desktop
1920x1080 (Light), phone portrait 390x844 (Light and Night), phone landscape
844x390 (Light), 200%-zoom equivalent 640x400 (Light), and sub-600 landscape
590x390 (Light). Brief Tape and Lineage states are captured at 1280x800 and
390x844 in Light. `metrics.json` records viewport, document size, overflow
flags, resolved theme and scheme, page title, and capture-time console errors.
Errors and failed same-origin requests are zero; no capture has page-level
horizontal overflow.

`interaction.json` records runtime probes. The Work drawer opens with
`role="dialog"`, focus inside and the scroll lock on, and closes through its
Close button, Escape and a real backdrop click at (370, 200); each closed state
has `open:false`, `aria-expanded="false"`, no dialog role and no scroll lock.
The Brief evidence region measures 84px of dialogue at 844x390 and 640x400.
At 590x390 Edit, Brief and Assay are all reachable with a full-width primary
column, a bottom navigation that is not covered by drawer stacking, and no
horizontal overflow. Edit panel measurements at 844x390 and 640x400 show the
Evidence Book caption fully inside its panel rather than clipped behind the
header.

## Changes since round six

- Work drawer Tab trap recovers when focus is outside the panel; rotation and
  hidden-invoker paths return focus to the visible page heading.
- Brief composer keeps field-then-action order at short landscape and zoom.
- Edit Evidence Book body is compact enough to show its honest status line at
  844x390 and 640x400; region titles wrap instead of ellipsizing.
- Sub-600 landscape hides the now-inert drawer Close controls.
- The "Focus session grep" command activates the Tape view before focusing the
  search field.

## Limitations

Tokenless preview only. No server-backed records, mutations, delivery evidence,
archive state, provenance chips, tabular HLC/SHA values or long content exist;
real-data acceptance is a separate gate in `docs/architecture/WEB.md` §7 and
remains BLOCKED because the desktop client is not yet selected and no matching
server source is present. Full keyboard traversal, dialog focus return beyond
the Work drawer, 200% zoom interaction, reduced motion and long-content
behavior are not proven by screenshots.
