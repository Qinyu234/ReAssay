# ADR-0025 Append-only Log: Equivalence / Permission / Ordering / Verification

> **Terminology note (2026-11-16)**: historical terms in the body (e.g. world / 「世界」 / 「指令」 / 「记录→视图→操作」) are preserved as-is. Current narration follows the §0 banned-term list and canonical-term column of [../reference-es.md](../detail/reference-es.md); for the actual mechanism see [../contract.md](../contract.md).

Status: accepted

## Context

Basis: G2 / G3, Non-goal 5; [`0019`](0019-event-instruction-stream.md), [`0020`](0020-context-in-fs.md). The user ruled the essence: **whatever can be reconstructed from an append-only log — especially whatever is treated as system internal state — must be reconstructable from that log; external effects are tolerated (they enter the stream, and replay does not re-execute them on its own initiative)**. So the kernel axis is not middleware/listeners/entity classification but four things on this log: **Equivalence, Permission, Ordering, Verification**. For the attachment-classification discussion see [`0024`](0024-port-unification.md) (rejected).

No conflict with 0020: message blocks can be replaced and deleted (the world is mutable); the **reconstruction backbone** is the global `instruction`|`event`|`denial` stream. The session log's append-only remains an optional projection.

## Decision

1. **Reconstruction backbone** = `Monitor`'s same-order append-only stream (+ the subtree materialized from its instructions). Internal state must not hide truth elsewhere; the external is tolerated only as `event` (and `denial`).
2. **Equivalence**  
   - Replaying the same log prefix (under the same Permission rules) → the same internal world (subtree bytes).  
   - Two arms / two implementations being equivalent = comparable prefixes derive the same pattern (worlds agree; externally only the recorded event/denial markers are checked, external effects need not be re-enacted).  
   - When A/B changes strategy, bypass state must not be used to manufacture false equivalence or false difference.
3. **Permission**  
   - Who may append which records: instructions must pass the `Registry` + authorization; capability external effects must pass `Caps`; refusals enter the stream as `denial` too.  
   - Registration ≠ authorization; deny by default. There is no "compiler exemption from writing".  
   - `permission_id` travels in messages/events; a vendor API's `user_id` is **unrelated** to it and neither may be filled with the other.  
   - After context construction, outbound only checks "is this call allowed": `Caps::Model` + `permission_id` (decoupled from the vendor API `user_id`). **`CallBinding{permission_id, api_id}` = the target shape; the code has not yet landed the type**; for now `PermissionId` travels in messages/events. Decoupled from the transcript's `message::Role`.
4. **Ordering**  
   - Total order on the stream = causality and the source of pattern; instruction and event live in the same order in the same place, with no second timeline split off.  
   - Fixed-order paths such as completion double-sync must not scramble relative-order semantics (see 0020).
5. **Verification**  
   - `verify` / replay: apply instructions in order (the inverse allows rewind); **must not** execute external side effects again during replay.  
   - World and log inconsistent → verification fails; out-of-band rewrites are detectable.
6. **Forbidden**: replacing this four-tuple with four entity kinds/a Port registry; internal state living only in memory or on the provider side; treating an event as a reversible instruction.

## Consequences

- Benefit: G2 is pinned to a statable four-tuple; the product's three blocks are merely consumers/producers reading and writing the same log.  
- Cost: every new capability must answer how it enters the stream, how it is authorized, how it is ordered, and how it is verified.  
- Coverage: 0019's "stream = source of pattern" is condensed by this ADR into EPOV; the implementation still uses the existing Engine/Monitor/instruction Registry/Caps. Module placement see [`0026`](0026-v1-modules.md).
