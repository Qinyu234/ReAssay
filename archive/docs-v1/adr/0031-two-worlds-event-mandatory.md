# ADR-0031 Three layers: Kernel · protected services · external extensions

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

Status: accepted

## Context

[`0025`](0025-append-only-log-epov.md), [`0027`](0027-sql-event-log-profile.md), [`0028`](0028-fs-graph-sql-subsyntax.md), [`0030`](0030-kernel-meta-registry.md). The user pinned the layering vocabulary:

| Layer | Definition |
|---|---|
| **Kernel** | **the unified control and validation layer for workspace state changes** |
| **FS / SQL** | two **protected services** with **independent operation semantics** that nevertheless obey a **unified event and recovery protocol** |
| **External systems** | extension services **wired in on demand** |

FS and restricted SQL can reproduce temporal state through append-only; the surface difference is visibility and bash/SQL habits. The protection surface = two sets of safe instructions. External: **events must be recorded**; internal log **on demand**. Zone registry see [`0033`](0033-kernel-zones-registry.md).

## Decision

1. **Kernel**: every workspace state change, without exception, goes through its **control** (auth template · HLC · Bus · into-stream) and **validation** (reversibility check · timetravel/verify). Log = append-only, **≠FS**.  
2. **Protected service primitives = FS, SQL only** (no third *primitive* service unless a separate ADR is opened).  
   - **Independent operation semantics**: FS = graph SM + instruction substitution; SQL = family gates + sub-syntax.  
   - **Unified protocol**: state change → instruction (forward/backward); externally observable side effect → event; refused entry → denial; recovery = replay/undo by log.  
   - **Language compiler** (`compiler.{rust,go,py,ts}`, 0033) = Protected **adapter**: at call time it **pre-substitutes** into FS/SQL leaves and enters the same protocol; it is **not** a third world semantics. Only rust additionally attaches `rustc`/`./NAME`; go/py/ts currently = drop source files (+ optional SQL).  
3. **External systems** (model HTTP, unregistered adapters, etc.): wired on demand; **must** emit `event` (and necessary `denial`); not required to mirror the full internal instruction log.  
4. **Coverage**: FS/SQL are not a "heterogeneous protected zone"; they are two services under the same protocol; heterogeneity is only in operation semantics.

## Consequences

- Benefit: the three-layer vocabulary can be stated externally; Kernel responsibilities are clear; external is on demand and cheap; no "only FS/SQL vs four compilers" ambiguity with 0033.  
- Cost: external has no full internal log by default; Bus/HLC fully into-stream is still the target state (see state note in 0030).  
- Landing: `src/kernel/` · `machine`/`sql_subset` · `compilers` · model sidecar.
