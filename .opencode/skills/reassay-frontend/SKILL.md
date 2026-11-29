---
name: ReAssay Frontend Design and Review
description: Design and audit ReAssay's web client with an intentional visual direction and hard web-interface quality constraints. Use for static visual passes, frontend implementation, and pre-delivery UI review.
---

# ReAssay Frontend Design and Review

Use this skill for any ReAssay UI design or review. Read `docs/architecture/WEB.md`
first. The current visual direction is a proposal, not a final standard.

This project-local skill adapts two mature public references:

- Vercel Web Interface Guidelines: <https://vercel.com/design/guidelines>
- Anthropic frontend-design guidance:
  <https://github.com/anthropics/skills/tree/main/skills/frontend-design>

It is a focused adaptation, not a vendored copy. ReAssay's architecture and
security contracts override stylistic advice.

## 1. Design brief before code

Write an eight-line brief before creating or restyling UI:

1. Audience and primary job.
2. Dominant aesthetic direction, stated precisely.
3. The one memorable quality.
4. Typeface roles and scale.
5. Color roles and contrast strategy.
6. Layout and density strategy.
7. Motion strategy.
8. Accessibility and responsive constraints.

For ReAssay, favor a calm, dense operational instrument over a marketing page.
The memorable quality should come from the ordered context tape and legible
causal evidence, not decorative effects.

Review the brief for generic defaults. Revise any choice that could belong to
any dashboard. Spend boldness in one place; keep the surrounding system quiet.

## 2. Hard interaction constraints

These are release blockers, not suggestions:

- Every flow works with a keyboard and follows WAI-ARIA patterns where needed.
- Focus is always visible, unobscured, and returns correctly after dialogs close.
- Native `<dialog>` traps and restores focus. Escape closes it.
- Hit targets are at least 24px; mobile targets are at least 44px.
- Mobile inputs use at least 16px text to prevent iOS zoom.
- Browser zoom is never disabled.
- Paste is never blocked.
- Navigation uses links/buttons with native semantics, not clickable `div`s.
- Icon-only controls have descriptive accessible names.
- Every input has a real label. Placeholders are examples, not labels.
- Errors appear next to the relevant field and explain recovery.
- Destructive actions require confirmation or safe undo.
- In-flight submit buttons keep their label, show progress, and prevent duplicate
  submission. Session sends reuse an idempotency key for the same request.
- No POST is automatically retried after an ambiguous network failure.
- Loading, empty, sparse, dense, offline, and error states are all designed.
- Status is communicated with text or icons as well as color.
- Long user-generated content wraps/truncates without breaking layout.
- URL state supports refresh, sharing, and Back/Forward where applicable.
- Async updates are announced through a polite live region.
- Motion respects `prefers-reduced-motion`.
- Never use `transition: all`; animate only intended properties.
- Prefer CSS `transform`/`opacity` over layout-triggering properties.
- No autoplay motion longer than five seconds without pause/stop/hide controls.
- Layout uses CSS grid/flex/intrinsic sizing, not frontend measurement.
- Verify only desktop and phone layouts; avoid unwanted scrollbars. Desktop
  200% zoom is an accessibility check, not a third layout.
- Respect safe-area insets and visible focus under sticky regions.
- Dates and numbers use locale-aware formatting; comparisons use tabular numbers.
- Use `…`, curly quotes in prose, and non-breaking spaces for glued units/shortcuts.
- Native Windows `<select>` gets explicit foreground and background colors.
- Dark themes set `color-scheme` and a matching `theme-color` meta value.
- Text meets WCAG AA contrast; prefer APCA as an additional perceptual check.
- Hover, active, and focus states increase contrast rather than reduce it.
- No untrusted API content is rendered with `innerHTML`.

## 3. Aesthetic guardrails

- Choose typefaces deliberately. Do not use generic system/Inter/Roboto/Arial as
  the main visual idea. If offline operation prevents custom fonts, make the
  system stack an explicit utilitarian choice and carry personality through
  scale, spacing, and rhythm instead.
- Use a modular type scale and consistent spacing tokens.
- Avoid purple-on-white gradients, identical rounded cards everywhere, decorative
  glassmorphism, giant icons above headings, stock icon rows, and gradient blobs.
- Do not use all-caps labels, middle-dot metadata strings, or arrows appended to
  every link as default decoration.
- Structural devices must encode real hierarchy or order. Session sequence
  numbers are meaningful; arbitrary "01/02/03" section numbering is not.
- Keep border radii concentric and consistent with hierarchy.
- Use borders and restrained shadows to separate operational regions.
- Avoid gratuitous hover motion. Motion should explain state changes.
- Empty states teach the next action. Errors are specific and calm.
- Button verbs stay consistent from action through confirmation.

## 4. Static visual pass

Before interaction wiring:

1. Produce the design brief.
2. Lock CSS tokens: color, type, space, radius, shadow, motion.
3. Build the layout skeleton with honest sample data.
4. Capture desktop and narrow-viewport screenshots if browser tooling exists.
5. Critique hierarchy, density, contrast, alignment, and text fit.
6. Remove one decorative element that does not serve the brief.
7. Run the mandatory static-direction gate with three independent reviewers:
   HungerG, Hy4 flash, and DeepSeek V4.1 Flash, each from a distinct initial
   prompt. Each scores 1-10 with a rationale and zero high/medium findings.
   Every score must be 9 or higher. Any lower score fails the gate; revise and
   re-review all three. No averaging or majority vote.
8. Get user confirmation on the visual direction before polishing interactions.
   Static-direction approval does not replace the real-data acceptance gate.

Sample data must be labelled as sample. Do not invent provider delivery evidence
or claim an operation succeeded when showing a mock state.

## 5. Pre-delivery review

Read `references/checklist.md` and inspect the changed files. Report findings as
`severity — file:line — rule — concrete user impact`.

Run browser checks when available:

- keyboard-only navigation and dialog focus return;
- desktop and phone layouts, including desktop 200% zoom;
- no console errors or failed same-origin requests;
- stale-send and post-archive read-only behavior;
- reduced-motion mode;
- long content and empty states.

Finish with:

```text
## Blockers
## Improvements
## Verified
## Not exercised
```

A visually pleasing screen does not pass if keyboard access, contrast, state
handling, or security boundaries fail.
