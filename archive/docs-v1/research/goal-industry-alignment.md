# Goal ↔ industry reference alignment (design phase)

Updated 2026-11-16. **Reference material; not a decision, not scheduled, not our module tree.**  
Starting from the stress test in [`00-goal.md`](../00-goal.md), this compresses the existing research archive into "which Goal it protects / borrowable structure / explicitly not borrowed". Current mechanism: [`../contract.md`](../contract.md); borrow/not-borrow vocabulary: [`../detail/reference-es.md`](../detail/reference-es.md); ordering: [`../02-priority.md`](../02-priority.md).

Discipline ([`../../research/README.md`](../../research/README.md)): references appear only in "what we took from it", **not** in "what our structure is".

## 1. Overall alignment table

| Reference | Evidence level | Which Goal / constraint it protects | Borrowable structure (how far) | Explicitly not borrowed / which Non-goal it would break |
|---|---|---|---|---|
| **Event Sourcing + CQRS** (Fowler 2005; [Microsoft Learn CQRS](https://learn.microsoft.com/en-us/azure/architecture/patterns/cqrs) / [ES](https://learn.microsoft.com/en-us/azure/architecture/patterns/event-sourcing)) | A | The three-layer structure of the single objective; Non-goal 7 (do not build your own kernel) | `fold/apply`, projections may be dropped, write model = chain, read model = `V`, difference events reversible, multiple time-lines | CloudEvents / Aggregate / Saga / Process Manager / physical read-write DB separation / message middleware (Non-goal 8) |
| **SpiceDB ZedToken / Zanzibar Zookie** | A | Start-point seal under the "reversible is enough" constraint; the comparability precondition of G1 | revision / `at_least_as_fresh` → in-repo `tip` | A whole permission service in the core (G3 / Non-goal 2) |
| **Warp Factories** ([`warp-factories.md`](warp-factories.md)) | A | G1 path isomorphism (history → fixed start point → swap config → compare); the precise gap conjunction | Path-comparison methodology; immutable results; directional statements that return no score | Scoring / pareto / router / self-improvement PR (Non-goal 9); whole-repo code (AGPLv3 + proprietary control plane, G4 / Non-goal 2); projections are currently **not** a comparator (boundary in [`05-entities`](../detail/05-entities.md)) |
| **Kitaru / Shadow / Burr Rewind / Temporal** (same archive) | A/B | G1 comparison: who occupies first divergence, A/A, mid-point forking as a single point | A/A fidelity wording; the literal "first divergence"; the existence of mid-point forking | Evaluation-layer scoring, re-running from the top, DAG/Activity binding, taking a personal project as a dependency (Non-goal 6) |
| **Mainstream nine-vendor trace→dataset→scorer** | A/B | Counterexample: shows that this is not path comparison | — | The entire scorer loop (Non-goal 9 / Feature Restraint) |
| **PenguinHarness** ([`penguin-harness.md`](penguin-harness.md)) | A | G3 minimal core; the "rejections also enter the stream" shape constraint; G4 (no second runtime) | Trace JSONL shape; the pure-rendering surface contract; errors/rejections enter the stream; evolution does not touch the core | Electron / TS / whole-repo SDK / multi-user Server as core deliverable (Non-goal 1–3; second runtime) |
| **TigerBeetle state hash chain** (warp archive methodology) | A | F01 tamper detection; integrity under the reversibility constraint | Step-by-step state hashing, separation of verification from scoring | A specialized DB is not the truth layer (structure, [`00-goal`](../00-goal.md)) |
| **0032 boundaries** (WAL / snapshot / sandbox / YoloFS) | A (in-repo decision) | G4 controlled extension; reversibility constraint | Their respective local uses (ops backup, fencing) | Not instruction-level truth (counter-evidence for Non-goal 6) |
| **Pi / Cordis / mini-swe-agent** ([`../../research/README.md`](../../research/README.md)) | A (source/docs beside the repo) | G3 freedom of construction; the "minimum viable form" | Seam/contract shapes; the reversible-side-effect instance view; the lower bound of "still works with less" | Their package layers are not assembled into our structure ([`0015`](../adr/0015-build-or-reuse.md); a voided precedent) |
| **CNL / formalization** ([`cnl-and-formal-methods.md`](cnl-and-formal-methods.md)) | A/B | Directionally aligned with G3 "auditable declarations" | None—only registers open items ([`open-questions`](../detail/open-questions.md) group I) | Not in the mechanism layer, not a second truth outside the chain, no continuous "CNL rate" (Non-goal 5; [`contract`](../contract.md) §10, I9) |

## 2. Reference conclusions on "projection first"

| Question | Answer given by the references | For this repo |
|---|---|---|
| Is what is missing a feature or a view? | Warp/Kitaru have engineered whole-segment replay but still bind schema/evaluation layers; nobody ships "continue running from derived projections alone" | BUILD call for B4 / F06: [`features-build-reuse.md`](../detail/features-build-reuse.md) §2.3 |
| Should forking be done now? | Fowler already wrote multiple time-lines; it is native to ES | **Capability is not the gap**; ordering and freeze state: [`02-priority`](../02-priority.md) and [`0045`](../adr/0045-projection-first.md) |
| Can a projection serve as a comparator? | Observed object ≠ decider; the comparison domain remains the (path, bytes) first difference | Read-model shape only; the comparator boundary is [`05-entities`](../detail/05-entities.md) and [`0017`](../adr/0017-ab-target.md) |

## 3. Scope not covered here

The following are **outside this research scope** (abstraction first is Non-goal 5):

- Local inference backend selection, CloudEvents adapter layer, K8s control plane compatibility matrix
- CNL grammar selection, TLA+/Lean toolchain adoption (kept open in groups I/A)
- Multi-device sync protocol (Non-goal 11)

If new primary evidence conflicts with the table above, this document and [`../detail/reference-es.md`](../detail/reference-es.md) are descriptive and can be edited; the Goal has only one owner, [`../00-goal.md`](../00-goal.md), and the responsibility split is [`README`](../README.md).

## 4. Interface with BUILD/REUSE

This document only answers "is industry good enough, and how far can we borrow". **Whether to build our own and which cells in the repo are reusable** is not covered here—see [`features-build-reuse.md`](../detail/features-build-reuse.md) §2.5.
