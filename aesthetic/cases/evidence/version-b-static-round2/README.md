# Version B Static Evidence — Round Two

Captured on 2026-11-29 after the first independent review round. These artifacts
show the tokenless unavailable state and are for static-direction review only.

## Artifacts

| Screen class | Viewport | Page | Artifact |
|---|---|---|---|
| Desktop | 1280x800 CSS viewport; exported 1000x701 crop | Edit | `desktop-edit.png` |
| Desktop | 1280x800 CSS viewport; exported 1000x701 crop | Brief, default Dialogue | `desktop-brief.png` |
| Desktop | 1280x800 CSS viewport; exported 1000x701 crop | Assay | `desktop-assay.png` |
| Phone | 390x844 | Edit | `phone-edit.png` |
| Phone | 390x844 | Brief, default Dialogue | `phone-brief.png` |
| Phone | 390x844 | Assay | `phone-assay.png` |

## Round-two fixes represented

- Desktop captures attempted to include History/Trace/Code Mode, Brief Details,
  and Assay Traits, but the exported 1000px-wide files cropped the right edge and
  are retained only as round-two history.
- Phone Brief order is Dialogue -> Composer -> Work -> Details, with a compact
  session selector before the conversation.
- Unavailable collections show dashes instead of authoritative-looking zeros.
- Register is disabled without loaded Workspace records.
- Skip-link activation preserves the current URL and record.
- Tape rows have flexible height and a wider excerpt column.
- Inspector summary uses valid phrasing content.
- Non-interactive trace/tree items no longer show pressable hover states.

## Runtime evidence

- No console errors during module load.
- Lighthouse accessibility 100 and best practices 100; SEO warnings are local
  preview artifacts.
- `gofmt`, lint, vet, and all mirrored Go tests pass.
- TypeScript compilation, generated parity, native race, real-data flows, and
  manual whole-system gates remain BLOCKED or not exercised as recorded in
  `docs/architecture/WEB_OPEN_ISSUES.md`.
