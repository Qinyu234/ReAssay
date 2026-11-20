# 02 — Layout

Three views, three columns, one card surface. The layout is deliberately boring:
the interesting part of this product is what the panels *derive*, not how they are
arranged.

## The three views

Each view is a different projection of the same chain — not a mode of one screen.

| View | Question it answers | Column 1 | Column 2 | Column 3 |
|---|---|---|---|---|
| **Edit** | What am I changing? | Path tree + references | Editor for one file | Margin notes (derived) |
| **Assay** | What actually happened? | Evidence stream | — | One read-only side panel |
| **Brief** | What is designed, and where is it stuck? | Design rail (requirements, gates) | Port-graph canvas | Blockages |

Rules that hold across all three:

- No view reads another view's state. All three fold the same chain, so switching
  views is a re-derivation, never a transfer.
- No view is the "real" one. Edit is where records are created; it is not more
  authoritative than the fold.
- A view may be empty. Empty means "the chain has nothing here", stated plainly,
  not hidden behind a placeholder graphic.

## Three columns

Fixed side columns, elastic centre. The centre is the only column that grows.

```text
Edit    260px | 1fr | 300px
Brief   300px | 1fr | 320px
```

Why fixed sides: side columns hold lists whose rows do not improve with width, and
an elastic centre keeps the reading measure stable. Why 260–320: wide enough for a
nested path or a requirement sentence at 12–13px, narrow enough to leave the centre
dominant at 1280px.

The left column scrolls as one unit (tree **then** references), not as two
independent scrollers fighting for height.

## The card surface

One surface, on demand, from the right edge.

- **One at a time.** Opening another card replaces it; there is no stack to get
  lost in.
- **It overlays the right column**, it does not reflow the page. Nothing jumps when
  a card opens.
- **380px wide, full height below the top bar**, slides in over 160ms (dropped
  under reduced motion — see [04](04-visual-language.md)).
- **Anatomy**: kind chip → title → close, then a scrollable body, then a footer of
  actions. The footer never scrolls away.
- **Dialogue semantics, not a modal**: `role="dialog"`, `aria-modal="false"`. The
  rest of the screen stays live; the card is a workspace, not an interruption.

When to use it: an interaction with a decision in it (choose an option, grant a
right, run something, inspect one record). When **not** to use it: anything that
is merely information — that belongs in a column, inline with what it describes.

## What each column may not do

| Column | May not |
|---|---|
| Left | Hold the only copy of a selection the other columns need |
| Centre | Be the place where truth is assembled by hand (no drag-to-build state that only exists on screen) |
| Right | Be decorative. If a rail has no derivable content, drop the rail and give the centre the width |

## Density

- Row height 22px for trees and lists; 8px of indent per tree level.
- Body text 13–14px, labels 11–12px uppercase with letter-spacing, mono only for
  paths, hashes, ids and payloads.
- Vertical rhythm from a 4px base; section gaps 12/16/24.
- Hairlines (1px) instead of shadows to separate columns. One shadow exists in the
  product, on the card surface, because the card floats above content.
