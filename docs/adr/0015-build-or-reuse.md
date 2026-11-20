# ADR-0015 build or reuse decision

> **Amended by [0045](0045-projection-first.md) (2026-11-15)**: the "VM fork / second object store" entries in the STOP list are a historical decision; fork/backtest are native Event Sourcing capabilities (Fowler 2005 multiple time-lines); the current order = project first (`reassay model`), then fork, frozen until the projection passes cold-start resume acceptance; the remaining STOP entries still hold (diff/trace dashboards, orchestration/HITL, second runtime, render layer, etc.).
> ADRs are after-the-fact decision records; the body remains as written.
> **Supplemented by [0046](0046-three-views.md) (2026-11-15)**: Assay/Edit/Brief are recorded separately as a design record under the new definition of "three fold_ids, zero local truth in the UI, everything recorded"; this **does not restore** the old render layer deleted in 0038, and 0038's STOP conditions are not lifted. This line does not change the retraction decision.

Status: accepted

## Context

G1–G4, Non-goal 1/5/6; [`../12-evaluation-criteria.md`](../detail/12-evaluation-criteria.md) (default: don't build). Overlap evidence in the original docs/06–11, see git. User authorization 2026-11-11.

## Decision

**REUSE** (borrow formats/contracts/one-way import; no second runtime, 0006): reversible engine shape, effect barrier, append-only evidence chain, jsonl tear-resistance, content addressing/whiteout, conformance shape, authorization predicate placement (see the 06–11 tables in git history).  
**Placement**: copied contract texts go next to the corresponding module in `*.reuse/` (index [`../../src/REUSE.md`](../../src/REUSE.md)); the implementation stays in the same-named `.rs`.

**BUILD** (only two pieces)  
1. A/B framework: two arms/controlled conditions/traces → `trial` (0014).  
2. Paired counterfactual: first difference, reject ranking → `first_difference`.  

Retract self-building the "registration contract criterion" (violates Non-goal 5/6). `verify_chain`/`prev_hash` **are landed** in `record` (the contract text still sits alongside).

**STOP**: diff/trace **dashboards**, cross-framework schema, orchestration/HITL, VM fork, second object store, feature manifest, **multilingual ports/second runtime**, **Wails**, **Electron**.  
**Not STOP**: language pre-substitution (0033). **Retracted**: Assay/Edit/Brief+Session and the desktop Tauri scaffold — the entire render layer is deleted ([`0038`](0038-delete-render-layer.md)).

The EPOV backbone evolves on the thin `Monitor`/`Engine` (0025/0018), not a separate general-purpose log platform.

## Consequences

The surface converges; A/B target 0017. Subsequent work must pass 12's BUILD burden of proof.
