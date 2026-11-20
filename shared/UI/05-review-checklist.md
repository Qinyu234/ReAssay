# 05 — Review checklist

Twelve questions. A screen that fails one does not ship, and the failure is not
argued down to a preference.

## Truth

1. **Can every value on this screen be recomputed from the chain?** If something
   is remembered rather than derived, say what it is and why losing it is free.
2. **Does each badge exist because a fold produced it?** A badge inferred from
   position or from the previous step is a second truth.
3. **Does every enabled control map to exactly one command?** A button that writes
   nothing is worse than a missing button: it teaches the user that the UI lies.

## Hierarchy

4. **What is the single main focus?** If two candidates, one belongs in another
   view.
5. **Is everything else visibly secondary?** Lower contrast, smaller type, no
   frame — if the secondary items need frames to be legible, the layout is wrong.
6. **Does removing any border, shadow or fill make it worse?** If not, remove it.

## Interaction

7. **Is the keyboard path complete?** Every action reachable, focus always
   visible, `Esc` consistent, focus returned on close.
8. **Is the refusal shown as it was written?** No paraphrase, no toast, no
   "something went wrong".
9. **Is empty / blocked / disabled distinguished?** Three states, three
   treatments, each with a reason.

## Body

10. **Does any colour change happen in under ~140ms?** If yes, it is a flash.
11. **Is there anything that animates by itself?** Loops, shimmer, blinking
    carets, pulsing dots: remove, or prove it carries information the user cannot
    get otherwise.
12. **Does reduced motion remove movement while keeping the fade?** Dropping both
    turns a soft switch into a hard cut.

## After it ships

- When a rule here gets broken twice, promote it to a test. The photosensitivity
  rule is tested precisely because it was the easiest to lose in a restyle.
- When a requirement changes, change the table first, then the screen. A screen
  that leads the table means the table is already stale.
