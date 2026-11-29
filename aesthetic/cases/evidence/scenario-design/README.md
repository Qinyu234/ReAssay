# Scenario Design Evidence — Desktop First

Generated on 2026-11-29 after the user said the previous tokenless
"Unavailable" screenshots did not represent a real scenario, and that desktop
and phone are separate designs with desktop taking priority.

## What these artifacts are

12 full-page screenshots of the current TypeScript build with deliberately
injected **SAMPLE** records. The status badge reads `SAMPLE` and the status
line reads "Sample records only — not authoritative" in every capture; no
floating badge overlaps the navigation. These
are design-review artifacts only: they are not server-backed, they prove no
mutation, delivery, provenance or archive behavior, and they must never be
presented as real records.

## Desktop evaluation set

| Viewport | Pages | Artifacts |
|---|---|---|
| 1280x800 | Edit, Brief, Assay | `fullscreen-edit.png`, `fullscreen-brief.png`, `fullscreen-assay.png` |
| 1920x1080 | Edit, Brief, Assay | `fullscreen-large-edit.png`, `fullscreen-large-brief.png`, `fullscreen-large-assay.png` |

Sample content on desktop includes a registered workspace with five recorded
paths and four operations, a project/session rail with an active and an
archived session, a populated Dialogue with user/tool/assistant turns, a Configuration
with two revisions and trait sections, and an Evidence Book with History and
References. Nord Night is the active theme.

## Phone artifacts

`phone-*.png` and `phone-landscape-*.png` exist only as environment-setup
checks that the same build renders a narrow layout. Per the user's direction,
phone is **not** part of this design evaluation.

## Evaluation scope

Only available free models are used, and only for UI design:
`hy4-flash-free` and `hungerg-free`. `iceman-contributor-free` needs a paid
data-training opt-in and `beam-free` is unavailable in this region, so a
three-way consensus cannot be formed with free models alone. Under the
simplicity-first rule, no product change is implemented from this evaluation
unless three independent reviewers agree it is necessary.

## Results (desktop only)

- `hy4-flash-free`: 8/10, no High. Medium/necessary: individually boxed path
  rows in Edit; Brief dialogue and composer misaligned at 1920. Low/optional:
  truncated session state in the rail, SAMPLE chip hue, large-desktop content
  measure.
- `hungerg-free`: 8/10, no High. Medium/necessary: wide-canvas composition
  underuses space; Trace sequence clipped mid-label and history scroll
  affordance weak; session identity reduced to truncated IDs. Low/optional:
  Assay older-revision disclosure and count placement, SAMPLE chip hue.

The only overlapping necessary item is wide-canvas/reading-measure composition;
the other necessary findings are single-reviewer. Three-way consensus is not
available, so none of them were implemented.
