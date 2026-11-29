# Version B Static Evidence — Round Six

Captured on 2026-11-29 after the round-four high findings were addressed. Same
build contract and tokenless preview method as `../static-round5/README.md`.
All generated `web/*.js` files remain byte-identical to a fresh strict compile.

## Matrix

28 PNGs at exact CSS viewports: desktop 1280x800 (Light and Night), desktop
1920x1080 (Light), phone portrait 390x844 (Light and Night), phone landscape
844x390 (Light), desktop 200% zoom equivalent 640x400 (Light), and sub-600
landscape 590x390 (Light). Brief Tape and Lineage states are captured at
1280x800 and 390x844 in Light. `metrics.json` records viewport, document size,
overflow flags, resolved theme and scheme, page title, and capture-time console
errors. Console errors and failed same-origin requests are zero, and no
capture has page-level horizontal overflow.

`interaction.json` records runtime probes of the phone Work drawer: it opens
with `role="dialog"` and focus inside, and closes by its Close button and by
Escape with `aria-expanded="false"` and the scroll lock released. It also
measures the Brief evidence region at 844x390 (84px dialogue, 140px tape
column), at 640x400 (84px dialogue, 140px tape column), and confirms that
590x390 reaches Edit, Brief, and Assay with no horizontal overflow.

## Changes represented since round four

- Brief Work drawer close state is actually cleared for the Close button,
  Escape, scrim, navigation, hash change, and rotation, with focus returned.
- Short landscape and 200% zoom give the Brief evidence region a real minimum
  height; the composer keeps its primary actions visible in a bounded region.
- Sub-600 landscape keeps all panels in one full-width column and resets
  drawer stacking so the bottom page navigation is reachable.
- Short landscape Edit gives Evidence Book and Trace readable minimum rows.
- The Tape keeps one tab stop when a grep filter excludes the cursor, and
  coarse-pointer rows use a 44px table height instead of an ignored min-height.
- Rotation returns focus for the Brief and Assay drawers.

## Limitations

Tokenless preview only: no server-backed records, mutations, delivery
evidence, archive state, or long content. Full keyboard traversal, dialog
focus return beyond the Work drawer, 200% zoom interaction, reduced motion,
and long-content behavior are not proven by screenshots. Real-data acceptance
remains a separate gate in `docs/architecture/WEB.md` §7.
