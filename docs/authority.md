# Cross-Cutting System: `Authority` (Universal Instruction Gate, Subagent Grants, and Two-Room Taint)

> **Module Boundary**
> - **Owns**: Universal instruction-level authorization across every domain (`Filesystem`, `Tape`, `Boxfile`, `curl`), separation between **PDP** (PostgreSQL `ROLE`/`RLS`/`SECURITY DEFINER`) and **PEP** (Host Gateway & Proxies), deterministic `principal_token` + turn-scoped ephemeral execution tickets, **parent-configured vertical subagent grants** (supporting strictly isolated partitions and central-acceptance competition—never multi-writer merges), **Two-Room Taint Monotonicity**, Use-Only `Secret` broker, and the post-proof gate for future destructive operations.
> - **Verified By**: [`../spec/Spec_Authority.tla`](../spec/Spec_Authority.tla) (`MonotonicGrantLattice`, `TwoRoomStaticInvariant`, `NoTaintedNetworkGrantBinding`, `NoTaintedNetworkExfiltration`, `NoRevokedTokenExecution`).
> - **Schemas**: Exact DDL, triggers, and ticket contracts in [`schema_and_contracts.md`](schema_and_contracts.md).

---

## 1. Universal Instruction-Adapted Authority (PDP vs. PEP)

Authority is decoupled from `Tape`, `Filesystem`, and UI pages. Every instruction invocation—whether from Human UI, Root Session, Vertical Subagent, or optional `shim/`—must traverse the same universal gate:

```mermaid
flowchart LR
  Callers["Callers\nHuman UI | Root Agent | Vertical Subagent | Optional Shim"] -->|"Unforgeable principal_token\n(bound to principal_id + grant_id + turn_id)"| PEP["PEP: Host Gateway & Proxies\nValidates token, requests PG ticket,\nenforces Boxfile / HTTP / Secret egress"]
  PEP -->|"SQL Transaction\nSET LOCAL ROLE role_runner"| PDP["PDP: PostgreSQL\nRLS + Grant Lattice + Taint Triggers\n+ SECURITY DEFINER Functions"]
  PDP -->|"Authorized / One-Shot Ticket"| Exec["Instruction Execution\nFilesystem | Tape | Local Boxfile | Quarantined curl"]
  PDP -.->|"Denied / Revoked / Tainted"| Deny["ErrUnauthorized / ErrTaintedNetworkSwitch"]
```

- **PDP (Policy Decision Point — PostgreSQL)**:
  - **`Meta Plane` (`role_reassay_root`)**: Registers `Workspace` regions, `Boxfile` manifests, `Preset`s, and encrypted `Secret`s. Zero Meta functions exist in `Run Plane`.
  - **`Run Plane` (`role_runner`)**: Revokes `UPDATE`, `DELETE`, `TRUNCATE` on append-only history tables, revokes direct writes on `file.blobs`/`file.snap_trees`/`tape.events`, and grants `EXECUTE` strictly on `SECURITY DEFINER` instruction functions guarded by `RLS`.
  - **Anti-CAS-Oracle Rule (`File` vs. `Filesystem` Boundary)**: External callers (models, UI, `shim/`) **never** pass raw `blob_sha256` hashes to `File` ISA primitives (`file.read`, `file.splice`). All external addressing enters through `(workspace_id, snap_id, path)` at the `Workspace` `Filesystem` layer (`fs.resolve`), preventing cross-workspace content-deduplication oracle probes.
- **PEP (Policy Enforcement Point — Host Gateway & Local Proxies)**:
  - Before executing any external side effect (`Boxfile` process, `Tape.send` LLM egress, `pkg_registry` proxy, `curl` quarantine proxy), the PEP submits `(principal_token, op, args_sha256)` to PostgreSQL to obtain a **short-TTL, single-use execution ticket** bound to `(grant_id, turn_id, lease_nonce)`.

---

## 2. Deterministic `principal_token` & Turn-Scoped Lifecycle

Every external/RPC interface deterministically passes an unforgeable `principal_token` resolving unambiguously to `(principal_id, grant_id, turn_id)` inside the transaction:

```sql
BEGIN;
SET LOCAL ROLE role_runner;
SET LOCAL reassay.principal_id = '<principal_uuid>';
SET LOCAL reassay.grant_id = '<grant_uuid>';
SET LOCAL reassay.turn_id = '<turn_uuid>';
-- Execute pre-registered SECURITY DEFINER instruction function
COMMIT;
```

1. **Issuance**: Tokens passed to sub-executors are cryptographically random opaque secrets stored hashed (`sha256`) in `run.turn_tokens` with an explicit `expires_at` and bound to a single `(session_id, grant_id, turn_id)`.
2. **Immediate Revocation**: The Gateway sets `revoked = true` the instant a turn finishes, parks on `YieldedTool`, enters `BlockedHuman`, switches `Preset`, or enters `Halted`.
3. **Transaction Rollback Safety**: `SET LOCAL` credentials reset automatically on `COMMIT` or `ROLLBACK`.

---

## 3. Parent-Configured Subagent Grant Lattice (Zero-Merge Vertical Authority)

A core design requirement of `Authority` is allowing a parent agent (or human orchestrator) to **mint tightly scoped subagent permissions** matching an explicit task and acceptance contract:
$$\mathcal{C} = \langle \text{allowed\_ops} \subseteq \Sigma_0,\; \text{exempt\_exec},\; \text{wp\_scopes}: \text{Map}[\text{wp\_id} \to (\text{mode} \in \{\text{NONE}, \text{RO}, \text{RW}\},\; \text{path\_prefixes}[]) ],\; \text{net\_domains},\; \text{secret\_refs},\; \text{max\_depth} \rangle$$

### 3.1 Monotonic Vertical Attenuation (`BEFORE INSERT` Trigger)
Whenever a parent spawns a child vertical subagent:
$$\mathcal{C}_{\text{child}} = \mathcal{C}_{\text{parent}} \sqcap \mathcal{C}_{\text{req}}, \qquad \text{child.max\_depth} \le \text{parent.max\_depth} - 1$$
- Every child grant narrows `allowed_ops`, `exempt_exec`, `wp_scopes` (both `mode` and allowed `path_prefixes`), `net_domains`, `secret_refs`, and `max_depth`.
- A parent can never delegate authority it does not hold, and a child can never widen its own scope.

### 3.2 Authority Support for Strictly Two Vertical Patterns (No Merging)
1. **Pattern 1 — Completely Isolated Parallel Execution (`Isolated Partition`)**:
   - Parent mints sibling grants that are either **purely read-only (`mode = RO`)** or carry **statically disjoint `path_prefixes`** (e.g., Child A has `RW` on `["src/parser/"]`, Child B has `RW` on `["tests/parser/"]`).
   - PostgreSQL rejects any `splice`/`rm`/`mv` outside the grant's `path_prefixes` at the PDP, eliminating cross-child write conflicts and making branch merges unnecessary.
2. **Pattern 2 — Central-Acceptance Competition (`Best-of-N Competition`)**:
   - Parent mints $N$ identical attenuated grants against $N$ isolated `checkout_copy(base_snap_id)` branches for the exact same task + acceptance criteria.
   - Children cannot read or write each other's branches; only the parent holds authority to invoke `adopt_winner_snap(parent_branch, winning_candidate_snap_id)` after central verification.

---

## 4. Two-Room Information-Flow & Taint Monotonicity

1. **Static Two-Room Rule (Trigger on `run.session_grants`)**:
   $$\text{grant.net\_domains} \neq \emptyset \;\Longrightarrow\; \forall w \in \text{PrivateWorkspaces},\; \text{grant.wp\_scopes}[w].\text{mode} = \text{NONE}$$
2. **Dynamic Taint Monotonicity (Enforced on `tape.tapes` & `run.sessions`)**:
   - Every `Tape` carries a monotonic boolean `tainted_private` (inherited monotonically across `/compact`, `Preset` switch, rewind copy, or child spawn carrying parent context).
   - Executing any private `Workspace` read permanently flips `tainted_private := true`.
   - **Hard Invariant**: $\text{tape.tainted\_private} = \text{true} \;\Longrightarrow\; \text{active\_grant.net\_domains} = \emptyset$. Attempting to switch a tainted session to a networked `Preset` or spawn a networked child with tainted context fails immediately (`ErrTaintedNetworkSwitch`).
3. **Use-Only `Secret` Broker**:
   - `meta.secrets` stores `AES-256-GCM` ciphertext inaccessible to `role_runner`. At TLS egress, the PEP verifies `(secret_ref, target_host)` against `grant_id`, injects headers in memory, and scrubs responses via linear-time Aho-Corasick (`[REDACTED]`).

---

## 5. Roadmap Gate: Destructive Operations (Post-Proof Only)

Phase 1 permits only reversible `Filesystem` mutations and local `Boxfile` exemptions. Supporting explicitly registered **Destructive / Irreversible Operations** (permanent purge, external mutating API/deployments, remote `git push`) via dedicated descriptors + mandatory `BlockedHuman` interlocks remains gated until `Spec_Authority.tla` and the PDP/PEP boundary are verified by TLC and validated in practice.
