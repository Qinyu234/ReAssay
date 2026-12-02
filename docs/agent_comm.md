# Model / Agent Communication (minimal pin)

> **Status**: **Design-pinned 2026-12-02, unscheduled.** Conservative: only what single-player multiagent already needs. Not a messaging product.

- **Links**: [`context.md`](context.md) · [`authority.md`](authority.md) · [`concurrency.md`](concurrency.md) · [`workflow.md`](workflow.md).

---

## 1. Why this exists

Different model sessions (parent/child, or later siblings) need to **hand off work and results** without a side channel that bypasses `eh.*`, grants, and taint. “Models talking” is necessary; a **free chat mesh** is not.

Necessity here means: **recorded handoff with attenuated authority, gated by an address book**. Everything else waits for evidence of need.

---

## 2. Address book (通讯录) — the gate

**No send without a prior address-book entry.** Messaging is not ambient discovery.

| Piece | Rule |
|---|---|
| **Entry** | A directed allow-edge: `{from_principal_or_session, to_principal_or_session, scope?, added_by, hlc}` recorded in meta (append-friendly; revoke = new row or tombstone, not silent delete of history). |
| **Who may add** | Human plane, or a principal whose grant includes address-book mutate; child cannot unilaterally add edges that widen beyond parent attenuation. |
| **Send check** | Before any inter-session message / delegate / return-to-non-parent, Authorizer asserts an active edge `from → to`. Missing edge → refuse (`ErrNotInAddressBook` class). |
| **Parent→child spawn** | Creating a child **may insert the reciprocal edges** (parent↔child) in the same transaction as the child grant—spawn is an explicit add, not an exception to the gate. |
| **Directory ≠ inbox** | Address book answers “may A address B?”. Payload still lands only as recorded context append / CAS (§3). |

This is the whole “who can talk” policy for v1: **small, explicit, auditable**. No presence, no search, no auto-federation.

---

## 3. Supported pattern (one): vertical handoff

Already latent in the substrate; address book sits in front:

1. **Parent** ensures address-book edges, creates child session/context with a **monotonically attenuated** `session_grants` row (`max_depth - 1`, scopes ∩, endpoints ∩) and a **`task_contract_json`** (acceptance criteria, RO / path prefixes — free text is taint-sensitive per `authority.md`).
2. **Child** works in its own `context_id` / branch; may use a different `model_spec` (different model is ordinary—communication is not model-homogeneous).
3. **Return** only if `child → parent` edge is active: via **recorded artifacts** — `tool_result` / `context.append` into the parent stream, and/or CAS refs cited in that append. No out-of-band pipe.
4. **Join** is parent-side: read returned CAS / blocks; merge into workspace only through normal `fs_*` + OCC.

Spans: reuse `trace_span_*`; reserved names `agent.delegate` / `agent.return` (and later `agent.address_book.*` when scheduled).

---

## 4. Explicitly not in v1

| Refused | Why |
|---|---|
| Send to anyone not in the book | Defeats the gate |
| Open peer mesh / gossip | Essential coordination complexity; book + vertical handoff first |
| Shared mutable scratch across models | Bypasses OCC; invents a second truth |
| Silent IPC (pipes, memory, undocumented files) | Unrecorded = unreproducible = anti-substrate |
| “Cc all models” broadcast | Product-shaped messaging; not necessary for handoff |
| Auto-populated global directory | Discovery without consent; multiplayer later if ever |

Sibling talk if needed later: still requires **book edges**, then CAS artifact + append pointer—not a new channel type.

---

## 5. Complexity named

True multi-party dialogue (debate, committee, cyclic critique) is **essentially harder** than handoff + allow-list: turn-taking, shared belief, stopping rules. The address book does not solve that; it only stops strangers from writing each other. When debate is real, design it as a **workflow oracle-loop or experiment matrix**, not as ambient chat.

---

## Changelog

- 2026-12-02: Minimal pin—vertical recorded handoff only; refuse mesh/IPC/shared scratch; different models via per-session `model_spec`.
- 2026-12-02: Owner pin—**address book (通讯录) gates all sends**; no entry → no message; spawn may create reciprocal edges in-tx with child grant.
