# ADR-0019 The event+instruction stream is the only source of pattern

> **Terminology note (2026-11-16)**: historical terms in the body (e.g. world / 「世界」 / 「指令」 / 「记录→视图→操作」) are preserved as-is. Current narration follows the §0 banned-term list and canonical-term column of [../reference-es.md](../detail/reference-es.md); for the actual mechanism see [../contract.md](../contract.md).

> **Amended by [0045](0045-projection-first.md) (2026-11-15)**: `denial` "a refusal also enters the stream" → this is the cell ReAssay invented (standard ES does not treat refusals as records), `can(op,V)` as a first-class projection.
> Terminology follows [0047](0047-equivalence-and-observation.md): in-repo `event` converges to "bounded observation" (it records "what was read", serves only as a stand-in for replay input, and does not constitute world truth; the four `EventKind` kinds are still mixed together pending a split), ≠ standard ES Event (a fact that has happened); `instruction` and `Command` are two faces of the same thing, ≈ standard Event + explicit inverse. Line 19's "event = irreversible external effect" is a historical formulation and, per convention, is not rewritten.
> ADRs are after-the-fact decision records; the body remains as written.

Status: accepted

## Context

Basis: G2, Non-goal 5; the [`../01-prd.md`](../detail/01-prd.md) terms "event / instruction"; the core already has `monitor`'s `instruction` | `event` | `denial` append in the same order (`events.jsonl`). The user requires: the three-block agent (ADR-0018) must **keep "event + instruction stream → pattern"**, and must not start a separate conversation state, hide a transcript, or treat model/MCP memory as a second truth.

Old-stack failure points (ADR-0007): events and instructions mixed in one table, model responses not entering history, replay still going outbound. This decision pins the duality down.

## Decision

1. **Single source of pattern** = `instruction` | `event` | `denial` on the record stream, which together with the subtree world bytes (including **in-FS message blocks**, see 0020) derives the pattern.  
   - **instruction**: changes the subtree through `Engine` (including writing/replacing/deleting message blocks); undo / verify capable.  
   - **event**: irreversible external effect; replay must not execute the side effect again.  
   - **denial**: refusals also enter the stream.  
   - **Global stream append-only** = the backbone of internal-state reconstruction (four-tuple see [`0025`](0025-append-only-log-epov.md)). **Session log** append-only remains optional; message blocks can be replaced and deleted — it is not "files can never be deleted".
2. **Flow-direction constraints (event+instruction stream → pattern)**
   - Context compiler: reads FS message blocks (+ optional session projection) → context; authority lies in the tree and in the writes that enter the stream, not in a bypass cache.
   - Model server: a completion hits an event; completion double-sync see 0020; "chatted but not in the stream / not in a block" is forbidden.
   - MCP server: a successful tool = `instruction`; direct writes bypassing the Engine are forbidden.
3. **Forbidden**: a second conversation store, an independent span DB, passing an event off as a reversible instruction.
4. **A/B**: the same stream grammar + the same block conventions; only strategy/formula/endpoint change.

## Consequences

- Benefit: the pattern is replayable, `verify`-able, and alignable across two arms; the three blocks cannot stash state on the side.
- Cost: model/MCP must instrument in sync; context compilation must digest the stream, not just look at the tree.
- Constraint: when extending the three blocks, introducing a bypass truth counts as violating this ADR, 0018, and 0025.
