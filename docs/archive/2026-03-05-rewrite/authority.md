# `authority`

- **Owns**: Resource policy & immutable grants (`session_grants`), vertical child-grant attenuation (non-increasing; never widens), turn-scoped reference tokens (`principal_token` + single-use `exec_tickets`), Two-Room monotonic taint (`*-property`), OS-keychain Secret broker, and audited destructive-ops gate.
- **Does Not Own**: Inter-process communication (`IPC` / address book / peer messaging is excluded; subagents form a strictly vertical parent-to-child tree), low-level path I/O ([`filesystem.md`](filesystem.md)), or approval card rendering ([`trace.md`](trace.md)).

---

## 1. Vocabulary & Four-Layer Authority Model

| Layer / Term | Definition & Boundary |
|---|---|
| **1. Process Credential (`session_grants`)** | Immutable tuple $\mathcal{C} = \langle \text{allowed\_ops},\; \text{exempt\_exec},\; \text{wp\_scopes},\; \text{net\_domains},\; \text{allowed\_endpoints},\; \text{allowed\_apps},\; \text{secret\_refs},\; \text{max\_depth} \rangle$ paired with a turn-scoped `principal_token`. |
| **2. Vertical Attenuation (non-increasing; never widens)** | Spawning a child session along `parent_session_id` computes $\mathcal{C}_{\text{child}} = \mathcal{C}_{\text{parent}} \sqcap \mathcal{C}_{\text{req}}$ with `max_depth <= parent.max_depth - 1` and canonical OS path-prefix containment. Grants never widen. |
| **3. Two-Room MAC Overlay (`tainted_private`)** | Monotonic confidentiality/integrity bit (`0 -> 1` only) enforcing **No-Write-Down (`*-property`)** and untrusted input gating (`QuarantineInbox`). |
| **4. Human Admin Plane** | Out-of-band privilege domain (per-boot random admin token on loopback `127.0.0.1`) governing `meta_*` mutations, grant minting, `WaitingHuman` approvals, and `Stopped -> Ready` recovery. |
| **`exec_ticket`** | Single-use, short-TTL execution ticket bound to the JCS hash of the **rewritten concrete arguments** (`args_sha256`) and consumed atomically at execution time. |

---

## 2. Core Primitives & Egress Rules

- **Approval & Grant Interfaces**:
  - `approval.list(status?, cursor?, limit?) -> Page<Ticket>`
  - `approval.decide(ticket_id, decision: "allow_once"|"allow_for_turn"|"deny", typed_confirmation?)`
  - `session.grant.get(session_id) -> []Grant`
- **Two-Room Egress Matrix when `tainted_private = 1`**:

| Egress Surface | Allowed When Tainted? | Rule |
|---|---|---|
| **`net_domains` (Raw `curl`)** | **NEVER (`[]`)** | Non-empty `net_domains` requires `mode = 'NONE'` on all private workspaces (`is_private = 1`). |
| **`allowed_endpoints` (LLM APIs)** | **Only `local_only` or `private_approved`** | Blocks `public_only` or disabled endpoints (`ErrTaintedEgress`). |
| **`allowed_apps` (External Connectors)** | **Only `local_only` or `private_approved`** | Blocks `public_only` connectors; child spawns inherit `tainted_private = 1` monotonically. |

---

## 3. Hard Invariants

1. **Read-Only Default**: All new sessions, workspace scopes, and app connectors default to pure read-only (`RO`, `read_only`, mutations and `exempt_exec` disabled).
2. **Synchronous Pre-Read Monotonic Taint**: Reading any byte from a private workspace (`is_private = 1`) flips `sessions.tainted_private := 1` and `context_streams.tainted_private := 1` **synchronously in SQLite before returning data**, and propagates across `/compact`, `Preset` switches, prefix forks, and child spawns.
3. **No-Write-Down (`*-property`) & Quarantine Gate**: Sessions holding `RO`/`RW` on a private workspace—or with `tainted_private = 1`—cannot hold `RW` on any non-private workspace (`is_private = 0`). Reading `QuarantineInbox` inside `RW`/`exempt_exec` sessions requires explicit opt-in or `WaitingHuman`.
4. **Atomic Ticket Consumption & Anti-CAS-Oracle**: Every external/code-executing side effect consumes its `exec_ticket` in one atomic SQLite `UPDATE` asserting `consumed = 0`, `revoked = 0`, unexpired TTL, and `wait_state = 'Ready'`. External callers may never query raw `blob_sha256` directly, and `base_snap_id` must be reachable on the caller's authorized branch.
5. **Keychain-Only Secrets**: Credentials live exclusively in the OS keychain / Gateway memory, bound to `endpoint_id`/`app_id`, never stored in SQLite, and never inherited by `Boxfile` subprocess environments.

---

## 4. Delegated Engineering Specifications

- Physical authority DDL (`session_grants`, `turn_tokens`, `exec_tickets`, triggers) & PDP invariants: [`engineering/schema_and_contracts.md`](engineering/schema_and_contracts.md)
- Approval & grant RPC wire contracts: [`engineering/api_contract.md`](engineering/api_contract.md)
- Loopback CSRF/Origin protection (`http.CrossOriginProtection`) & ticket verification: [`engineering/backend.md`](engineering/backend.md)
- Three-tier approval cards & typed confirmation UX: [`engineering/frontend.md`](engineering/frontend.md) · [`engineering/ui_design.md`](engineering/ui_design.md)
