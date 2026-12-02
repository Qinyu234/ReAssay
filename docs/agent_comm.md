# Model / Agent Communication (minimal pin)

> **Status**: **Design-pinned 2026-12-02, unscheduled.** Conservative: only what single-player multiagent already needs. Not a messaging product.
>
> **通讯录 ⊆ authority.** It is **inter-process permission** (who may address whom)—OS IPC-rights analogue—not a separate chat ACL. Decision algebra and survey live in [`authority.md`](authority.md); this doc pins UX/pattern and the send gate’s surface rules.

- **Links**: [`context.md`](context.md) · [`authority.md`](authority.md) · [`concurrency.md`](concurrency.md) · [`workflow.md`](workflow.md).

---

## 1. Why this exists

Different **agent processes** (parent/child, or later siblings) need to **hand off work and results** without a side channel that bypasses `eh.*`, grants, and taint. “Models talking” is necessary; a **free chat mesh** is not.

Necessity here means: **recorded handoff, gated by inter-process send permission (通讯录)**, with delegation **monotonically non-increasing** until [`authority.md`](authority.md) picks a concrete model. Design cue: **OS process credentials + IPC rights** (signal/socket/port send), not product messaging. Everything else waits for evidence of need.

---

## 2. Agent = process (lineage)

Aligned with [`context.md`](context.md) §0:

| Piece | Rule |
|---|---|
| **Stack** | Context accumulates → **session stores** that context → **agent** = process equipped with grant/授权 (incl. **IPC/通讯录**), and config. |
| **Identity** | For v1, agent id = equipped `session_id` (wire may still say `principal_id` / `principal_token` for the acting process). No separate `agents` table required. |
| **Lineage** | Parent→child **process tree** via `sessions.parent_session_id` (halt/revoke cascades down). Grant parent link (`session_grants.parent_grant_id`) is reserved substrate—reinterpret after authority survey. |
| **Spawn** | New child agent = new session storage (typically fresh context; may **pointer-reuse** parent context when not storing a fork) + child config within parent allowance + optional reciprocal book edges in the same tx. |
| **Human plane** | Outside the process tree (admin mint / witness / gate)—not an agent node. |

**Not agent lineage:** Global Time Tree / `eh` branch DAG ([`frontend.md`](frontend.md)); workflow fan-out; experiment matrix.

**只下不上:** spawn must not widen authority. Named family only (capability attenuation / lattice meet / BLP / Biba, …)—**no concrete PDP algebra locked** here; see [`authority.md`](authority.md) survey.

---

## 3. Address book (通讯录) — inter-process permission gate

**No send without a prior book entry.** This is **IPC permission**, not ambient discovery or a social directory.

OS rhyme (informal): like holding a **send right** / process handle / permission to connect to a peer endpoint—checked by the Authorizer with the rest of the grant. Exact calculus TBD in [`authority.md`](authority.md) §0.2.

**Ownership: each agent process has its own book** (its credential’s IPC allow / held send-caps). Not workspace-global. Having B in A’s book does not put A in B’s (reciprocal rights are explicit—same as needing rights on both ends of many OS IPC setups).

| Piece | Rule |
|---|---|
| **Owner** | Book keyed by **agent** (`session_id` of the equipped process). Mutate is an authority operation (self, human plane, or book-admin)—shape TBD with authority survey. |
| **Entry** | Directed allow-edge / send-capability ledger row: `{owner_session_id, peer_session_id, scope?, added_by, hlc}` (append-friendly; revoke = new row or tombstone). “A may send to B” = edge in **A’s** book with `peer = B`. |
| **Send check** | Before any inter-agent message / delegate / return-to-non-parent, Authorizer asserts active edge in the **sender’s** book. Missing → `ErrNotInAddressBook` (permission denied class). Receiver’s book is not the send gate (inbound control = grants / not granting reciprocal send). |
| **Parent→child spawn** | May insert reciprocal edges in **both** books in the same transaction as child creation—like passing IPC ends at fork; not an exception to the gate. |
| **Directory ≠ inbox** | Book answers “may **this process** address that one?”. Payload still lands only as recorded context append / CAS (§4). |

---

## 4. Supported pattern (one): vertical handoff

1. **Parent** ensures book edges, spawns child agent (session storage + config + grant row reserved/`max_depth` substrate) and a **`task_contract_json`** (free text remains taint-sensitive once authority lands).
2. **Child** works in its stored context (or pointer-reused parent stream under single-writer rules); may use a different `model_spec`.
3. **Return** only if `child → parent` edge is active: recorded artifacts — `tool_result` / `context.append` into the parent stream, and/or CAS refs—no out-of-band pipe.
4. **Join** is parent-side: read returned CAS / blocks; merge via normal `fs_*` + OCC.

Spans: reuse `trace_span_*`; reserved names `agent.delegate` / `agent.return` / `agent.address_book.*` (unscheduled).

---

## 5. Explicitly not in v1

| Refused | Why |
|---|---|
| Send to anyone not in the book | Defeats the gate |
| Open peer mesh / gossip | Book + vertical handoff first |
| Shared mutable scratch across agents | Bypasses OCC |
| Silent IPC | Unrecorded = unreproducible |
| “Cc all agents” broadcast | Product messaging, not handoff |
| Auto-populated global directory | Discovery without consent |
| Book keyed by bare context | Context is projection; agent owns the book |
| Dual live append on one `context_id` via “reuse” | Pointer sync ≠ two writers |

Sibling talk later: still requires **book edges**, then CAS + append—not a new channel type.

---

## 6. Complexity named

True multi-party dialogue (debate, committee) is **essentially harder** than handoff + allow-list. When debate is real, design it as a **workflow oracle-loop or experiment matrix**, not ambient chat.

---

## Changelog

- 2026-12-02: Minimal pin—vertical recorded handoff only; refuse mesh/IPC/shared scratch.
- 2026-12-02: Owner pin—**address book gates all sends**; spawn may create reciprocal edges in-tx.
- 2026-12-02: Owner pin—**book is per-agent**; send checks sender’s book only.
- 2026-12-02: Owner pin—**stack** context → session(storage) → agent(process); reuse = pointer sync; lineage = process tree; authority survey deferred (只下不上 named family only).
- 2026-12-02: Owner pin—**通讯录 ⊆ authority** (inter-process / IPC permission); design cue = OS process credentials + IPC rights; not a separate messaging ACL.
