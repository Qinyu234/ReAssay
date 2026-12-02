# Model / Agent Communication (minimal pin)

> **Status**: **Design-pinned 2026-12-02, unscheduled.** Conservative: only what single-player multiagent already needs. Not a messaging product.

- **Links**: [`context.md`](context.md) · [`authority.md`](authority.md) · [`concurrency.md`](concurrency.md) · [`workflow.md`](workflow.md).

---

## 1. Why this exists

Different model sessions (parent/child, or later siblings) need to **hand off work and results** without a side channel that bypasses `eh.*`, grants, and taint. “Models talking” is necessary; a **free chat mesh** is not.

Necessity here means: **recorded handoff with attenuated authority**. Everything else waits for evidence of need.

---

## 2. Supported pattern (one)

### Vertical delegation (parent → child → parent)

Already latent in the substrate; this doc only names the wire:

1. **Parent** creates a child session/context with a **monotonically attenuated** `session_grants` row (`max_depth - 1`, scopes ∩, endpoints ∩) and a **`task_contract_json`** (acceptance criteria, RO / path prefixes — free text is taint-sensitive per `authority.md`).
2. **Child** works in its own `context_id` / branch; may use a different `model_spec` (different model is ordinary—communication is not model-homogeneous).
3. **Return** is only via **recorded artifacts**: `tool_result` / `context.append` into the parent stream, and/or CAS refs (`snap_id`, blob hashes) cited in that append. No out-of-band pipe.
4. **Join** is parent-side: read the returned CAS / blocks; merge into workspace only through normal `fs_*` + OCC. Zero-merge semantic delegation (concurrency.md) still applies when paths are disjoint.

Spans: reuse `trace_span_*`; optional names `agent.delegate` / `agent.return` when implemented (reserved under the same append-only discipline as other namespaces—add to schema comments when scheduled).

---

## 3. Explicitly not in v1

| Refused | Why |
|---|---|
| Peer mesh / gossip between arbitrary sessions | Essential coordination complexity; no owner scenario yet that chain+delegate cannot cover |
| Shared mutable scratch across models | Bypasses OCC; invents a second truth |
| Silent IPC (pipes, memory, undocumented files) | Unrecorded = unreproducible = anti-substrate |
| “Cc all models” broadcast bus | Product-shaped messaging; not necessary for handoff |
| Cross-tenant model chat | Multiplayer later; not this pin |

Sibling “talk” if ever needed: **drop a CAS artifact + append a pointer** in each interested context—still vertical-shaped records, not a new channel.

---

## 4. Complexity named

True multi-party dialogue (debate, committee, cyclic critique) is **essentially harder** than handoff: turn-taking, shared belief, stopping rules. We do not pretend a thin RPC hides that. When such a scenario is real, design it as a **workflow oracle-loop or experiment matrix**, not as ambient chat.

---

## Changelog

- 2026-12-02: Minimal pin—vertical recorded handoff only; refuse mesh/IPC/shared scratch; different models allowed via per-session `model_spec`.
