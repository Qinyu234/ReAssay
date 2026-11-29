# Version B Static Evidence

Captured on 2026-11-29 in OpenCode Chromium from `web/index.html` through a
same-origin preview iframe. The page had no injected token, so these images show
the honest unavailable/static state. They are valid for static-direction review
only and do not prove live API behavior. These are round-one artifacts and were
found horizontally cropped; retain them as history and use the recaptured
round-two artifacts for the next review.

## Artifacts

| Screen class | Viewport | Page | Artifact |
|---|---|---|---|
| Desktop | 1280x800 | Edit | `desktop-edit.png` |
| Desktop | 1280x800 | Brief, default Dialogue | `desktop-brief.png` |
| Desktop | 1280x800 | Assay | `desktop-assay.png` |
| Phone | 390x844 | Edit | `phone-edit.png` |
| Phone | 390x844 | Brief, default Dialogue | `phone-brief.png` |
| Phone | 390x844 | Assay | `phone-assay.png` |

## Runtime evidence

- Module entry loaded without console errors.
- Brief defaulted to Dialogue.
- Advanced and Details disclosures were closed.
- Phone bottom navigation was visible with Edit/Brief/Assay labels.
- Lighthouse reported accessibility 100 and best practices 100 on the static
  preview; SEO warnings were local-file preview artifacts and are not release
  blockers.

## Mandatory limitations

- No real Workspace, Session, Configuration, delivery, provenance, archive, or
  mutation evidence is shown.
- TypeScript compilation and generated-asset parity remain BLOCKED because
  `tsc` is unavailable.
- Native race and manual whole-system gates remain BLOCKED.
- Edit file content/traceback and Brief effective-context/lineage workflows
  remain open backend/API contract issues in `docs/architecture/WEB_OPEN_ISSUES.md`.
