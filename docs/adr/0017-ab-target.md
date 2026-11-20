# ADR-0017 A/B testing target

> **Terminology note (2026-11-16)**: historical terms in the body (e.g. world / 「世界」 / 「指令」 / 「记录→视图→操作」) are preserved as-is. Current narration follows the §0 banned-term list and canonical-term column of [../reference-es.md](../detail/reference-es.md); for the actual mechanism see [../contract.md](../contract.md).

> **Amended by [0045](0045-projection-first.md) (2026-11-15)**: the three prohibitions (no scoring / no win-lose / no automatic ranking) were once extrapolated into the system's positioning → they are valid only at this document's A/B target layer and must not be extrapolated; scoring is an adaptable layer (presets are billing and time only).
> A/B is now a strategic freeze; the precondition for unfreezing = projection.
> ADRs are after-the-fact decision records; the body remains as written.

Status: accepted

## Context

Basis: G1 (A/B Testing First), G2, Non-goal 1 / 4 / 5; [`../12-evaluation-criteria.md`](../detail/12-evaluation-criteria.md); runtime artifacts ADR-0014 / 0015 / 0016. Process evidence (original docs/06–11, ADR-0005) has been deleted from the working tree; the conclusions are absorbed here. "What is compared" must be pinned down, so that A/B does not degrade into ranking or a capability-checklist contest.

## Decision

1. **Experiment object**: two **scripted work strategies** (`agent` scripts) on the same seed subtree. A strategy = ordered `write` / `delete` / `read` lines; not a model, not a UI, not a new instruction kind.
2. **Controlled conditions (invariants)**: the same initial world bytes; the same `Engine` and registry surface; single machine; no outbound model. Only **one** variable may change = the left/right script contents.
3. **Observations**: `trial`'s first difference (path + whether it exists on both sides) and both sides' `verify matched`. Each arm's `checkpoint` name may be attached so that `restore` can re-verify. Historical keywords/intervals = **assemble SQL on the spot** against `log_record`, do not pile up preset queries; the full `for timeline { grep/glob }` waits until real A/B scenarios exist. **Forbidden**: scoring, win/lose, automatic ranking.
4. **When it is mandatory**: any capability surface / dependency surface / visible-area expansion proposed for the mainline must have at least one two-arm record conforming to the above before merge; surface reductions also leave a trace.
5. **First campaign AB0 (write in place vs write new and delete old)**  
   - Seed: `note.txt` = `v1`  
   - Left: `write note.txt v2`  
   - Right: `write note.new v2` then `delete note.txt`  
   - Expectation: `trial` gives the first difference (not a ranking); both arms can `checkpoint`→perturb→`restore` back to the arm-end world.

## Consequences

- Benefit: G1 has an executable target; aligned with the existing `agent` / `checkpoint` / `trial`; the surface does not grow.
- Cost: does not cover model strategies or tool-ecosystem comparison; AB0 only verifies "strategies are separable + retractable", and does not claim that any way of updating files is better.
- Coverage: original ADR-0005's "capability growth A/B first" is folded into decision item 4; old text in git history.
