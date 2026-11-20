# F31 An earlier edit reverts onto its own lines

| 依赖 | 相关 |
|---|---|
| F02 | [`05-entities.md`](../detail/05-entities.md) |

## 能力 · Capability

A line edit stores a forward/inverse pair. The forward names the line numbers it
touches; the inverse has to undo them **later**, when other instructions may have
inserted or removed lines above. Line numbers are a position in a file, not an
identity of content, so an inverse addressed by line number lands wherever that
number happens to point now: revert an edit to line 2 after inserting a line at
the top, and the revert overwrites the line that arrived in between — silently,
with `verify` still green on both sides.

The fix is to stop treating the line number as an address. The inverse of a line
edit is a **block restore**: it carries the lines to write back (`pre`), the
lines it expects to find now (`post`, the post-image of the edit), and — for a
pure insertion — the line to hang the block after. Applying it locates `post` in
the file and rewrites exactly there. When `post` no longer exists, the restore
refuses and the refusal goes through the ordinary denial path, because a file
that no longer contains those lines is a different world, and guessing which line
was meant is how the wrong-line overwrite happened in the first place.

The line number survives only as a **hint** used to break a tie between several
identical blocks. It is never the address, so it cannot by itself move a revert
onto someone else's line.

This makes inverses larger: a substitution's inverse now carries the replaced
text and the replacing text, and an insertion's inverse is a block instead of a
whole-file snapshot. Size is not the axis this was decided on. The order is
**exactness first, then speed on top of it**: the correspondence is what has to
be right, and the cost of it is measured rather than assumed — 200 edits replayed
in 17 ms on a 20-line file and 153 ms on a 2 000-line file, with the anchor scan
inside the noise and the existing whole-file rewrite dominating. The measured
optimisation target is registered as W11 in
[`open-questions`](../detail/open-questions.md); it is not this page's job to
chase it at the price of the anchor.

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: edit line 2, insert a line above it, revert the edit → the
  inserted line is still there and line 2 of the edit is back in its own place.
- **Positive ②**: the same sequence leaves `verify` reporting `matched=true`;
  the replay of forward-then-inverse still returns to the prior bytes.
- **Positive ③**: the inverse of a substitution is a `fs.sed_restore` carrying
  both blocks, not a `fs.sed_subst` addressed by line number.
- **Negative ④**: address the block that is no longer in the file → the restore
  fails with `NotFound` and the world is untouched; no line is overwritten.
- **Negative ⑤**: two identical blocks and a hint that matches neither → the
  restore fails as ambiguous instead of picking one.

需求：[R31](../requirements/features.md)
