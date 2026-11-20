# ADR-0051 A line edit's inverse is anchored by content

Status: accepted
Date: 2026-11-19

## Context

Every instruction stores its forward and its inverse. For line edits the inverse
was a line-addressed `fs.sed_subst`:

```
forward  sed_subst { path, from: 2, to: 2, text: "X" }   // a,X,c
inverse  sed_subst { path, from: 2, to: 2, text: "b" }   // a,b,c
```

That inverse is only correct while nothing else has touched the file. Insert one
line above and the number 2 is now a different line:

```
a,X,c  →  sed -i 1a N  →  a,N,X,c
undo the first edit    →  a,b,X,c     (N is gone, X survived)
```

Measured on 2026-11-19 while reviewing the surface. Nothing reports it: the chain
is intact, each stored pair decodes, `verify` replays forward-then-inverse on the
same line numbers it used before, and both sides agree — on the wrong file.

A line number is a *position*, not an *identity*. Addresses that are positions
cannot be applied later to a document that has moved.

## Decision

1. **Stop addressing the inverse by line number.** Add one instruction kind,
   `fs.sed_restore`, and make it the inverse of every line edit
   (`fs.sed_subst`, `fs.sed_delete`, `fs.sed_insert`):

   | Field | Meaning |
   |---|---|
   | `pre` | the block to write back (newline-terminated; empty = delete the block) |
   | `post` | the block the instruction expects to find now — the edit's post-image |
   | `anchor` | for a pure insertion, the line to hang the block after (empty = file start) |
   | `hint` | 1-based line number, **tie-break between identical blocks only** |

2. **Locate, then rewrite.** Applying a restore finds `post` in the file and
   replaces exactly that block; with `post` empty it inserts after `anchor`. The
   hint is consulted only when the same block occurs more than once, and if the
   hint matches none of the occurrences the restore is refused as ambiguous.

3. **A missing block is a refusal, not a guess.** When `post` is no longer in the
   file the restore fails through the ordinary denial path. Bytes for that block
   no longer exist; picking "the line that is there now" is exactly the bug this
   ADR removes.

4. **Inverses are allowed to grow.** A substitution's inverse now carries both
   blocks; an insertion's inverse is a block instead of a whole-file snapshot.
   Payload size is not a reason to be approximately right.

## Consequences

- Reverting an edit lands on that edit's own lines after unrelated insertions and
  deletions. The witness is `green_undo_of_an_earlier_line_edit_lands_on_its_own_lines`
  in [`tests/workflows.rs`](../../tests/workflows.rs), with unit coverage in
  `src/instruction.rs` for the moved-block case and both refusals.
- `KindSet::standard()` has 12 kinds; chains written before this ADR still decode
  and still replay, because their stored inverses are ordinary instructions that
  keep their old line-addressed meaning.
- An insertion's revert no longer reverts the whole file, so a later unrelated
  write to the same path survives the revert of an earlier insertion.
- Replay (`monitor`) and apply (`instruction`) share one implementation
  (`restore_bytes`), so the in-memory fold and the disk cannot drift apart.
- The remaining gap is unchanged and now explicit: a restore whose block is gone
  refuses. Making that case recoverable would need line identity in the document
  model (a sequence id per line), which is a larger change and is not scheduled.

## Efficiency: correctness first, then measure

The order is fixed by the ruling that produced this ADR: **get the correspondence
exact, then optimise on top of a correct basis** — not "the inverse may grow, so
size does not matter". So the cost was measured instead of assumed. Release
binary, a chain of 200 `sed -i` edits, `verify` (full replay of forward, inverse
and forward again per record):

| File | Edits | `mcp-run` the script | `verify` |
|---|---|---|---|
| 20 lines | 200 | 1 480 ms | 17 ms |
| 2 000 lines | 200 | 1 842 ms | 153 ms |

Same record count, 100× the data, and `verify` grows 9×. Two candidate causes:
the new anchor scan, and the existing per-apply whole-file parse/join/write.
Separating them: the scan is one linear pass comparing a one-line block, while
each apply parses the file into lines, splices, joins and writes it back — and
replay does that **three times per record**. The scan is therefore inside the
noise; the rewrite is the cost, and it was there before this ADR.

Conclusion recorded here rather than acted on: no micro-optimisation was added,
because at 150 ms for 200 edits on a 2 000-line file it is not paid for yet. The
real target is the document model — a rope or a line index instead of
"parse the whole file, splice, render" per edit. That changes the model, not a
loop, so it is registered in [`open-questions`](../detail/open-questions.md) (W11)
and is not scheduled.

## Related

- [`0050`](0050-sed-only-line-edits.md) removed the verbs that duplicated
  `sed -i`; this ADR fixes what those verbs and `sed -i` all shared.
- [R31](../requirements/features.md) states the requirement;
  [`open-questions`](../detail/open-questions.md) group W, item W10, is closed.
