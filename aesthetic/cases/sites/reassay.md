# ReAssay Site Case

Template status: pre-redesign diagnosis, static rounds and the Night-primary direction update are recorded; real-data acceptance remains BLOCKED and the user's broader aesthetic language judgment is still open.

## Context

- Product: ReAssay web client, an operational workbench for causal inspection rather than a chat feed.
- Pages in scope: Edit, Brief, and Assay.
- Screen classes: desktop and phone only. Desktop 200% zoom is an accessibility check inside desktop.
- User aesthetic source: `aesthetic/UI.md`.
- Comparison axes: the public sources listed in `../../tools/modern-ui-benchmark.md`; they are not skins to copy.
- Current visual proposal: User-First Calm, as described in `docs/architecture/WEB_VISUAL_BRIEF.md`. Quiet Precision is retained as Version A. This is a proposal, not evidence of user approval.
- Judgment unit: the complete page set and its whole-site tone, including color, radius, softness, emphasis, typography, and density.

| Field | Value |
|---|---|
| Review round | Pre-redesign diagnosis only; current acceptance round not recorded. |
| Build or commit | Version B TypeScript build; static preview served without a token for round four. |
| TypeScript typecheck and generated parity | PASS: strict `tsc -p web/tsconfig.json` with vendored TypeScript 4.4.4; 29 generated JS files byte-identical. |
| Local run and real-data snapshot | Round three used a temporary local API server with one Workspace, one Configuration, one active and one archived Session. Round four is tokenless static direction only. |
| Capture time and browser | 2026-11-29; headless Microsoft Edge, device scale factor 1. |
| Theme and reduced-motion setting | Nord Night is the user-directed primary default; System and Light remain selectable. Light and Night were captured in rounds four to seven. Reduced motion not exercised. |
| Evidence manifest | `../evidence/static-round4/README.md` and `metrics.json` for round four; `../evidence/final/README.md` for round three. |

## Desktop evidence

Every entry must reference a real-data full-page capture. Viewport crops and `SAMPLE`-only pages are insufficient.

| Page or page state | CSS viewport | Full-page artifact | Real record and provenance reference | Runtime and accessibility evidence |
|---|---|---|---|---|
| Edit: file and per-file traceback context | Not captured yet. | Not captured yet. | Not captured yet. | Not captured yet. |
| Brief: Dialogue | Not captured yet. | Not captured yet. | Not captured yet. | Not captured yet. |
| Brief: First-Person Tape | Not captured yet. | Not captured yet. | Not captured yet. | Not captured yet. |
| Brief: Lineage Graph | Not captured yet. | Not captured yet. | Not captured yet. | Not captured yet. |
| Assay: Configuration and experiment context | Not captured yet. | Not captured yet. | Not captured yet. | Not captured yet. |

Record at least one common laptop width and one large desktop width, plus the desktop 200% accessibility check. Do not create a separate ultra-wide or tablet target.

## Phone evidence

Every entry must reference a real-data full-page capture in a narrow touch layout.

| Page or page state | CSS viewport and touch profile | Full-page artifact | Real record and provenance reference | Runtime and accessibility evidence |
|---|---|---|---|---|
| Edit: file and per-file traceback context | Not captured yet. | Not captured yet. | Not captured yet. | Not captured yet. |
| Brief: Dialogue | Not captured yet. | Not captured yet. | Not captured yet. | Not captured yet. |
| Brief: First-Person Tape | Not captured yet. | Not captured yet. | Not captured yet. | Not captured yet. |
| Brief: Lineage Graph | Not captured yet. | Not captured yet. | Not captured yet. | Not captured yet. |
| Assay: Configuration and experiment context | Not captured yet. | Not captured yet. | Not captured yet. | Not captured yet. |

Phone evidence must include target size, input font size, reading order, focus behavior, long-content handling, and absence of page-level horizontal overflow.

## Observed facts

No observations recorded yet.

Record only checkable facts with page, class, state, build, and artifact references. Do not convert reviewer preference, benchmark resemblance, or a score into an observed aesthetic fact.

| Fact ID | Page, class, and state | Observed fact | Evidence reference |
|---|---|---|---|
| F-01 | Edit, desktop, populated workspace | HLC-like values in the trace rendered as `[object Object]` | Pre-redesign Edit capture `file_c3286c7b-90d5-4cbd-a52a-2da86ec6fdbd` |
| F-02 | Brief, desktop, populated Session | Event provenance rendered as derived for user, note, assistant, and turn events | Pre-redesign Brief capture `file_7e88d42b-9982-464f-bbbe-5d3142235772` |
| F-03 | Brief, desktop, archived Session | Composer controls remained enabled after archive and expected sequence displayed a stale value | Real API browser walkthrough, 2026-11-28 |
| F-04 | Assay, desktop, real Configuration | Sample experiment rows remained visible alongside real Configuration data | Pre-redesign Assay capture `file_d9661137-e0a8-40e5-9627-6cc901789643` |
| F-05 | Assay, desktop, real Configuration | Revision timestamp rendered as `[object Object]` | Pre-redesign Assay capture `file_d9661137-e0a8-40e5-9627-6cc901789643` |

## Why good (user only)

Written at the user's 2026-11-29 direction from scoring points already recorded
in review files. These are reviewer-documented observations, not inferred user
taste; the user's own language judgment is still pending.

- Hy4 flash, round four, 8/10 and 14/20: `Hierarchy and focus`, `Typography and readability`, `Semantic color and whole-page tone`, and `Density and continuity` each scored 2/2. Evidence: `../evidence/static-round4/` desktop 1280x800, 1920x1080 and portrait 390x844 PNGs.
- Hy4 flash, round six, 8/10: Nord roles stay coherent across Edit, Brief and Assay in both Light and Night; one accent hue; concentric 8/10/16px radii; 28/17/15px desktop and 24/18/16px phone scale; no terminal framing, square corners, per-row borders, gradients or decorative multicolor chips; region order and selection shape preserved between themes; graphical `+` New action present. Evidence: `../evidence/static-round6/*.png`.
- DeepSeek V4.1 Flash, round six, 6/10 and 12/20: `Hierarchy and focus` and `Semantic color and whole-page tone` each scored 2/2; native semantics, real labels, 2px `--accent-strong` focus ring, 24/44px targets, 16px phone inputs, text-plus-glyph status, and a reduced-motion override were verified in code and artifacts.
- DeepSeek V4.1 Flash, round six, explicitly recorded as closed: Work drawer dismissal by Close and Escape with `aria-expanded="false"` and scroll lock released; 590x390 single full-width column with reachable bottom navigation; one Tape tab stop when grep excludes the cursor; 44px coarse-pointer tape rows; honest one-line Terminal and Code Mode states at 844x390. Evidence: `../evidence/static-round6/interaction.json`.
- `../evidence/static-round7/interaction.json`: backdrop-click dismissal is also verified, and the Edit Evidence Book caption is fully inside its panel at 844x390 and 640x400.
- Build integrity recorded in `docs/architecture/WEB_OPEN_ISSUES.md` (WUI-14 closed): strict `tsc -p web/tsconfig.json` passes with vendored TypeScript 4.4.4; 29 generated `web/*.js` files are byte-identical to a fresh compile; `go run ./test/lint`, `go vet ./internal/... ./test/lint` and `test/run.ps1` pass.

## Why bad (user only)

Written from the same reviewer files; no preference or taste is inferred.

- The independent gate has failed in every recorded round: round one HungerG 5, Hy4 8, DeepSeek 6; round two 7/7/7; round three Hy4 7, DeepSeek 6, HungerG not returned; round four Hy4 8, DeepSeek 5, HungerG pending; round six Hy4 8, DeepSeek 6, HungerG pending. No round reached three scores of at least 9 with zero high/medium findings; averaging and majority vote are disallowed.
- Reviewers scored `Real data and provenance` and `Task completion and state truth` as 1/2 in tokenless rounds because no server-backed record appears. Scorecards were 14/20 (Hy4 round four), 11/20 (Hy4 round six) and 12/20 (DeepSeek round six), all below the 18/20 threshold.
- DeepSeek round four High findings: Work drawer close state never cleared; Brief evidence region collapsed to a 24px strip at 844x390 and 34px at 200% zoom; sub-600 landscape broke into a narrow multi-column layout with the nav covered. DeepSeek round six High finding: backdrop-click dismissal was not demonstrated in that round's probe. Medium findings covered rotation focus loss and an unreadable Evidence Book at 844x390.
- Hy4 round four Medium finding: short-landscape Edit clipped Terminal and Code Mode status text. Hy4 round six Medium findings: Edit clipping and content loss at 844x390 and 640x400, and composer actions appearing before their fields after a space trade-off.
- Real-data acceptance is BLOCKED. `docs/architecture/WEB.md` §7 requires real-data full-page desktop and phone evidence for Edit, Brief and Assay, including all Brief views and long content. No matching Go server source is present in the workspace and the user has not selected a desktop client, so those records cannot be produced without inventing them.
- Residual low findings not re-reviewed after round seven: truncated IDs and region titles at 200% zoom, the desktop Brief DOM order placing Work after the composer, and cramped 84px evidence height at short landscape.
- HungerG, round four, 6/10 and 12/20: High finding that portrait artifacts were viewport crops rather than the required full-page captures; Medium findings that Assay's idle state reads as an empty catalog, that an explicit retry replays a recorded idempotent failure instead of explaining a new draft/key is needed, and that successful polling does not clear a `STALE` reconnect banner. These are data-integrity and recovery findings, not UI design findings; under the user's current instruction no new revision round is opened for them, and real-data acceptance stays BLOCKED.
- HungerG, round six, 7/10 and 11/20: High finding that `web/src/render_edit_trace.ts` includes `undo_failed` in forward states and renders planned `inverse.after` as an authoritative `After` value with only a "rollback failed" suffix. This is a state-truth defect, not a visual defect; it is recorded but not revised under the current UI-only evaluation scope. The other round-six High finding about a non-frozen, viewport-cropped build and the Medium scrim/rotation/truncation findings were later addressed in rounds seven to nine, but no new three-model gate was run.

## Reusable decision (after user judgment)

The user gave two explicit directives on 2026-11-29, recorded without inferring
any further taste judgment:

1. **Nord Night is the primary direction.** First load resolves to Night; System
   and Light remain selectable with identical roles and structure. Evidence:
   `../evidence/night-primary/manifest.json`.
2. **Apple interaction documentation is an approved borrowing source.** The
   user authorized copying Apple interaction behavior and crawling feature
   documentation. Adopted patterns and the no-branding-assets boundary are
   recorded in `../../decisions/apple-interactions.md`.

The desktop client has not been selected, and the user has no real server-backed
data available on this standalone machine. Real-data acceptance therefore stays
BLOCKED and no further static-only re-review is claimed as a gate pass.

Only derive a reusable decision after the user records judgment. Cite the user's language and the evidence that supports it; do not infer a decision from public benchmarks or reviewer scores.

## Review history

No review round recorded yet. Append new rounds without overwriting earlier evidence or decisions.

| Round and date | Build and real-data snapshot | Evidence manifest | Delta list | Independent reviewer gate record | User visual-direction confirmation |
|---|---|---|---|---|---|
| Pre-redesign diagnosis, 2026-11-28 | Temporary local API server `browser-test`; one Workspace, one mock Configuration, one populated archived Session | Three pre-redesign desktop captures and real API walkthrough | F-01 through F-05 | Not run | User requested desktop/phone scope, a modern UI benchmark, and the three-model 9/10 gate |
| Version B static round 1, 2026-11-29 | Tokenless static preview; six desktop/phone captures in `../evidence/version-b-static/` | Static direction only; no real-data acceptance | Skip-link routing, phone Brief order/composer, unavailable counts/Register, focus preservation, Tape readability, desktop capture crop | HungerG 5/10 FAIL; Hy4 flash 8/10 FAIL; DeepSeek V4.1 Flash 6/10 FAIL | User requested official-reference accuracy and retained Version A as an alternate |
| Version B static round 2, 2026-11-29 | Tokenless static preview; six captures in `../evidence/version-b-static-round2/` | Static direction only; no real-data acceptance | Phone selector wiring, retry semantics, stale Archive, shown-vs-total counts, Latest no-op, non-text contrast, Dialogue keyboard access, grep feedback, in-flight progress, dialog focus, uniform card surface | HungerG 7/10 FAIL; Hy4 flash 7/10 FAIL; DeepSeek V4.1 Flash 7/10 FAIL | User required continued revision until all three independently reach at least 9/10 |
| Version B combined round 3, 2026-11-29 | Temporary local API server `browser-test`; one Workspace, one Configuration, one active and one archived Session | `../evidence/final/README.md`; real-data 800x626 plus tokenless exact-layout captures | Stale New action in captures; no Light capture; desktop right-edge clipping; Files drawer keyboard conflict with native dialogs; sub-600px landscape clipping; non-focusable scroll regions; Tape tab-stop count; landscape composer actions hidden | Hy4 flash 7/10 FAIL; DeepSeek V4.1 Flash 6/10 FAIL; HungerG unavailable: the finalize request first hit a provider rate limit and later returned "not scorable" because tools were prohibited and no artifacts were read, so no score exists | No |
| Version B static round 4, 2026-11-29 | Current TypeScript build; tokenless static preview, no API | `../evidence/static-round4/README.md`; 22 exact-viewport PNGs and `metrics.json` | Nord decision reconciled in the visual brief; graphical + New in captures; Light and Night captured; drawer/dialog keyboard conflict, modal semantics, keyboard scroll regions, roving Tape tabindex, reflow fallback, composer actions, 44px ticks, honest Lineage label | Hy4 flash 8/10 FAIL; DeepSeek V4.1 Flash 5/10 FAIL; HungerG 6/10 FAIL (High: portrait captures are viewport crops, not full-page; Medium: Assay idle state reads as an empty catalog, idempotent retry replays a recorded failure, successful polls do not clear the reconnect warning) | No |
| Version B static round 5, 2026-11-29 | Current TypeScript build; tokenless static preview, no API | `../evidence/static-round5/README.md`; 22 exact-viewport PNGs and `metrics.json` | Short-landscape Edit row heights corrected so Evidence Book and Trace status lines are fully visible at 844x390 | Pending three independent reviews | No |
| Version B static round 6, 2026-11-29 | Current TypeScript build; tokenless static preview, no API | `../evidence/static-round6/README.md`; 28 exact-viewport PNGs, `metrics.json`, `interaction.json` | Work drawer close state/escape, short-landscape and 200% Brief evidence height, sub-600 single column and nav stacking, Tape tab stop under grep, 44px rows, rotation focus return | Hy4 flash 8/10 FAIL; DeepSeek V4.1 Flash 6/10 FAIL; HungerG 7/10 FAIL (High: `undo_failed` renders planned `inverse.after` as authoritative `After`; artifacts are viewport crops without a frozen build ID. Medium: scrim probe failed in this round, Edit rotation focus, 200% panel-name truncation, idempotent retry after a definite failure — later rounds addressed scrim, rotation and truncation) | No |
| Version B static round 7, 2026-11-29 | Final current TypeScript build; tokenless static preview, no API | `../evidence/static-round7/README.md`; 28 exact-viewport PNGs, `metrics.json`, `interaction.json` | Work drawer scrim path and outside-focus Tab trap, rotation focus to visible heading, composer field-then-action order, Evidence Book status line at short landscape and zoom, inert sub-600 Close controls, grep command activates Tape | Not re-reviewed: real-data acceptance is BLOCKED because the desktop client is not selected; static scorecards cannot reach 18/20 without server-backed records | No |
| Direction update, 2026-11-29 | Final current TypeScript build; tokenless static preview | `../evidence/night-primary/README.md` and `manifest.json`; six PNGs at 1280x800 and 390x844 | User directed Nord Night as primary default; first load resolves to `dark`, `theme-color` `#2e3440`; Apple interaction behavior approved as a borrowing source in `../../decisions/apple-interactions.md` | Not a review round; no new three-model gate claimed | User directive recorded above |
| Feedback correction, 2026-11-29 | Current TypeScript build; tokenless static preview | `../evidence/static-round8/README.md`; 28 PNGs, `metrics.json`, `interaction.json` | Unclosed Lineage/Inspector/Traits divs, Brief DOM reading order, Tape provenance header width, disabled danger color, 200%-zoom title wrapping, full-ID `title` attributes | Not re-reviewed: the user asked for UI correction after failure; real-data acceptance is still BLOCKED | No |
| Free-model UI evaluation, 2026-11-29 | Current TypeScript build; tokenless static preview | `../evidence/static-round9/`; 28 PNGs with visible internal scrollbars, `metrics.json`; `../evidence/night-primary/` | Scroll affordance in short-landscape bounded regions and full text on the configuration select; no third formal round per user instruction | Hy4 flash Free 8/10, HungerG Free 8/10, no High findings; `iceman-contributor-free` required a paid-data-training opt-in and `beam-free` is unavailable in this region, so neither was used; DeepSeek V4.1 Flash is not a free model and was excluded. Not a gate pass. | No |
| Desktop scenario design, 2026-11-29 | Current TypeScript build with explicitly labelled SAMPLE records; desktop only | `../evidence/scenario-design/README.md`; six full-page desktop PNGs at 1280x800 and 1920x1080 | Phone artifacts retained only as environment setup; SAMPLE status badge and line on every capture; user directed desktop-first design | Hy4 flash Free 8/10 and HungerG Free 8/10, no High. Necessary findings: boxed path rows, 1920 dialogue/composer misalignment (Hy4); wide-canvas composition, clipped Trace sequence, truncated session identity (HungerG). Only the wide-canvas item overlaps; three-way consensus unavailable with free models, so no product change implemented under simplicity-first. | No |
| Directive implementation, 2026-11-29 | Current TypeScript build; desktop-first | Re-captured `../evidence/scenario-design/` desktop PNGs | User directed: remove ugly row borders with a permanent guard; move Edit/Brief/Assay switches to the top right without a left rail; copy reference cases completely at pixel level. Implemented: `border:0` on tree and turn rows, `row_border_forbidden` lint rule proven to block a planted violation, top-bar page navigation with single-column shell, and a fidelity section in `../../decisions/apple-interactions.md`. Branding and proprietary assets are still excluded. | Not a review round; no gate pass claimed | No |
| Backend destructive rewrite, 2026-11-29 | Fresh Go backend, no frontend change | `docs/architecture/BACKEND_REWRITE_SPEC.md`, `BACKEND_REWRITE_SPEC.md` decisions in `MERGE_DECISIONS.md`; `internal/kernel/*`, `internal/user/*`, `internal/alt/*`, `cmd/reassay`, `cmd/reassay-b`; legacy trees moved to `.tmp/legacy-*` | User directed full M1-M5 destructive rewrite, two independent implementations A/B, four agents (two writers, two testers), hybrid/mutation/fuzz testing, then merge. Spec defines all routes and B-01..B-21. | Go engineering gates pass, not a visual review round: `go run ./test/lint`, `go vet ./internal/... ./cmd/... ./test/lint`, `./test/run.ps1` (adversarial/fuzz/hybrid all ok), `go run ./test/mut` (14 killed, 0 survived, 0 errors), 11 fuzz targets pass 1s smoke. Merge: A primary path `internal/kernel`/`internal/user`/`cmd/reassay`, B retained independent at `internal/alt`/`cmd/reassay-b`; conflict resolutions in `MERGE_DECISIONS.md`. Real-data runtime acceptance still BLOCKED (no desktop client, no real data, no matching external server). | No |

## Recording rules

- Follow `../../tools/ui-review-loop.md` for capture, hard gates, scorecard, and independent review.
- Require real-data desktop and phone evidence for Edit, Brief, and Assay in every review round.
- Keep user-only sections explicitly blank until the user writes the judgment; do not paraphrase or score taste on the user's behalf.
- A reviewer pass does not fill either user-only section and does not authorize interaction polishing before user confirmation of visual direction.
- Preserve factual provenance and append review history; never invent delivery evidence or claim that a mock operation succeeded.
