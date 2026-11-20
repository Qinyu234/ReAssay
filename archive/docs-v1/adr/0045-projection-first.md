# 0045 Record → view → operation: projection first

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

- Status: accepted
- Date: 2026-11-15
- Related: [`0025`](0025-append-only-log-epov.md) (EPOV) · [`0044`](0044-registration-is-a-role.md) (registration = declaring a role) · [`0017`](0017-ab-target.md) (A/B bullseye) · [`0014`](0014-two-arm-trial-slice.md) · [`0043`](0043-reversibility-model-boundary.md) · [`12`](../detail/12-evaluation-criteria.md) (A1) · [`research/warp-factories.md (v3 archived conclusion version)`](../research/warp-factories.md)

**Split (2026-11-15)**: this document keeps only decisions and acceptance. The current mechanism is in [`../contract.md`](../contract.md), the standard comparison and component wiring in [`../reference-es.md`](../detail/reference-es.md), open items in [`../open-questions.md`](../detail/open-questions.md). The original §8 / §9 section numbers are kept as pointers, and historical references to them remain valid.

## Problem

Looking at backtest and A/B test, what is missing is not features but **a view**: what the kernel produces every day is complete (world, instructions and inverses, denials, reads, events, tip hash) but scattered across `Engine` / `machine` / `plan` / `capability` / `monitor`, with no single place putting them together. Every added feature first requires rebuilding "what exists now" in your head, and the rebuilt result differs each time → no demand signal, only imagination. At the same time, the previous round treated "what each component belongs to, what the registration conditions are" as an open problem — the wrong direction.

## Decision

### 1. Three-layer abstraction (the user's basis; this document is authoritative)

**Decision**: append-only records are the only truth; the view `V = fold(chain)` is purely derived; permission is decided by `can(op, V)`; `Role`/`Rights` from [`ADR-0044`](0044-registration-is-a-role.md) degrade to an **entry identity check**, no longer a permission source; registration conditions need not answer "what a component belongs to". The three prohibitions still hold only at the [`0017`](0017-ab-target.md) bullseye layer.

The definition table, corollaries, borrow / do-not-borrow list and terminology warning are in [`../contract.md`](../contract.md) §1 and [`../reference-es.md`](../detail/reference-es.md). **This ADR is still the current structural authority**; related entries in historical ADRs defer to this document.

### 2. Withdraw the previous round's skeleton

Withdraw "expand `Service` into a `(endpoint, role, closed set of permitted output shapes)` triple + six rejection items" — it still pins permission to a **static declaration at registration time**, conflicting with §1. This round **does not change `Service`, does not introduce a trait, does not add an enum** (`0044` item 5, Non-goal 5).

### 3. `reassay model`: a read-only projection, fields trimmed by "can it support one `can(op,V)` decision"

The criterion is not "looks intuitive" but "can this field let the next operation be decided". All purely function-derived, no new state is written.

| Field | Source | Verdict |
|---|---|---|
| `tip` | last `seq` + `hash` | **keep**. Under "records are the primary abstraction", **the starting seal is `tip`, not the world hash** — two different chains can have the same world |
| `world` | `reconstruct_world_through` / `replay_internal_state` | **keep, but it must provide paths + content-addressability** (or be recomputable from the chain), not just the first 16 hex of `sha256`; otherwise cold-start resume cannot "pick the file built by the first script segment" |
| `verbs` | `surface_verbs()` / `FS_VERBS` / `registry::TOOLS` + `Command::inverse` | **keep**. Note that `inverse(&self, &FsWorkspace) -> io::Result<Self>` depends on the current world and returns `Result` rather than `Option`, so it must be evaluated with `V.world` |
| `denials` | `DENIAL` rows + `query_log(from_seq,to_seq)` | **keep**. Negative space is part of the model; it is also where the Warp support violation "report only incomparables, no simulator completion" lands |
| `plans` | — | **cut**. `decision` events are no longer written (see `04b`), `EventKind::Decision` only counts, the `plan.rs` decomposer is not landed, τ/ordinal has no data source. Filling it in equals building imagination first |
| `irreversible` | `inverse` shape | **downgrade** to "a static list of verbs without an inverse"; must not claim "which past actions cannot be undone" — that requires per-record judgment on the chain, and there is no such semantics now |

Two outputs: a human-readable text tree by default, `--json` for machines. Same source, not one implementation each.

### 4. Permissions do not wire into runtime this round

`model --json` only outputs "each op decidable / undecidable under the current `V`"; it **does not replace** the `emit_instruction` gate in `kernel/event.rs` and does not extend `Engine`. Decide whether to wire `can(op,V)` into the entry after the projection passes acceptance.

### 5. Acceptance (single, falsifiable)

**Cold-start resume**: run a script segment → kill the process → keep only the chain → a new process renders `model` → continue the next step **using only the information in the projection** → the final world is **byte-for-byte identical** to running to the end in a single process.

The repo already has `tests/replay_undo_equiv.rs`, `copy_workspace_at`, and strict equality `verify`; this elevates existing acceptance to a "projection loop", not building from zero. If it fails, the gap is concrete (a missing read event, a wrong inverse, content not addressable); if it passes, "the model grows out of the kernel" is more than a feeling.

### 6. Order and freezing

**Projection first, then fork.** Before that: B of the Warp investigation (amend `0014`/`0015` to make backtest the core) is **frozen**; A/B stays strategically frozen (architecture too dynamic, vendor extreme changes); the syllogism seam shape and multi-model/multi-person expansion come after the projection — with the grammar undecided, concurrency judgment (independence relation) has no basis.

### 7. Warp compatibility: no code pull, not wired for now

Do not pull Warp code: this repo is MIT (`LICENSE`), its Terminal is AGPLv3 and the control plane proprietary; and the control plane is tied to K8s/containers/real machines, structurally conflicting with a single-machine kernel. Only one compatibility direction remains — treat ReAssay as the factory's **verification handle**, returning `(chain, first-difference, verify matched)`, not scores, and not touching Scorer / router / self-improvement. **But revisit after projection acceptance**: current `mcp.rs` is the request surface, the first difference is still in `trial::first_difference` (comparing `Option<&Vec<u8>>` of `BTreeMap<String, Vec<u8>>`), and `verify matched` requires strict equality — **the projection is a derived observable and must not serve as a comparator**, otherwise observation and judgment blur into one layer.

## Consequences

- Benefit: the demand signal changes from "imagination" to "which cell is missing in the projection"; permission, A/B and backtest unify into the three layers `fold → V → can`; no new runtime surface.
- Cost: the `plans` and "irreversible already happened" cells stay empty this round — deliberate blank, not omission.
- Boundary: this ADR fixes only shape and trimming, **it contains no implementation**; starting `reassay model` is counted separately.
- Void: the previous round's "`Service` triple + six rejection items" skeleton; the Warp three-way choice does not apply before the projection lands.
- This ADR is the current structural authority; related entries in the historical ADRs below defer to this document.

## 8. Standard abstraction comparison (split out)

Full text in [`../reference-es.md`](../detail/reference-es.md) §0–§3. **The three layers of §1 are not invented; they are the standard core of Event Sourcing + CQRS; there is no need to build your own. Only one cell has no standard** — `denial` entering the chain + `can(op,V)` itself as a first-class projection. The most serious same-name-antonym in the repo is `Command` ≈ standard Event: **borrow the structure, not the noun**. This section originally said "do not borrow the CQRS dual model (unnecessary for a single machine)", now withdrawn per the 2026-11-15 user basis: CQRS's separation of read and write models over a single data store is foundational level, and this repo's write-side append / read-side `fold` is exactly that shape; basis in [`../reference-es.md`](../detail/reference-es.md) §0.

## 9. Standard ES parts ↔ in-repo components (split out)

Full text and the wiring status table are in [`../reference-es.md`](../detail/reference-es.md) §4. Two judgments unchanged: ① the `stream` boundary is carried by compile + SQL storage relations; the optimistic-concurrency parts (`prev_hash` chain, HLC, `order()`) are written but **not yet wired into the append / command entry** — not missing parts, but wiring; `crates/reassay-sql/{pg,sqlite}.rs` is code the user is still writing. ② The triad (events / views / commands) is enough as a **minimal vocabulary**, not enough as ES structure; what is missing is the stream boundary and expected-version, two parts, not a fourth element. This section pins naming and wiring status only and does not expand implementation; statements such as `is_reversible`, `clock` as base event are not kept as definitions.

## 10. Amendment notes

- **0047 amendment**: the four `event` classes are mixed and cannot be uniformly defined as "irreversible external effects"; equivalent information, the fold/backtest divide and temporal binding see [`0047`](0047-equivalence-and-observation.md).
- **0048 / 0049 supplement**: this repo's current backtest basis, record shape and collapsing atomization see [`../contract.md`](../contract.md) §3–§6; grammar layer / admission layer / after-the-fact layer reordering, formal verification division and known gaps see [`../contract.md`](../contract.md) §7 and [`../open-questions.md`](../detail/open-questions.md). This section pins naming and wiring status only and is not rewritten by the supplement.
- **2026-11-15 basis amendment (user)**: ES → **Event Sourcing + CQRS**; withdraw "do not borrow the CQRS dual model (unnecessary for a single machine)". The §8 conclusion sentence is synced; the §1 decision and §5 acceptance are unchanged. Historical ADR bodies are not rewritten.
