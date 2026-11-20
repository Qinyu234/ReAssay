# ADR-0041 The instant of an atomic call, commutativity, and call id

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

- Status: accepted
- Date: 2026-11-14
- Related: ADR-0030 (Kernel meta registry), ADR-0039 (plan is only a match), ADR-0019 (events and instructions in one stream)

## Problem

An instruction is not one thing but two layers: an **outer instruction** is split into several calls of **registered atomic capabilities**, entering a pending-execution table.
Under concurrency "ideal" and "actual" do not match:

- the ideal instant of an atom = the instant the instruction is **issued**;
- with `if`/hook, the ideal instant = the instant it is **enabled** (the guard first becomes true);
- after being blocked and released, the ideal instant = the instant the block is lifted.

If execution is later than the ideal instant, someone "absorbs" that delay into the correctness criterion — which is exactly what must be rejected.

## Decision

**1. call id is assigned at decomposition time, not the seq on the chain.**
`plan_id → {call_id}` is stored as a set, not a range: out-of-order and insertion are the norm.
seq joins only at **table assembly**; a chain record is not the identity of a call, only evidence that it was executed.
The pending table is stored by **execution order**, so logical order and execution order being inconsistent is **acceptable** — we have at least two HLCs.

**2. forward includes failure.**
A call, success or failure, produces a forward (failure = "world unchanged + one denial"), so every call always has a forward/inverse pair, and the mapping layer needs no special case for failure. **Failure also counts as forward.**

**3. Concurrency correctness is judged by "does swapping change the result".**
The crudest and most reliable method: for two calls compute both orders

```
forward(a) ∘ forward(b)   ==?   forward(b) ∘ forward(a)
```

Equal ⇒ order is free, no constraint needed; unequal ⇒ must order by ideal instant (τ).
The statically decidable part becomes a **commutativity table** (kind × whether paths intersect): writes to different paths, reads versus anything, `mkdir` versus writing a file… all commute; write/delete/modify on the same path must be checked dynamically (actually compute once with the preimage).

**4. Two clocks in the table.**
Execution order (append order) and logical order (τ, HLC). The table is assembled by execution order; correctness checks compare by τ: for every **non-commuting** pair, execution order must agree with τ order, otherwise it is a concurrency error.

## Consequences

- Every call needs the two fields `τ` and `call_id`; neither **enters the world**, both enter only the pending/mapping tables.
- `if`'s τ is "the instant the guard first became true", while we are currently lazy (evaluate at execution time).
  The correct answer is to derive the first-true seq from chain replay rather than record it — τ is derivable.
- The commutativity table must be maintained: a new kind must declare what it commutes with. An omitted declaration defaults to "non-commuting" (conservative).

## Rejected

- **Global serialization**: correctness is the easiest to obtain, at the cost of zero concurrency benefit, and it conflicts with the "at least two HLCs" design.
- **Execution order only**: out-of-order is itself legal, and execution order cannot distinguish "legal out-of-order" from "wrong out-of-order".
- **Record τ into the chain**: the chain is the record of the reversible world; a clock is not part of the world, and recording it would require defining its inverse.

## Open

- The initial content of the commutativity table (which kind pairs, by intersecting or disjoint paths).
- The details of the derivation algorithm for `τ` on `if` (which world changes count as "making the predicate true").

## Refinement

Division of labor between the grammar layer and the atom layer, the concrete commutative check, and the criterion for bouncing the irreversible, see [`0041a`](0041a-grammar-vs-atoms.md).
