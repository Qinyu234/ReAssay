# ADR-0048 Record shape and collapsing atomization for instruction-level backtest

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

Status: accepted (design constraint; not scheduled for implementation, no code change)

**Split (2026-11-15)**: this document keeps only the decisions, the ownership of the six-step acceptance, and the boundaries; the full current mechanism is in [`../contract.md`](../contract.md) §3–§6, candidate requirements and the six acceptance steps in [`../open-questions.md`](../detail/open-questions.md) §F. The original section numbers are kept as pointers; historical references remain valid.

## Context

On 2026-11-15 the user clarified repeatedly: the backtest unit in this repo is `Command`, and forward/backward are instruction-level; essentially what is stored is snapshots; ports are only trigger/end conditions; nondeterministic collapse is treated as done in one step, and afterwards as a deterministic event. This document states this repo's current basis positively; the program-level backtest analysis of [`0047`](0047-equivalence-and-observation.md) is limited by that document's top scope note to "a path this repo does not take" and is not repeated. The structural authority is still [`0045`](0045-projection-first.md).

## 1. Backtest unit = Command

**Decision**: `apply(c, W)` / `apply(inverse(c), W)` walk backward on the chain prefix to the fork point and forward along the other arm; **no program re-execution**. backtest and A/B are the same instruction-level replay machine, differing only in the prefix/suffix around the fork point; the comparison domain is still the world byte first difference of `trial::first_difference` (`ADR-0017`), with the three prohibitions unchanged. Changing configuration = changing the instruction sequence itself, so the other arm's sequence must be referenceable as an object on the chain. Full text in [`../contract.md`](../contract.md) §3.

## 2–4. Record shape, collapsing atomization, ports (split out)

- §2 per-step before/after fragment snapshots, the price of byte self-sufficiency; the preimage is currently read from disk — the tip/disk consistency assertion is **STOPPED** (trust the OS): [`../contract.md`](../contract.md) §4, [`../open-questions.md`](../detail/open-questions.md) B2.
- §3 collapsing fact atomization, surface-layer events, concurrency keeping only the `seq` total order, **the fork point must come after the collapsing fact**: [`../contract.md`](../contract.md) §5.
- §4 ports = trigger / end conditions, connections = control-flow conditional edges, no data ownership: [`../contract.md`](../contract.md) §6.

## 5. Candidate real requirement: truly delete one message (split out)

Not scheduled, not confirmed. The pain point, the 80% of parts already present in the repo, the two hard constraints, the precise meaning of "truly delete", the **six-step falsifiable acceptance**, the four boundaries and the precise meaning of "the flow can be optimized" are in full in [`../open-questions.md`](../detail/open-questions.md) §F.

## 6. Boundary

Not scheduled, no code change. The A/B strategic freeze, [`0017`](0017-ab-target.md)'s three prohibitions and the [`0038`](0038-delete-render-layer.md) STOP are all not lifted; the [`0045`](0045-projection-first.md) projection cold-start resume acceptance is still the precondition for unsealing. Grammar layer / formal verification / component boundaries see [`../contract.md`](../contract.md) §7–§8 and [`0049`](0049-grammar-and-proof.md).
