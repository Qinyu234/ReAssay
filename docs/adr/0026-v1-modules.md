# ADR-0026 First-version module map (seven blocks)

> **Terminology note (2026-11-16)**: historical terms in the body (e.g. world / 「世界」 / 「指令」 / 「记录→视图→操作」) are preserved as-is. Current narration follows the §0 banned-term list and canonical-term column of [../reference-es.md](../detail/reference-es.md); for the actual mechanism see [../contract.md](../contract.md).

Status: accepted

## Context

G2/G3, Non-goal 5; [`0025`](0025-append-only-log-epov.md), [`0015`](0015-build-or-reuse.md). The user's seven blocks: Filesystem / Event Log / Snapshot / Reconstruction / External Adapter / Registry / Execution Boundary. Aligned with the current code; not split into seven crates.

## Decision

| Module | Responsibility | Placement | EPOV |
|---|---|---|---|
| Filesystem | the only controlled state domain | `fs_workspace`; message blocks (0020) | Equivalence world |
| Event Log | append-only `instruction`\|`event`\|`denial` (jsonl or SQL `log_record`) | `monitor`/`record`; `reassay-sql` | Ordering |
| Snapshot | world materialization (not a second truth) | `checkpoint`/`trial::snapshot` | discardable |
| Reconstruction | recover/verify from log ± snapshot | verify/undo/replay/restore | Verification |
| External Adapter | model HTTP; arbitrary api; **no git**; profile SQL ≠ arbitrary SQL | `reassay-model`; `reassay-sql` | event |
| Registry | external capability exposure (`fs`/`model`/`rust`/`sql` subset) | `Caps`; permission_id≠API user_id | Permission |
| Execution Boundary | the single gate for local/outbound access; refusals enter the stream | `Engine`+Caps+denial; `allow_model_call` after context | Permission |

Pinned: ① Registry in this table ≠ the frozen instruction Registry; ② Snapshot is subordinate to Log. The product's three blocks (0018) = consumers beside the Boundary. Forbidden: seven services, the Adapter as a second state domain, snapshots replacing Log.  
Layout and pipeline draft see [`0029`](0029-kernel-compilers-draft.md): registered world ≈ FS+SQL; the kernel is one gate containing authorization and timetravel.

### Relationship to 0030–0033

This table = the **EPOV capability map** (mental blocks), not a runtime partition. Runtime = Kernel · Protected (FS/SQL + language pre-substitution) · External (0030/0031/0033). The two coexist: to ask "which capability is missing" look at this table; to ask "which door does it enter" look at the partitions.

## Consequences

One mental layer; gaps are filled in the corresponding block, not by swapping the base.
