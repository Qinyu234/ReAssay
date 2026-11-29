# ReAssay UI Review Loop

Status: repeatable evidence, revision, and independent review process.
Use with `modern-ui-benchmark.md` and record outcomes in `../cases/sites/reassay.md`.

## Non-negotiable rules

- Evaluate only desktop and phone. Common laptop and large desktop widths belong to desktop; narrow touch layout belongs to phone. Desktop 200% zoom is an accessibility check, not a separate layout or design target.
- Judge complete pages and the whole-site tone across Edit, Brief, and Assay. Never approve ReAssay from isolated components.
- Use real server-backed data in every round, not only `SAMPLE` markup. A mock state must say `SAMPLE` and cannot prove live behavior, delivery, or mutation success.
- `aesthetic/UI.md` is the user's aesthetic source. Public benchmarks are comparison axes only. Reviewers must not invent the user's taste.
- Scores organize evidence; they never replace the user's language judgment or the three-independent-reviewer gate.
- Obtain user confirmation of visual direction before polishing interactions.

## 1. Establish the review input

1. Identify one build or commit, local run, data snapshot, capture time, browser, theme, and reduced-motion setting.
2. Populate an approved local test run through real ReAssay flows. Include real long content, a populated Session, Workspace history, a Configuration revision, and an existing archived record.
3. Exercise safe real states needed by the pages. Do not fabricate provider delivery evidence or operation success; unavailable states remain not exercised and cannot satisfy their gate.
4. Redact secrets from evidence, not the existence of records. Preserve traceable record IDs, provenance, sequence boundaries, and server state; never capture provider key values.
5. Create an evidence manifest mapping every artifact to build, run, data snapshot, page, state, screen class, and CSS viewport.

## 2. Capture desktop and phone full pages

- Capture at least one common laptop width and one large desktop width, such as 1280x800 and 1920x1080. A large desktop is not an ultra-wide target.
- Capture a narrow touch phone viewport, such as 390x844, with touch emulation and device pixel ratio recorded.
- For each class, capture full-page screenshots of Edit, Brief, and Assay. A viewport crop alone is not a full-page record.
- Include task-relevant expanded and scrolled states. For Brief, capture Dialogue, First-Person Tape, and Lineage Graph as full-page states of one page, not new screen classes.
- Edit evidence must include file selection and per-file traceback context; Assay evidence must include real revision and experiment context. Do not reduce these pages to empty shells.
- Retain the same real data across the page set so whole-site color, radius, softness, emphasis, typography, and density can be compared.
- Record overflow measurements and long-content behavior at both classes and at 200% desktop zoom.

## 3. Collect runtime and accessibility evidence

- Save the complete console log and triage warnings; any error fails the hard gate.
- Save a network record with request status, initiator, and redacted payloads. Investigate failed same-origin requests and any unexpected external request.
- Record `tsc -p web/tsconfig.json` and generated-asset parity. A missing compiler or stale generated output blocks the round.
- Capture the accessibility tree or equivalent names, roles, states, headings, and landmarks for all three pages on both classes.
- Record a manual keyboard-only task flow, visible focus, tab order, skip link, dialog focus trap and return, and no pointer-only action.
- Measure text and essential UI contrast, desktop and phone target sizes, and phone input font sizes.
- Check 200% desktop zoom, long IDs and messages, bounded JSON scrolling, safe-area behavior, and sticky-region focus occlusion.
- Record normal and reduced-motion behavior. Screenshots alone cannot prove focus, motion, announcements, or task completion.
- Use automation where available, but pair it with manual inspection. Missing evidence is recorded as not exercised, never assumed to pass.

## 4. Evaluate hard gates before taste

1. Apply every gate in `modern-ui-benchmark.md` to the complete desktop and phone evidence set.
2. Stop aesthetic scoring on any failed or missing required gate. Fix correctness, provenance, accessibility, and resilience first.
3. Re-run affected evidence and then the complete capture set; do not repair one page while leaving the other two unverified.
4. Verify archived read-only behavior, server-authorized undo visibility, stale/conflict recovery, and no automatic POST retry after ambiguous failure.

## 5. Compare with benchmark axes and write deltas

- Compare facts against `aesthetic/UI.md` first, then use WCAG 2.2, NN/g, Apple HIG, Material 3, GitHub Primer, Vercel guidelines, Linear, and Raycast as supporting axes.
- Cite an artifact for every finding. Separate observed fact, inferred impact, and unresolved question; none is user taste judgment.
- Write a whole-site tone note covering color, radius, softness, emphasis, typography, and density across Edit, Brief, and Assay.
- Use this delta format: severity - page/class/state - observed fact - evidence - governing gate or axis - proposed change - user impact.
- Classify high findings as correctness, data-integrity, security, blocking accessibility, or task failure; medium as material hierarchy, readability, responsive, or recovery failure; low as non-blocking polish.
- Do not write "Why good" or "Why bad" for the user. Keep those case sections untouched until the user supplies language.

## 6. Implement one coherent pass

- Choose one coherent goal for the pass, such as restoring causal hierarchy across all three pages or improving phone disclosure without changing the visual language.
- Change related layout, tokens, typography, and states together; avoid unrelated component restyles or a mixture of benchmark skins.
- Preserve native semantics, server authority, `textContent` rendering, provenance, immutable boundaries, and existing hard gates.
- Record the delta IDs addressed, changed files, and any deliberately deferred finding.
- If visual direction is not yet confirmed by the user, stop after the static direction review. Do not polish interactions first.

## 7. Re-capture and re-evaluate

- Re-run the full desktop and phone matrix for Edit, Brief, and Assay, including Brief's three page states.
- Prefer the same approved data snapshot; if state changed, record the new snapshot and why it is comparable.
- Repeat console, network, accessibility, keyboard, zoom, long-content, archived, and reduced-motion checks.
- Compare new facts with the delta list. A screenshot that merely looks cleaner does not close a functional finding.
- Append the new evidence and outcome to review history; retain earlier rounds rather than overwriting them.

## Compact scorecard

Score each criterion for the complete page set: 0 = absent or contradictory, 1 = partial or inconsistent, 2 = complete and evidenced. A high score on one page cannot hide a failure on another.

| Criterion | Full-credit evidence |
|---|---|
| Real data and provenance | Every page/class uses traceable server records with honest labels and causal boundaries |
| Task completion and state truth | Primary tasks work; pending, archived, stale, failed, and unknown states are not misrepresented |
| Hierarchy and focus | Task order, grouping, primary action, and progressive disclosure are clear across the whole site |
| Typography and readability | Type roles, tabular values, long content, and phone inputs remain legible |
| Semantic color and whole-page tone | Color roles, radius, softness, emphasis, and non-color cues are coherent across all pages |
| Density and continuity | Density serves the task; selection, context, position, and navigation behavior persist |
| Motion and dynamic emphasis | Real events drive restrained emphasis and meaningful motion; decay and reduced motion work |
| Accessibility and keyboard | Native semantics, names, focus, dialog return, contrast, and announcements are verified |
| Desktop and phone fit | Both classes, 200% desktop zoom, touch targets, and bounded content have no blocking layout failure |
| Resilience and runtime hygiene | Console, network, error recovery, polling, and secret handling satisfy the hard gates |

Mandatory threshold: at least 18/20, no zero criterion, and every hard gate passed. Any lower result requires revision and a full new review round. The scorecard does not replace the user's language judgment or the independent gate below.

## Three independent reviewers

Run three separate reviews from distinct initial prompts. Reviewers work independently, do not collaborate, and do not see another reviewer's score or rationale before submitting their own.

1. HungerG: operator and data-integrity prompt covering task truth, provenance, server authority, async states, recovery, and keyboard operation using the real records.
2. Hy4 flash: whole-page visual-system prompt covering hierarchy, typography, semantic color, radius, softness, emphasis, density, and continuity across Edit, Brief, and Assay against `aesthetic/UI.md`; do not invent user taste.
3. DeepSeek V4.1 Flash: accessibility and responsive-interaction prompt covering desktop, phone, 200% zoom, focus, touch, long content, motion, reading order, and equivalent task access.

Each reviewer must inspect the full shared evidence set, not only their named lens, and submit the scorecard, an overall score from 1 to 10 with rationale, findings by severity, evidence references, and any limitations.

The round passes only when all of the following are true:

- All three independent overall scores are at least 9/10.
- Each reviewer's scorecard is at least 18/20 with no zero and all hard gates passed.
- There are zero high and zero medium findings across the three reviews.
- Real-data full-page desktop and phone evidence covers Edit, Brief, and Assay for every reviewer.

No averaging, majority vote, replacing a failed reviewer, or selective re-review is allowed. Any failed condition requires one coherent revision, fresh captures, and a full re-review by all three independent reviewers.

## Exit record

Record the build, TypeScript typecheck and generated-asset parity, run and data snapshot, evidence manifest, gate results, scorecard, delta list, three independent review records, and user visual-direction confirmation status in the ReAssay case. A reviewer pass is not a user aesthetic judgment, and pending user confirmation does not authorize interaction polishing.
