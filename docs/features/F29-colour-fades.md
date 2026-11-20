# F29 Colour fades, never flashes

| 依赖 | 相关 |
|---|---|
| F18 | [`views.md`](../views.md) §2 |

## 能力 · Capability

A state switch is a fade, not a cut. The rule exists for one reason that is not
aesthetic: abrupt high-contrast changes are a photosensitive-seizure trigger, and
"gentle" is the first thing a later restyle throws away. So three properties are
pinned in the stylesheet and watched by a test.

1. **Nothing animates by itself.** No `@keyframes`, no `animation:` declaration.
   A loop is the usual home of a flash, so the stylesheet has none at all.
2. **Colour moves slowly.** `background-color`, `border-color` and `color` are
   listed in one fade rule at 140ms — roughly seven changes per second at the
   extreme, and never a step so short that it reads as a blink.
3. **Reduced motion removes movement, not the fade.** Under
   `prefers-reduced-motion: reduce` the card stops sliding and the tree twisty
   stops rotating, but the colour fade stays: dropping the fade too would turn a
   gentle switch back into a hard cut, which is the opposite of the goal.

The whole rule is one commented block at the end of `desktop/src/styles.css`;
the authority is [R29](../requirements/features.md), not the comment.

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: the stylesheet contains no `@keyframes` and no `animation:`
  (comments are stripped first, so a comment that mentions the word does not
  count as a declaration).
- **Positive ②**: every `NNNms` duration in the stylesheet is ≥ 120ms.
- **Positive ③**: `background-color 140ms`, `border-color 140ms` and
  `color 140ms` all appear — the three colour properties fade.
- **Positive ④**: the `prefers-reduced-motion: reduce` branch contains no
  `transform` and does contain `background-color`.
- **Negative ⑤**: change one duration to `80ms` → the witness goes red.
- **Negative ⑥**: add `animation: blink 400ms infinite` → the witness goes red.

需求：[R29](../requirements/features.md)
