# `authority`: Universal Compiled-Effect Gate, External App Exemptions, Subagent Grants, and Two-Room Taint

> **Module Boundary**
> - **Owns**: Deciding which human, agent, subagent, or service may perform an operation and within which scope across every domain (`filesystem`, `workspace`, `context`, `workflow`, `Boxfile`, `curl`, model inference endpoints, browser/web search, and future external app connectors); separation between **PDP** (Host Gateway `Authorizer` middleware in Phase 1–3 single-writer SQLite; optional PostgreSQL `ROLE`/`RLS`/`SECURITY DEFINER` in Phase 4 multiuser scaling) and **PEP** (Host Gateway execution handlers & local proxies); deterministic turn-scoped `principal_token` + single-use execution tickets; **parent-configured vertical subagent grants** (Mode A disjoint `path_prefixes` and Mode B isolated competition—never multi-writer merges); **Two-Room Taint Monotonicity + No-Write-Down (`*-property`)**; **Typed External Egress & App Exemptions** (`allowed_endpoints` + `allowed_apps`); OS-keychain/memory Use-Only `Secret` broker; and the audited gate for physical purge and destructive/irreversible operations.
> - **Topology**: API boundaries target **multiagent + multiuser**; current runtime operates as **singleplayer + multiagent**.
> - **Key Cross-Concept Rules**:
>   - **Read-Only First; Mutations Disabled by Default**: Every new session, workspace grant, and external app connector defaults to **pure read-only posture** (`mode = RO`, `access_mode = read_only`, mutation ops disabled). Write/mutating capabilities require explicit user/parent opt-in.
>   - **Per-Operator Local Authority & Feasibility**: Permissions are checked against **compiled/rewritten effects inside each operator's own boundary** (paired with its local feasibility/precondition checks; [`filesystem.md`](filesystem.md) §3.2)—never against raw source text alone.
>   - A composed instruction or delegated child agent **cannot gain more authority than its caller**, and permissions must be **rechecked at execution and after resumption** ([`workflow.md`](workflow.md)).
>   - **Permission Locks Only at the Multi-Agent Layer**: At the agent/task layer, cross-agent "locks" are strictly `authority` scope/permission boundaries (e.g., disjoint `path_prefixes`, `RO` grants, single-writer leases)—never blocking concurrency locks that can deadlock across autonomous agents ([`concurrency.md`](concurrency.md)).
>   - **`.gitignore` controls default discovery scope only—never permission** ([`workspace.md`](workspace.md)); [`concurrency`](concurrency.md) does not grant access; [`trace`](trace.md) records every allow/deny/revocation decision.
>   - Reversible `fs.rm` retains underlying immutable `File` blobs for reconstruction ([`execution_history.md`](execution_history.md)); physical purge and external side effects are **separate authority classes**.
> - **Historical Reference**: Exploratory TLA+ model in [`../spec/Spec_Authority.tla`](../spec/Spec_Authority.tla) (retired as a required verification gate; enforced via executable negative security tests and runtime auditing per [`verification.md`](verification.md)).
> - **Schemas**: Exact SQLite-native DDL, invariants, and ticket contracts in [`schema_and_contracts.md`](schema_and_contracts.md).

---

## 1. Universal Compiled-Effect Authorization (PDP vs. PEP)

`authority` is decoupled from `context`, `filesystem`, `workflow`, and UI screens. Every instruction invocation—whether from Human UI, Root `Session`, or Vertical Subagent—must traverse the same universal gate after compilation exposes its exact read/write/external effect footprint:

```mermaid
flowchart LR
  Callers["Callers\nHuman UI | Root Agent | Vertical Subagent"] -->|"Unforgeable principal_token\n(bound to principal_id + grant_id + turn_id)"| PEP["PEP: Host Gateway & Local Proxies\nCompiles effects, validates token,\nrequests PDP ticket, enforces Boxfile/HTTP/App/Secret egress"]
  PEP -->|"Authorizer Check\n+ Single-Writer SQLite Tx"| PDP["PDP: Host Gateway Authorizer (Phase 1-3)\n[Optional PG RLS/ROLE in Phase 4]\nGrant Lattice + Taint + *-Property + Ticket Minting"]
  PDP -->|"Authorized / One-Shot Ticket"| Exec["Instruction Execution\nFilesystem | Context | Boxfile | Approved Endpoints/Apps | Quarantined curl"]
  PDP -.->|"Denied / Revoked / Tainted"| Deny["ErrUnauthorized / ErrTaintedEgress / ErrNoWriteDown"]
```

- **PDP (Policy Decision Point)**:
  - **Phase 1–3 (Local Single-Writer SQLite)**: Enforced centrally inside the Go Host Gateway **`Authorizer` middleware** paired with SQLite `CHECK`/FK constraints and serialized write transactions (`schema_and_contracts.md`). All `meta_*` configuration mutations (`meta_workspaces`, `meta_presets`, `meta_endpoints`, `meta_app_connectors`) require explicit human/admin origin (`Meta Plane`) and are unreachable from agent tool calls (`Run Plane`).
  - **Phase 4 (Optional Multiuser Scaling)**: Mirrors the identical PDP rules into PostgreSQL `ROLE`/`RLS`/`SECURITY DEFINER` when multiuser server isolation is introduced.
  - **Anti-CAS-Oracle Rule (`File` vs. `Filesystem` Boundary)**: External callers (models, UI) **never** pass raw `blob_sha256` hashes to `File` ISA primitives (`file.read`, `file.splice`). All external addressing enters through `(wp_id, snap_id, path)` at `fs.resolve`, preventing cross-workspace content-deduplication oracle probes.
- **PEP (Policy Enforcement Point — Host Gateway & Local Proxies)**:
  - Before executing any external side effect (`Boxfile` process, `context.send` LLM egress, `pkg_registry` proxy, `curl` quarantine proxy, browser/web search, or external app connector), the PEP submits `(principal_token, op, args_sha256)` to the PDP to obtain a **short-TTL, single-use execution ticket** (`exec_tickets`) bound to `(grant_id, turn_id, ticket_nonce)`.

---

## 2. Deterministic `principal_token` & Turn-Scoped Lifecycle

Every external/RPC interface deterministically passes an unforgeable `principal_token` resolving unambiguously to `(principal_id, session_id, grant_id, turn_id)` inside the Host Gateway `Authorizer` before touching SQLite or any external proxy:

1. **Issuance**: Cryptographically random opaque tokens stored hashed (`sha256`) in `turn_tokens` with an explicit `expires_at`, bound to a single `(principal_id, session_id, grant_id, turn_id)`.
2. **Immediate Revocation**: The Gateway marks `revoked = 1` the instant a turn finishes, parks on `YieldedTool`, enters `BlockedHuman`, switches `Preset`, or enters `Halted`.
3. **Resumption Recheck**: Resuming paused or delegated work requires minting a fresh turn token and re-evaluating the current grant, workspace scopes, taint state, and endpoint/app exemptions before any action runs.

---

## 3. Parent-Configured Subagent Grant Lattice (Zero-Merge Vertical Authority)

Let $\Sigma_{\text{all}}$ denote the complete set of registered ReAssay instruction names across Classes 0–4 ([`filesystem.md`](filesystem.md) §4). A parent agent (or human orchestrator) mints tightly scoped subagent permissions matching an explicit task + acceptance contract:
$$\mathcal{C} = \langle \text{allowed\_ops} \subseteq \Sigma_{\text{all}},\; \text{exempt\_exec},\; \text{wp\_scopes},\; \text{net\_domains},\; \text{allowed\_endpoints},\; \text{allowed\_apps},\; \text{secret\_refs},\; \text{max\_depth} \rangle$$
where $\text{wp\_scopes}: \text{Map}[\text{wp\_id} \to (\text{mode} \in \{\text{NONE}, \text{RO}, \text{RW}\},\; \text{path\_prefixes}[])]$.

### 3.1 Monotonic Vertical Attenuation
Whenever a parent spawns a child vertical subagent:
$$\mathcal{C}_{\text{child}} = \mathcal{C}_{\text{parent}} \sqcap \mathcal{C}_{\text{req}}, \qquad \text{child.max\_depth} \le \text{parent.max\_depth} - 1$$
- Every child grant narrows `allowed_ops`, `exempt_exec`, `wp_scopes` (both `mode` and segment-boundary-contained `path_prefixes`, where prefix matching enforces `parent = '' OR child = parent OR child LIKE rtrim(parent, '/') || '/%'` so `"src/app"` never matches `"src/app_secret"`), `net_domains`, `allowed_endpoints`, `allowed_apps`, `secret_refs`, and `max_depth`.
- A parent can never delegate authority it does not hold, and a child or composed workflow step can never widen its own scope.

### 3.2 Authority Support for Strictly Two Vertical Patterns (Zero Merging)
1. **Mode A — Completely Isolated Parallel Execution (`Isolated Partition`)**:
   - Sibling grants are either **purely read-only (`mode = RO`)** or carry **statically disjoint `path_prefixes`** (e.g., Child A has `RW` on `["src/parser/"]`, Child B has `RW` on `["tests/parser/"]`).
   - The PDP rejects any `fs.bind`/`fs.rm`/`fs.mv`/`fs.mkdir`/`fs.rmdir` outside `path_prefixes`, eliminating cross-child write conflicts and removing any need for branch merges.
2. **Mode B — Central-Acceptance Competition (`Competitive Selection`)**:
   - Parent mints $N$ identical attenuated grants against $N$ isolated `eh.fork(base_snap_id)` branches for the same task + acceptance criteria.
   - Children cannot read or write each other's branches; only the parent holds authority to invoke `eh.adopt_winner(parent_branch, expected_base_snap, winning_candidate_snap_id)` after central verification.

---

## 4. Two-Room Taint Monotonicity & Typed External Egress / App Exemptions

To prevent arbitrary data exfiltration **without** blocking legitimate cloud LLM calls, browser/web search, or future external app integrations, `authority` strictly separates **raw arbitrary network egress** from **explicitly typed, user-approved external capability exemptions**:

### 4.1 Three Separate External Egress Classes

| Grant Field | Scope | Allowed Under `tainted_private = TRUE`? | Governance Rule |
|---|---|---|---|
| **`net_domains`** | Raw/arbitrary HTTP (`curl` quarantine proxy, untrusted web fetches) | **NEVER (`net_domains = ∅`)** | Strict Two-Room isolation; any private workspace read forbids raw HTTP egress permanently on that context. |
| **`allowed_endpoints`** | Registered LLM inference endpoints (`meta_endpoints`: DeepSeek, OpenAI, Anthropic, Gemini, OpenRouter, Volcengine, local Ollama) | **Only if `endpoint.data_tier IN ('local_only', 'private_approved')`** | Every endpoint declares `data_tier` (`local_only` \| `private_approved` \| `public_only`). Solves cloud LLM MVP (e.g., user marks DeepSeek official API `private_approved`) while blocking untrusted routers (`public_only`). |
| **`allowed_apps`** | Registered external software & app connectors (`meta_app_connectors`: **Browser / Web Search**, IDE/docs/notes/issue trackers, future MCP & desktop/SaaS apps) | **Only if `app.data_tier IN ('local_only', 'private_approved')` AND action matches granted `access_mode`** | Each registered app declares `data_tier` (`local_only` \| `private_approved` \| `public_only`) and `access_mode` (`read_only` \| `mutating`). Untrusted public web search (`public_only`) is blocked once tainted (or must run in a clean untainted Room-1 subagent that hands back results without seeing private files); explicitly approved private apps may run within their attenuated scope. |

### 4.2 Hard Information-Flow Invariants
1. **Static Two-Room Rule (Raw Network Isolation)**:
   $$\text{grant.net\_domains} \neq \emptyset \;\Longrightarrow\; \forall w \in \text{PrivateWorkspaces},\; \text{grant.wp\_scopes}[w].\text{mode} = \text{NONE}$$
2. **No-Write-Down (`*-property`, Preventing Cross-Workspace Laundering)**:
   - Any grant holding `RO` or `RW` on a private workspace—or any session whose active context has `tainted_private = TRUE`—is **forbidden from holding `RW` on any non-private workspace** (such as `QuarantineInbox` or shared public `Skills`), preventing tainted sessions from laundering private data into an untainted workspace.
3. **Dynamic Taint Monotonicity (Enforced on `context_streams` & `sessions`)**:
   - Every `context` carries a monotonic boolean `tainted_private` (inherited monotonically across `/compact`, `Preset` switch, prefix fork/rewind, or child spawn carrying parent context).
   - Executing any private `Workspace` read permanently flips `tainted_private := TRUE`.
   - **Hard Egress Invariant**: Once `context.tainted_private = TRUE`:
     - `active_grant.net_domains` must be `∅`;
     - Every `context.send` target must belong to `active_grant.allowed_endpoints` with `data_tier IN ('local_only', 'private_approved')`;
     - Every external app invocation (browser search or future app) must belong to `active_grant.allowed_apps` with `data_tier IN ('local_only', 'private_approved')`;
     - Any optional external OTLP telemetry export blocks tainted spans unless the collector is `localhost`-only or explicitly configured `private_approved` with message/status redaction ([`trace.md`](trace.md)).
   - Violating any of these rules fails closed immediately (`ErrTaintedEgress` / `ErrTaintedNetworkSwitch`).
4. **Clean Subagent Pattern for Public Browser Search**:
   - When a tainted private coding session needs public web/browser search (`public_only`), the parent may spawn an **untainted Room-1 subagent** with fresh empty context (`tainted_private = FALSE`), `wp_scopes[private] = NONE`, and strictly bounded query input (human-reviewed or policy-checked), returning sanitized public search results into the parent context without granting the browser connector access to private files.

### 4.3 OS-Keychain / Memory Use-Only `Secret` Broker
- **Never Store Secrets Inside SQLite**: Because local `Boxfile` processes on Windows run without OS filesystem sandboxing ([`workspace.md`](workspace.md) §2.1), API keys and app credentials live **strictly in the OS keychain (Windows Credential Manager / macOS Keychain / Linux Secret Service) or Gateway process memory**—never inside the SQLite database file and never inherited by `Boxfile` child environments.
- At TLS egress, the PEP verifies `(secret_ref, target_host)` against `grant_id`, injects auth headers in memory, and scrubs exact configured secret strings (`[REDACTED]`) from tool outputs and traces. Secrets are never persisted in `context`, `execution_history`, `trace`, or `experiment` records.

---

## 5. Audited Gate for Destructive Operations & Open Multiuser Questions

- **Audited Destructive Ops Gate**: Phase 1–2 permits reversible `Filesystem` mutations, local `Boxfile` exemptions, and explicitly approved read-only endpoints/apps. Explicitly registered **Destructive / Irreversible Operations** (physical purge of retained blobs/history, mutating external apps/webhooks/deployments, remote `git push`) belong to separate authority classes gated behind mandatory `BlockedHuman` interlocks and bounded wait timeouts ([`concurrency.md`](concurrency.md)) **only after** negative security tests + Phase 1–3 runtime auditing confirm zero authority/taint leaks.
- **Open Multiuser & UX Items**: Per-call approval granularity for future external apps, persistent vs. ephemeral grant UX, multiuser workspace ownership, cross-user delegation/revocation semantics, and secret isolation under Phase-4 multiuser operation remain open as APIs evolve toward multiuser deployment.
