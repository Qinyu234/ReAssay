# ADR-0046 Three views: Edit / Assay / Brief and all records

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

Status: design record → **in delivery** (2026-11-16 user goal: desktop GUI per [`../views.md`](../views.md); the [`0038`](0038-delete-render-layer.md) STOP is lifted for this goal)

**Split (2026-11-15)**: this document keeps only the decision summary and boundaries; the three views' shape, contracts, task definitions, shape conflicts and off-the-shelf parts are in full in [`../views.md`](../views.md), open items in [`../open-questions.md`](../detail/open-questions.md). The original section numbers are kept as pointers; historical references remain valid.

## Context

On 2026-11-15 the user proposed the three foundational views for model collaboration, gave UI references, and ruled "record everything; discard the previous UI design". This ADR records shape and contracts only; it changes no code and schedules nothing. The structural authority is still [`0045`](0045-projection-first.md).

## Decision (summary)

1. **Old UI design not restored**: do not restore git `40ea10b`, do not reuse the 0035/0036/0037 visual language; the three views are a brand-new design, not an evolution of the old drafts. The root reason for discarding is architectural — the old layer's truth lived in CSS and mockups, while the new three views' truth lives only in the chain. External UI design principles are **one fact decided by a human**, injected per version, and must not be made into an automatic scorer.
2. **Three views = three `fold_id`s**: `V = fold(chain, fold_id)`, purely derived, discardable, recomputable, keeping no state of its own; **the UI always has zero local truth**. The difference is "which subset of recoverable information is consumed + which operations are allowed", not "who is looking".
3. **"All records" is a contract**: every observable state transition in the pipeline domain enters the chain and no UI-local state is left behind; the canvas is a projection of `fold(chain)`, and the graph never lands on disk; batch injection into the chain is the data contract from Edit→Assay; a retry is a new record, not an overwrite.
4. **Brief's task = a pipeline with entry / end conditions**, expressed on an n8n node canvas; ports are only trigger / end conditions and do not own data.

## 1–4. Shapes and contracts (split out)

`../views.md` §1 old UI discarded · §2 three-view table · §3 all-records contract · §4 task definition shape, port meaning, shape conflicts and off-the-shelf parts. Full text in [`../views.md`](../views.md).

## 5. Boundaries unchanged

- [`0017`](0017-ab-target.md)'s three prohibitions still hold: no scoring, no declaring a winner, no automatic selection. Assay's centered single-column evidence stream (icon + text) satisfies this automatically; `incomparable` is a first-class state row in the stream, not an error popup.
- [`0038`](0038-delete-render-layer.md) clause 2 STOP: **lifted for this goal** (2026-11-16 goal). The projection cold-start acceptance (F06) has passed; still no restore of the old UI; 0017's three prohibitions still hold.
- The three pipeline compilers of [`0029`](0029-kernel-compilers-draft.md) are still in the frozen group; this ADR does not unfreeze them.

## Open (split out)

The four open items (whether Brief advancement writes the world, how the other arm's instruction sequence is referenced as an object on the chain, disambiguating row-level `Edit` from view `Edit`, merging `Incomparable(Missing[])` with the four-field projection) are in full in [`../open-questions.md`](../detail/open-questions.md) §B, §D.

This ADR changes no code and schedules nothing; the T3 freeze table in [`../02-priority.md`](../02-priority.md) remains valid.
