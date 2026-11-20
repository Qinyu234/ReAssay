# 01 — Principles

Seven rules. Each one is written so that violating it is visible, not a matter of
taste.

## P1. The interface owns no truth

`V = fold(chain)`. Every panel, badge, list and canvas is recomputed from records.
Nothing that a user could disagree with is stored in the UI: no cached status, no
"last seen" copy, no local "current project" that survives a restart.

Two questions decide whether a value may live in the UI:

- If the app restarts, can this be recomputed exactly? If yes, it does not belong
  in the UI. If no, it belongs in the chain.
- If two windows showed this value, could they disagree? If yes, it is truth, not
  view state.

Pure **view state** is allowed and expected: which folders are expanded, which
row has focus, how wide a column is. The test is that losing it costs nothing —
a reload may reset it.

## P2. If it cannot be recomputed, it must be recorded

Annotations, decisions, retries, denials, approvals: record them. A retry is a new
record, never an overwrite; without the previous attempt's id, "the same task ran
twice" and "two different tasks" become indistinguishable.

## P3. One main focus per screen

A viewport has one primary focus. Everything else is secondary by construction:
lower contrast, smaller type, no border. If two things compete, one of them is in
the wrong view.

Corollary: no dashboards on first load. A screen that shows twelve numbers shows
none of them.

## P4. Colour is a signal, not decoration

The palette is near-neutral by default. A colour enters only when it distinguishes
something a user must act on, and when you add one you must be able to say which
decision it serves. Two accent colours compete; three is a theme, not a signal.

## P5. Motion points, it does not perform

Motion is used where a change must be *noticed*: a card sliding in because the
user asked for it, a chevron rotating because a folder opened. Nothing loops.
Nothing animates to look alive. A still screen is the normal state.

## P6. No scores, no winners, no automatic selection

The interface reports evidence: what was restored, what differs first, what was
refused and why. It never ranks two attempts, never picks a winner, never scores a
design. A/B comparison is a human act fed by evidence.

This is the rule most likely to be violated by accident — a "best match" sort, a
green check that implies approval, a percentage. Resist it.

## P7. Accessibility is a constraint

Contrast, focus visibility, keyboard operability and photosensitivity are not
preferences to trade against aesthetics. The photosensitivity rule has its own
section ([04](04-visual-language.md#photosensitivity--a-hard-rule)) because it is
the one that gets lost in restyles.

## Anti-patterns

Observed in the wild, each with the reason it fails here:

| Anti-pattern | Why it fails |
|---|---|
| Card everything: border + shadow + radius on every group | Frames add hierarchy where there is none; the eye reads ten boxes as ten equal things |
| Gradient hero + indigo/terracotta default | A theme chosen before the product; the accent stops meaning anything |
| Newspaper density: everything 12px, four columns, no air | Density is not information; it is what happens when hierarchy is missing |
| Glow, stacked shadows, pill radius on everything | Three ways of saying "look here" at once says nothing |
| Toast for a refusal | A refusal is a chain record with a reason; a toast is an unfalsifiable claim that vanishes |
| Optimistic UI that "will sync later" | Later never comes; the screen and the fold diverge silently |
| Disabled button with no explanation | Reads as a bug. Disable only with a visible reason, or remove it |
| Skeleton shimmer loops | Motion with no message, plus a flash source |
| Auto-save indicator invented on the client | Save either appended a record or it did not; show the seq, not a vibe |
