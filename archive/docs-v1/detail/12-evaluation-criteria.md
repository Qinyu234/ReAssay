# Evaluation criteria: constraint thinking

Updated 2026-11-15. This document is the sole authority for evaluation criteria; it **does not change the goals / gate of [`00-goal.md`](../00-goal.md) or [`../ROADMAP.md`](../../ROADMAP.md)**. The three-layer abstraction and `can(op,V)` reading are in [`contract.md`](../contract.md) §1.

## Background and positioning

First principles in [`01-prd.md`](01-prd.md): **Fast · Trial and Error · From Zero**.

- **Fast**: the smaller the decision surface, the faster.
- **Trial and Error**: trial and error must happen in a bounded, comparable, undoable space.
- **From Zero**: do not inherit the architecture and runtime of existing Agent Frameworks.

**Feature Restraint**: a suppression rule akin to an anti-goal—goals must not be achieved at the cost of expanding the feature surface, dependency surface, or abstraction layers. G3 is a result, not a definition.

**Deletion first**: delete by default rather than refactor; deletion requires a recoverable snapshot beforehand. `trial::snapshot` is the pivot for comparison and rollback.

## A1

A1 = **the key constraint itself** (stated as a restriction, decidable at the entry point):

| | Capability thinking (old) | Constraint thinking (new) |
|---|---|---|
| Question | which capabilities to possess | what the system must refuse |
| Default | BUILD | **do not build**; BUILD must show which constraint it upholds |
| Evaluation | coverage, gaps | refusal surface, surface monotonicity, constructiveness |

Specific constraint items are decided in place by each ADR; no separate list is kept.

## Six criteria

| Criterion | Test | When violated |
|---|---|---|
| **Refuse at the entry point** | fail-closed before execution, refusals auditable | catching it afterwards = not constrained |
| **Surface monotonicity** | features / dependencies / abstractions / visible area do not grow | growth requires G1 two-arm evidence (see ADR-0017) |
| **Constructiveness** | static / grammar / type-level | heuristics are not replayable |
| **From Zero** | borrow only format / contract / one-way import | violates From Zero and ADR-0006 |
| **Trial-and-error first** | build as little self-made machinery as possible to reach a comparable result | violates Fast |
| **Decidable transitions** | no irreversible transition outside the chain | must be sealed off |

**Qualification**: `can(op,V)` must be a pure function and its revision pinned by `tip`; otherwise "constructiveness" and "refuse at the entry point" fail for permissions. Permission = `can(op,V)`, not a static property of a component ([`adr/0045`](../adr/0045-projection-first.md)).

## Growth law

Classify any candidate feature in one minute into three categories; **if it fits none, it is out of scope, not "do it later"**:

| Category | Test |
|---|---|
| ① New record shape | does it write protected content? what is the inverse? no inverse → only the dangerous gate, or emit an event only |
| ② New derived view | writes no protected content; must be recomputable from the chain as a pure function; must not store state of its own |
| ③ Neither | do not do it |

The basis is **not** the `Role` rights table (the four roles / `Rights` of [`0044`](../adr/0044-registration-is-a-role.md) have degraded to an **entry identity check** and are no longer a permission source), but the three-layer abstraction (record → `V = fold(chain)` → operation) and `can(op,V)`; permission decisions must be statically decidable at the entry point. "What each component belongs to, what the registration conditions are" need not be answered.

The three layers are the standard **Event Sourcing + CQRS** kernel, not self-invented; the only self-made cell = `denial` entering the chain + `can(op,V)` as a first-class projection on the chain. Definitions in [`contract.md`](../contract.md) §1; the read/write separation reading in [`reference-es.md`](reference-es.md) §0; the borrow / don't-borrow list and the basis for "forking / backtest are native ES capabilities" in §2 of the same document.

## Scope of the three prohibitions

The three prohibitions (no scoring / no win-loss / no automatic selection) apply only at the A/B target layer of [`adr/0017`](../adr/0017-ab-target.md), **not to system positioning**, and must not be extrapolated. Scoring is an adaptable layer; the only presets are billing and time.

## Verification

G1's A/B simultaneously tests whether the constraints hold. For build / reuse see [`adr/0015`](../adr/0015-build-or-reuse.md); for the A/B target see [`adr/0017`](../adr/0017-ab-target.md). **A/B is currently strategically frozen; projection first see [`adr/0045`](../adr/0045-projection-first.md)**.
