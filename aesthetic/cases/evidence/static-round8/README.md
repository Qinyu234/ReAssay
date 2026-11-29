# Version B Static Evidence — Round Eight

Captured on 2026-11-29 from the current TypeScript build after the remaining
reviewer feedback was applied. Tokenless preview method, Night as the primary
default, exact CSS viewports. A fresh strict compile reproduces all 29 flat
`web/*.js` files byte-identically; lint, vet and all mirrored Go tests pass.

28 PNGs cover desktop 1280x800 (Light and Night), desktop 1920x1080 (Light),
phone portrait 390x844 (Light and Night), phone landscape 844x390 (Light),
200%-zoom equivalent 640x400 (Light), and sub-600 landscape 590x390 (Light),
plus Brief Tape and Lineage states. `metrics.json` records viewports, document
size, overflow flags, theme, scheme, page title and console errors: zero
errors and no page-level horizontal overflow. `interaction.json` verifies the
Work drawer opens with dialog semantics and closes through button, Escape and
backdrop, each with the scroll lock released.

## Feedback applied in this pass

- Fixed malformed markup that left the Lineage view, Inspector body and Traits
  body divs unclosed; Chromium had been repairing the DOM silently.
- Moved the Brief Work rail before the composer in DOM order so reading and
  keyboard order follow the visual task order while the grid areas stay put.
- Widened the Tape provenance column so the header is not clipped.
- Neutralized the disabled danger button so an unavailable Archive no longer
  reads as a failure state.
- Let short-landscape and 200%-zoom region titles and metadata wrap instead of
  ellipsizing, and exposed full workspace/configuration IDs with `title`.
- Nord Night is the first-load default with `theme-color` `#2e3440`; System and
  Light remain selectable.

## Limitations

Tokenless preview only. Real-data acceptance remains BLOCKED because the
desktop client is not selected and no matching server source is present. The
three-model gate has not been re-run for this round and no pass is claimed.
