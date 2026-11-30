# Cross-Cutting System: Universal Instruction Authority and Principal Tokens

> **Module Boundary**
> - **Owns**: Universal instruction-level authorization across all modules (`Filesystem`, `Tape`, `Boxfile` exemptions, Quarantined `curl`), deterministic interface principal-token resolution, PostgreSQL `ROLE`/`RLS` attenuation lattice, Use-Only `Secret` broker, and post-proof gating rules for future destructive operations.
> - **Verified By**: [`../../spec/Spec_SingleWriterTape.tla`](../../spec/Spec_SingleWriterTape.tla) (`MonotonicGrantLattice`).

---

## 1. Universal Instruction-Adapted Authority (Decoupled from Domain Modules)

Authority is **not** a property of `Tape` or any single backend module. It is a universal cross-cutting gate positioned in front of **every** registered instruction (`cat`, `sed`, `rm`, `create`, `append`, `send`, `Boxfile` toolchains, `curl`).

```mermaid
flowchart LR
  Callers["Interface Callers\nHuman UI | Root Agent | Vertical Subagent | Shim"] -->|"Deterministic Principal Token\n(locates principal_id + grant_id)"| Gate["Universal Authority Gate\nPostgreSQL ROLE + RLS + Input Schema"]
  Gate -->|"Authorized"| Dispatch["Instruction-Adapted Definer\nFilesystem | Tape | Boxfile Exec | Quarantine"]
  Gate -.->|"Unauthorized Op / Mode / Depth"| Deny["ErrUnauthorized"]
```

### 1.1 Deterministic Principal Token Propagation
Although internal storage tables never receive ad-hoc `Permission` structs from business logic, every external/RPC interface (`HTTP/IPC UI endpoint`, `Vertical Subagent spawner`, `reassay_shim` loopback bridge) **must deterministically pass an unforgeable `principal_token`**.
At the gateway boundary, `principal_token` resolves unambiguously to `(principal_id, grant_id)` and binds transaction-locally inside PostgreSQL:

```sql
BEGIN;
SET LOCAL ROLE role_runner;
SET LOCAL reassay.principal_id = '<principal_uuid>';
SET LOCAL reassay.grant_id = '<grant_uuid>';
-- Execute pre-registered SECURITY DEFINER instruction function
COMMIT;
```

- **Physical Dual-Plane Split**:
  - **`Meta Plane` (`role_reassay_root`)**: Registers `Workplace` regions and `Boxfile` manifests, publishes `Preset`s, manages encrypted `Secret`s. Zero Meta instructions exist in `Run Plane` catalogs.
  - **`Run Plane` (`role_runner`)**: Revokes `UPDATE`, `DELETE`, and `TRUNCATE` on history tables, revokes direct writes on `file.blobs`/`file.snap_trees`, and grants `EXECUTE` solely on `SECURITY DEFINER` instruction functions guarded by Row-Level Security (`RLS`). On `ROLLBACK`, all transaction-local credentials reset automatically.

---

## 2. Instruction-Adapted Grant Lattice (`run.session_grants`)

Permissions adapt directly to instruction families via an immutable grant tuple:
$$\mathcal{C} = \langle \text{allowed\_ops} \subseteq \Sigma_0,\; \text{exempt\_exec},\; \text{wp\_modes}: \text{Map}[\text{wp\_id} \to \{\text{NONE}, \text{RO}, \text{RW}\}],\; \text{net\_domains},\; \text{secret\_refs},\; \text{max\_depth} \rangle$$

1. **Monotonic Vertical Subagent Attenuation (`BEFORE INSERT` Trigger)**:
   Whenever a parent session spawns a **vertical subagent** child node in the session tree, PostgreSQL enforces:
   $$\mathcal{C}_{\text{child}} = \mathcal{C}_{\text{parent}} \sqcap \mathcal{C}_{\text{req}}, \qquad \text{child.max\_depth} \le \text{parent.max\_depth} - 1$$
   A child subagent can never widen allowed instructions, `Boxfile` exemptions, workplace write modes, or secret handles beyond its parent.
2. **Two-Room Exfiltration Invariant (`curl` Quarantine)**:
   If `grant.net_domains` is non-empty, the trigger enforces `wp_modes[wp] = NONE` across all private `Workplace` regions (allowing writes only to `QuarantineInbox`), blocking `cat private_file -> curl ?leak=` exfiltration.
3. **Use-Only `Secret` Broker**:
   `meta.secrets` encrypts credentials with `AES-256-GCM` (inaccessible to `role_runner`). At TLS egress (`Tape.send` or Registry/Quarantine proxy), the broker verifies `(secret_ref, target_host)` against `grant_id`, injects headers in memory, and scrubs responses via linear-time Aho-Corasick (`[REDACTED]`).

---

## 3. Roadmap Gate: Registration of Destructive Operations (Post-Proof Only)

Phase 1 permits only reversible `Filesystem` mutations and sandbox-reconciled `Boxfile` exemptions. Supporting **explicitly registered Destructive / Irreversible Operations** (e.g., permanent purge, external mutating API/deployment calls, remote `git push`) is architecturally feasible via dedicated high-privilege instruction descriptors + mandatory `BlockedHuman` (`HumanGate`) interlocks, **but is strictly deferred until the Universal Authority System and its non-escalation / token-binding invariants are completely specified and formally proved**.
