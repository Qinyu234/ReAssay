# Features: modules, subtasks, built comparison

2026-11-18. Moved down from the original [`features.md`](features.md) §3–§5; the features themselves are in [`features/`](../features/README.md), BUILD / REUSE / STOP in [`features-build-reuse.md`](features-build-reuse.md).

## 3. Modules (by responsibility, no code symbols)

| Module | Responsibility | Features served | Boundary (must not cross) |
|---|---|---|---|
| **M1 record kernel** | append-only, integrity checks, paired records, negative space, bounded observations | F01–F04 | does not interpret business, produce views, or make decisions |
| **M2 derived views** | folding, read-only projection, restorable / incomparable decision | F05–F07 | **read-only**; writes no protected content; the observed object is **not a comparator** |
| **M3 admission and grammar** | static registration, pre-substitution, pure-function decisions over the view | F08–F09 | **before** append; no after-the-fact checks, no dependency on runtime identity tables |
| **M4 protected content and external effects** | `(path, bytes)` protected content, shadow difference merging, derived-surface declaration | F10 | side effects outside protected content are only observed, reversibility not guaranteed |
| **M5 replay and comparison** | monitoring-point selection, mid-point forking, record-level replay, first difference, A/A | F11–F14 | no scoring, no selection, no automatic action; no write-back to records; no "fact collapse" rhetoric |
| **M7 three-view desktop** | Edit／Assay／Brief (build + run); zero UI local truth | F16–F18 | does not restore the old web layer; plan is governed by the port graph |
| **M6 verification and contract** (cross-cutting, not runtime) | feature ID index, turning each "falsifiable acceptance" into an executable test, gates, **full-chain checkpoint validation at task registration** | all + F15 | **does not enter the runtime, adds no abstraction layer** (Non-goal 5); does indexing and criteria only. F15's validation is the gate at the registration entry; the on-chain object shape is provided by M1, and M6 does not build another runtime surface |

**Dependency direction (one-way)**: M1 is the sole truth source; M2 / M3 / M4 / M5 depend one-way on M1; M2 is read-only, M5 depends on M2's projection but does not write back; M6 cross-checks all modules and does not depend on them in reverse. No module may infer truth back from a view.

## 4. Subtasks (each = implementation of a feature group + an acceptance test of the same name)

| Subtask | Module | Features | Depends on | Delivery criteria (development / test) |
|---|---|---|---|---|
| **S1** record chain and integrity | M1 | F01 | — | append + recompute + tamper detection **3 tests** |
| **S2** paired records and undo | M1 | F02 | S1 | undo step by step back to the origin; the chain only grows |
| **S3** negative space and observation | M1 | F03 / F04 | S1 | refusals enter the chain and protected content is unchanged; observations write no protected content |
| **S4** folding and view disposability | M2 | F05 | S1 | delete the cache and recompute identically |
| **S5** read-only projection (**completed** 2026-11-16) | M2 | F06 | S4 | **cold-start continuation is byte-identical**; human-readable / machine-readable from the same source |
| **S6** restorable / incomparable decision (**completed** 2026-11-16) | M2 | F07 | S4 | missing fields → incomparable + missing list; negative case: must not give an approximate conclusion |
| **S7** grammar admission and pure-function decisions | M3 | F08 / F09 | S1 | inexpressible input is refused at the entry point without leaving a refusal record; decisions are replayable |
| **S8** external effect re-expression | M4 | F10 | S1, S7 | all differences are undoable; derived surfaces do not enter protected content |
| **S9** monitoring-point selection | M5 | F11 | S1 | comparable/backtestable only after a human selects monitoring points; no "fact collapse" rhetoric |
| **S13** three-view desktop | M7 | F16–F18 | S5 | Edit／Assay／Brief (Brief build+run); plan port-graph reading |
| **S10** fork / replay / first difference / A-A | M5 | F12–F14 | **S5**, S9 | prefix agreement, first-difference path, A/A 100% before any conclusion |
| **S11** framework gates | M6 | all | — | each feature has an ID, acceptance criteria, corresponding positive/negative cases; **code without an ID does not count as delivery** |
| **S12** task registration and checkpoint validation (**to be developed**) | M6 (shape M1) | F15 | S1 | each of the three criteria has positive/negative cases: declared/actual mismatch must fail and list the missing items; appendonly breakage is detected; scripts outside the protection domain are listed; **code without an ID does not count as delivery** |

**Gate**: `S5 → S10` is a hard dependency—**projection first, then fork**. S10 is **frozen** until S5 passes cold-start continuation acceptance; unfreezing A/B additionally requires the seam shape to cover `emits/records` and remain unbroken (design table [`seam-three-blocks.md`](seam-three-blocks.md); see [`02-priority.md`](../02-priority.md)). This section gives dependencies only; it **does not schedule or unfreeze**.

**Development/test wiring**: subtask IDs are used only for dispatch; acceptance always returns to feature IDs. When adding a capability, first add a page in [`features/`](../features/README.md) (with falsifiable acceptance), then attach it to a subtask in §4, and finally add tests; the order cannot be reversed.

## 5. Built comparison (phase 4: look at the code last)

**One-time inventory snapshot** (2026-11-15; independent read-only search of `src/` `crates/` `tests/` `scripts/` `data/`, no build/test run). **Not continuously updated**; progress remains only in [`../../ROADMAP.md`](../../ROADMAP.md). Status reading: implemented = a clear code path and an executable test; partial = the main body exists but a key cell is missing; not implemented = no hit anywhere in the search; frozen = design frozen, not a capability gap.

### 5.1 Feature status

| ID | Status | Evidence / which cell is missing |
|---|---|---|
| F01 | implemented | append + hash-chain verification + recompute from scratch; tamper-detection test exists |
| F02 | implemented | undo = execute the inverse and append compensation; prefix-equivalence test exists |
| F03 | implemented | refusals enter the chain, protected content unchanged; adversarial test that refusals are recorded |
| F04 | **partial** | reads enter the chain, event replay counts only; missing acceptance for "external observations record only digests and do not rerun side effects" |
| F05 | implemented | rebuild protected content from the chain every time, views persist no state; prefix-replay equivalence test |
| **F06** | **implemented** (2026-11-16) | `reassay model` / `--json`; four fields + static list of verbs without inverse; [`tests/projection_cold_start.rs`](../../tests/projection_cold_start.rs) cold-start continuation |
| F07 | **implemented** (2026-11-16) | `projection::compare` + `reassay compare`; [`tests/projection_compare.rs`](../../tests/projection_compare.rs) |
| F08 | **partial** | verb allowlist and primitive substitution exist; but substitution happens at **execution time**, and illegal shapes still leave refusal records, inconsistent with the acceptance "inexpressible and produces no refusal record" |
| F09 | not implemented | no pure-function decision over the view anywhere; the current one is a static capability table + runtime gate |
| F10 | implemented | shadow difference merging, derived-surface exclusion; test that "build outputs do not enter protected content" |
| F11 | not implemented | no implementation or test of collapse facts / non-resampling after landing on the chain anywhere |
| F12 | frozen | only prefix rebuild and snapshot restoration; mid-point forking + record-level replay not found |
| F13 | implemented | (path, bytes) byte first difference (shortest path) + strict-equality output, zero score; property test over exhaustive small snapshots |
| F14 | frozen | no A/A fidelity / no intervention-free empty replay; the existing "same script lands the same protected content twice" is just a deterministic rerun, not a fidelity baseline |

**Feature count**: implemented 8 · partial 2 · not implemented or frozen 4 (F06/F07 delivered 2026-11-16; the other rows of this snapshot were not re-inventoried).

### 5.2 BUILD list: what has already been built

> **Conclusion (corrected 2026-11-16)**: B4 / B5 / B10 are built; the rest are in the table below. If an unclosed "partial" item involves a conflict or open question, read [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md) before implementing.

| # | Status | Evidence / which cell is missing |
|---|---|---|
| B1 | **partial** | forward/inverse pairing and paired chain writes are built; **the pre-image is computed on the spot from the current disk, not bound to the origin seal** (missing the `fold(tip)` assertion) |
| B2 | **partial** | `(path, bytes)` protected content and the unified record body exist; **SQL goes through an independent execution path and does not enter the main chain**, and the cross FS/SQL unified protocol is not closed |
| B3 | **partial** | refusals entering the chain is built; **the decision as a first-class projection is not built** (same as F09) |
| B4 | **implemented** (2026-11-16) | `Projection::fold` + CLI; cold-start continuation test passes |
| **B5** | **implemented** | (path, bytes) byte first difference + strict verification, zero score zero action; property test exists |
| B6 | **partial** | two arms / first difference / traces exist; **missing the A/A fidelity baseline** |
| B7 | frozen | mid-point forking not found (same as F12) |
| B8 | **partial** | primitive substitution and the compile-time grammar table exist; **substitution happens at execution time**, and illegal shapes still leave refusal records (same as F08) |
| B9 | **not implemented** | collapse fact atomization and "fork point after the fact" have no implementation anywhere |
| B10 | **implemented** (same as F07) | `Incomparable(Missing[])`; no approximation |

**BUILD count**: built 3 · partial 5 · not built / frozen 2 (B4/B10 delivered 2026-11-16; the other rows of this snapshot were not re-inventoried).

### 5.3 Four key points

1. **F06 = B4 was completed on 2026-11-16** (`src/projection.rs` + `model` CLI + cold-start continuation). Still do not confuse it with the `crates/reassay-model` sidecar (pricing / completion / tool CLI)—that is not the projection.
2. **The three "partial" spots are the same kind of gap, not three bugs** (reading at inventory time): B1 lacks pre-image binding to `fold(tip)`; B8 lacks "grammar-layer inexpressibility ⇒ no refusal record"; B2 lacks a cross FS/SQL unified protocol ([`0032`](../adr/0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md)). **User ruling after the inventory**: B1／B2 tip assertion → **STOP** (trust the OS); B8／F08 → `admit_compiled` already BUILD (does not write denial). Authority in [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md); this snapshot's table rows are not re-inventoried.
3. **F09**: zero hits at inventory time; afterwards the **path×op preset** was BUILT (`src/acl.rs`); complete `can(op,V)` connected to the Engine is still deferred. F14 still has zero hits. F07 advanced this cut ([`0046`](../adr/0046-three-views.md) open item ④).
4. **Of the two BUILD blocks judged by 0015, only one is complete**: first difference (B5) is built with property tests; the two-arm framework (B6) only reaches "partial", missing the A/A fidelity baseline.

### 5.4 Usage boundaries of the inventory conclusions

- **Do not write back to feature pages or module tables**: design first, current state second; after seeing the current state also **do not change the design because code exists**—this is exactly the discipline of "the open side completely ignores existing code", to avoid being anchored by the status quo. **This constraint applies only to the inventory results**; design changes from new user requirements (F15 / B11 / S12 and the ES+CQRS reading correction) go through the proper path of "register the feature first, then derive subtasks", are not anchoring by the status quo, and do not change this snapshot's counts and conclusions.
- **Do not reorder, do not unfreeze**: ordering is still only in [`02-priority.md`](../02-priority.md); the `S5 → S10` gate does not move because of inventory results.
- The inventory serves only two purposes: ① identify **what does not need to be built again** (F01/F02/F03/F05/F10/F13 and B5); ② locate where the real subtask effort lands: **S5 (F06/B4), S6 (F07/B10), the grammar-layer gap in S7, S9 (F11/B9), S10 (F12/F14/B6/B7)**.
- Built items are **not exempt from tests**: per [`features/README.md`](../features/README.md) §0 item 5, each feature's positive/negative cases must still align by ID; existing code without tests tied to a feature ID goes into the M6 fill-in list.
