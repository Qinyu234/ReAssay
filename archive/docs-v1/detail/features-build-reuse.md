# Features: BUILD / REUSE / STOP

2026-11-18. Moved down from the original [`features.md`](features.md) §2; the features themselves are in [`features/`](../features/README.md), modules and subtasks in [`features-modules.md`](features-modules.md).

## 2.1 Criteria

Following [`0015`](../adr/0015-build-or-reuse.md) and A1 of [`12-evaluation-criteria.md`](12-evaluation-criteria.md): **do not build by default**; BUILD must demonstrate "which constraint the off-the-shelf capability fails to hold". REUSE = borrow only format / contract / one-way import, no second runtime; STOP = Non-goals, surface monotonicity, frozen. Evidence levels follow [`research/README.md`](../README.md): first-hand (official specs / source / in-project decisions) first.

## 2.2 REUSE (what is borrowed, how far, what is not)

| What is borrowed | First-hand source | How far | What is not borrowed |
|---|---|---|---|
| **Event Sourcing + CQRS standard kernel** | [Fowler 2005](https://martinfowler.com/eaaDev/EventSourcing.html) (`warp-factories.md` first-hand source index); [Microsoft Learn, CQRS pattern](https://learn.microsoft.com/en-us/azure/architecture/patterns/cqrs) (*separate models in a single data store* = foundational level; *event store is the write model and the single source of truth*) | `fold/apply`, views disposable and rebuildable, revision = origin seal, expected-version optimistic concurrency, difference-form events can be inverted; **CQRS read/write responsibility separation** (write side append / read side pure derived projection / multiple read models) | Aggregate / Saga / Process Manager, physical read/write store separation + message middleware, CloudEvents envelope (just an envelope, defines no append-only/fold/revision). **"Do not borrow CQRS" has been withdrawn** (user correction 2026-11-15, see [`reference-es.md`](reference-es.md) §0) |
| append-only log as the recovery source; step-by-step state hash chain | Penguin Trace JSONL ([`penguin-harness.md`](../research/penguin-harness.md)); TigerBeetle step-by-step state hash chain (`warp-factories.md` §methodology) | log shape, complete separation of verification from scoring | AMSP/SSE second protocol, clients, turning verification into scoring |
| surface-only rendering, three worlds (human / model / environment), errors and refusals enter the stream, evolution without touching the core | Penguin (same as above) | contract shape | Electron / TS / whole-repo SDK / the full RSI bundle / multi-user server core delivery |
| small summary injection + retrieval memory | Anthropic 25 KB / 200 lines, Codex 2 500 tokens ([`04c-memory-survey.md`](../archive/04c-memory-survey.md)) | "the injection layer must be small enough to measure compliance" | resetting history during background consolidation, no per-item versions (memory writes in this repo = reversible records, old versions stay on the chain) |
| in-library durability / operational backup / execution fence / staging≠commit | [`0032`](../adr/0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md): DB WAL, FS snapshots, OS sandbox, YoloFS | their respective local uses | **must not** serve as the truth layer: WAL has no forward/inverse semantics, snapshots are not record-level, sandbox does not replace auth, YoloFS kernel = a second runtime |
| path comparison methodology | `warp-factories.md` §methodology: A/A fidelity ([arXiv:2611.05650](https://arxiv.org/abs/2611.05650) 24/24), OPE support + PDIS prefix truncation, mSPRT / confidence sequence, TOST, CTA ([arXiv:2605.11946](https://arxiv.org/abs/2605.11946)) | freezing rules, no overlap between segments, self-defined stopping time, the phrasing "equivalent under the pre-registered Δ", looking at process dimensions when result dimensions are uninformative | optimization loops / scoring / selection / leaderboard / automatic write-back |
| the external tools themselves | `git` / `cargo` / `go` / `node` / `python` / `java` / `curl` / `start` ([`02b`](02b-t0b-external-tools.md)) | as **observed external effects**, with differences re-expressed as restricted primitives | do not let external processes write protected content directly; do not treat their products as truth |

**Discipline for using reference libraries** ([`../research/README.md`](../README.md)): once assembled the package layers of reference libraries into "our structure"—**void**; module division ([`features-modules.md`](features-modules.md) §3) does not use any reference library's package structure as a template.

## 2.3 BUILD (must be self-built; state clearly "why the off-the-shelf option is not enough")

| # | What is built | Why off-the-shelf is not enough | Follow-up |
|---|---|---|---|
| **B1** | record-level forward/inverse pairing, with the pre-image bound to the origin seal | standard ES events have no explicit inverse; DB WAL is a storage-engine log with no forward/backward semantics (0032) | F02 |
| **B2** | unified (path, bytes) content model and a **unified record protocol** across FS / SQL | 0032 explicitly judges "irreplaceable, must have its own protocol": WAL / snapshot / sandbox / YoloFS each cover a part, with no cross-service unified protocol | F01 / F04 / F10 |
| **B3** | refusals enter the chain + the decision itself as a first-class projection | standard ES puts permissions outside the command side or hardcodes invariants; this is the repo's only self-made cell | F03 / F09 |
| **B4** | read-only projection and cold-start continuation loop | Warp's schema-based origin is fixed to a proprietary control plane; Kitaru reruns from the top, Shadow is a personal project, Rewind is single-variable debugging; none produces the criterion "continue with the projection alone". Do not pull Warp code (MIT vs AGPLv3 + proprietary control plane) | F06 |
| **B5** | (path, bytes) byte first difference + strict verification, zero score zero action | 0015 already judged BUILD: the mainstream nine are trace→dataset→scorer, and Warp/Kitaru still carry an evaluation layer; "report only incomparable, no simulator completion" has no off-the-shelf implementation | F13 |
| **B6** | two arms / controllable conditions / traces / A/A fidelity baseline | 0015 already judged BUILD; Warp admits only retroactive measurements, A/B testing still exploring, self-improvement does not provide true A/B testing | F12 / F14 |
| **B7** | mid-point forking (common-prefix endpoint) | Warp / Kitaru are whole-segment from initial state; Burr Rewind is single-variable debugging tied to a DAG; Temporal is Activity-level | F12 |
| **B8** | grammar-layer compile-time pre-substitution | sandbox isolates only the visible surface, and denylists can be bypassed by string concatenation; the shape criterion "whether all effects on protected content can be written as registered primitives" has no off-the-shelf implementation | F08 |
| **B9** | monitoring-point selection + forking/backtest anchoring | off-the-shelf replay provides no contract for "compare after a human selects monitoring points"; the old "collapse fact" rhetoric is void | F11 |
| **B10** | restorable / incomparable decision (including missing list) | Warp's support violations reporting only incomparable is methodology, not implementation; off-the-shelf comparators all give scores or similarity | F07 |
| **B11** | task registration + full-chain checkpoint declaration consistency check | standard ES/CQRS has only streams and expected-version, no contract that "the declared checkpoint set must exist point by point"; `git` / CI checkpoints are external-system state, can be rewritten after the fact and are not on our own chain; `0046` open item ② "how the arm sequence is referenced as an object on the chain" has not yet been given a shape | F15 |

> **B11 is a design item registered from a new user requirement**, outside the "one-time inventory snapshot" of [`features-modules.md`](features-modules.md) §5; §5's counts and conclusions are unchanged by this row.

> **The defense point is in the conjunction, not in any single point**: `warp-factories.md` §exact gap gives five conjuncts—① historical event stream as data source ② two arms from the same origin ③ first difference only, zero score, zero automatic action ④ event/record grammar replaceable from zero ⑤ use the (path, bytes) content model to carry divergence. Every single point is already occupied; B4–B7 are the missing cells in the conjunction.

## 2.4 STOP (explicitly not done; must not creep back via frameworks)

| Not done | Basis |
|---|---|
| scoring / win-loss / automatic selection / router / self-improvement PR | three prohibitions of [`0017`](../adr/0017-ab-target.md); the four opposites in `warp-factories.md` |
| second runtime: YoloFS kernel module, TS / Electron, AMSP / MMSP second protocol, multi-language ports | [`0015`](../adr/0015-build-or-reuse.md), [`0032`](../adr/0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md), [`0006`](../adr/0006-rust.md) |
| DB WAL as truth, FS snapshots as record-level rollback, "entered the sandbox" as a substitute for auth | [`0032`](../adr/0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md) explicitly STOP |
| restoring the old render layer (`40ea10b`), control plane / K8s / multi-tenancy | 0038: the old layer is not restored; the new three views have been unfrozen as F16–F18; [`00-goal.md`](../00-goal.md) Non-goals 2/3 |
| multi-device / portable cloud (4th class)—**not scheduled and no interfaces reserved** | [`00-goal.md`](../00-goal.md) Non-goal 11; [`contract.md`](../contract.md) §8 |
| diff/trace dashboards, cross-framework schemas, orchestration / HITL, VM fork, second object store, feature manifests | [`0015`](../adr/0015-build-or-reuse.md) STOP |
| program-level backtest (re-executing programs, judging program equivalence) | [`0047`](../adr/0047-equivalence-and-observation.md): program equivalence is undecidable; this repo's backtest unit is the record |
| writing cost attribution into the record chain | this repo's records serve logical replay, not cost attribution |

## 2.5 After design closure: the next BUILD / REUSE cut (2026-11-16)

Prerequisite: [`02-priority.md`](../02-priority.md) §design closure has confirmed the next cut = **F06 / S5 / B4** (read-only projection + cold-start continuation). Industry alignment in [`research/goal-industry-alignment.md`](../research/goal-industry-alignment.md). **This subsection must not rewrite feature pages or module tables in reverse**; the §5 inventory serves only as input for reuse candidates.

### Verdict

| Item | Verdict | BUILD evidence (why off-the-shelf fails) | REUSE boundary | STOP |
|---|---|---|---|---|
| **F06 / B4 read-only projection + cold-start continuation** | **BUILD (delivered 2026-11-16)** | Warp's origin is tied to a proprietary control plane; Kitaru reruns from the top; Shadow is not productized; Rewind is single-variable debugging; none delivers "continue with only a four-field projection and the final protected content is byte-identical" | industry: borrow only the ES+CQRS read model / `fold` shape and the revision=seal idea (see §2.2); in-repo reuse of `reconstruct_world_through` / `verify` fixtures | this cut does not connect the Engine permission gate; no rendering; no A/B; the projection is **not** a comparator |
| **F07 / B10 restorable/incomparable** | **BUILD (delivered 2026-11-16)** | off-the-shelf comparators give scores or similarity; Warp support violations are only methodology | reuse F06's four-field projection; do not borrow a scorer | does not replace `first_difference`; no completion; no approximation |
| F08 `admit_compiled` | **BUILD (delivered)** | grammar hard failure must be refused at the entry point without writing a denial; no off-the-shelf compile gate | do not borrow a second parser | does not change 0016 runtime denial |
| F09 path×op preset + write-path mounting | **BUILD (delivered)** | table in [`src/acl.rs`](../../src/acl.rs); gate in `machine`／`Caps.permission_id` (default root) | do not borrow external IAM | complete `can(op,V)` connected to the Engine／projection still deferred |
| F09 `can(op,V)` at the entry point | deferred | 0045 §4: permissions are not connected to the runtime this round | — | the projection only outputs decidable/not decidable |
| F12–F14 / B6–B7 | **frozen** | — | — | `S5 → S10` gate; do not touch before projection acceptance |
| F15 / B11 | loose assembly decided; implementation STOP | — | — | wire in open-questions group G; do not unfreeze A/B |

### In-repo reuse candidates (BUILD items only; one-way, no design change)

Compare the inventory in [`features-modules.md`](features-modules.md) §5.1 / §5.2 (2026-11-15 snapshot). Capability language describes the parts; bind paths when unfreezing implementation.

| Reusable part | Which F06 cell it holds | Must not be misused |
|---|---|---|
| Recompute protected content from the chain (F05 implemented) | a content snapshot can be folded out of the chain; views are disposable | it is not the four-field projection command itself |
| Prefix replay / `verify` / (path, bytes) first-difference fixture (F01/F02/F13) | cold-start continuation's "byte-identical" acceptance can hang on existing strict equality | first difference is a comparator, **not** projection output |
| `tip` = last seq+hash; refusals enter the chain (F03) | `tip` / `denials` fields have a data source | not equal to an existing `reassay model` subcommand |
| Verb table and inverse shape (T0 surface) | `verbs` can be enumerated; inverse evaluation needs `V.contents` | execution-time substitution ≠ grammar-layer inexpressibility (part of F08's gap is not fixed in this cut) |

| Explicitly not reused / do not confuse | Reason |
|---|---|
| `crates/reassay-model` sidecar (pricing / completion / tool CLI) | the name is close to "model", **not** the F06 projection; §5.3 point 1 |
| SQL subset / Euler6 / account / session_ops | frozen surface; not on the projection path |
| Treating projection output as a substitute input to `first_difference` | mixes observed object and comparator layers, breaks [`0045`](../adr/0045-projection-first.md) §1 |

### F06 minimum delivery set (completed 2026-11-16)

1. Read-only projection: human-readable tree + `--json` from the same source, four fields + a static list of verbs with no inverse.
2. Cold-start continuation test: kill the process → leave only the chain → continue with the projection alone → byte-identical to the single-process final state.
3. Code without an F06 ID does not count as delivery for this cut.

### F07 minimum delivery set

1. Decide Restorable / Incomparable(Missing[]) over two projections.
2. Positive and negative tests: missing fields list the gaps; a complete projection is restorable; must not be "roughly the same".
3. Code without an F07 ID does not count as delivery for this cut.
