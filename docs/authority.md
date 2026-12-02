# `authority` *(Unsettled — survey before design)*

> **Status**: Permission modeling is an acknowledged knowledge gap. **Do not treat the sections below as a finished PDP.** Owner direction (2026-12-02): **survey common permission approaches first**, then design (or compose, or defer “再说”). Draft fragments remain for inventory only.
>
> Soft pin until then: agent spawn / delegation is **monotonically non-increasing** (只下不上)—named family only; **no concrete algebra locked**. Stack: context → session(storage) → agent(process) in [`context.md`](context.md) §0 · [`agent_comm.md`](agent_comm.md).
>
> Owner pin: **通讯录 is not a messaging product—it is inter-process permission** (who may address whom), owned by this doc’s eventual PDP. UX name stays in [`agent_comm.md`](agent_comm.md); decision algebra lives here. **Design cue: OS process / IPC permission**, not chat ACLs.

- **Owns (eventual)**: Policy & grants across domains (`filesystem`, `workspace`, `context`, `workflow`, `Boxfile`, `curl`, `allowed_endpoints`, `allowed_apps`), **inter-process send/delegate rights (通讯录)**, turn-scoped tokens / `exec_tickets`, taint / room isolation, Secret broker, destructive-ops gate.
- **Links**: [`filesystem.md`](filesystem.md) · [`concurrency.md`](concurrency.md) · [`schema_and_contracts.md`](schema_and_contracts.md) · [`context.md`](context.md) · [`agent_comm.md`](agent_comm.md).

---

## 0. Survey: common permission approaches (pick / compose / drop)

Shortlist only—what each decides, fit for ReAssay surfaces, tentative stance. **Not a final Authorizer design.**

### 0.1 Classic / product models

| Model | What it decides | Spawn / FS / Two-room / Approvals / IPC fit | Stance |
|---|---|---|---|
| **Object-capability (ocap) + attenuation** | Authority is a transferable token; child gets a **weaker** capability (cannot amplify). | Strong fit for **agent-as-process** spawn and path/ops narrowing; maps to “只下不上” directly. IPC: holding a send-capability to peer P. | **Keep (primary candidate for delegation + IPC)** |
| **Lattice / allow-set meet (∩)** | Privileges live on a lattice; delegation = meet with requested set. | Fits `allowed_ops` ∩, scopes ∩, `max_depth - 1` substrate already reserved in DDL. | **Keep (compose with ocap)** |
| **Bell–LaPadula (BLP)** | Confidentiality MAC: no-read-up / **no-write-down** (*-property). | Gestured by draft Two-Room / private→public write bans; not a full user-clearance product. | **Compose selectively** for confidentiality / exfil—not the whole gate |
| **Biba** | Integrity MAC: no-read-down / no-write-up. | Useful lens for untrusted input (`QuarantineInbox`) vs high-integrity write/exec. | **Compose selectively** for integrity / injection boundary |
| **ACL** | Per-object allow lists (who × what on this path/resource). | Familiar for workspace paths; weak alone for spawn trees and taint. | **Compose** for path/object checks under a capability parent |
| **RBAC** | Roles → permissions; users get roles. | Weak for fine path prefixes and per-spawn attenuation; OK for coarse human-plane roles later. | **Defer** (multiplayer / Phase-4); not spawn core |
| **ABAC** | Attributes (env, taint, time, resource tags) → allow/deny. | Good for `tainted_private`, `data_tier`, ticket TTL—as **side conditions**, not the only model. | **Compose** as predicates on top of capabilities |
| **Macaroons / Biscuits** | Sealed attenuations + caveats on a bearer token. | Close to turn-scoped `principal_token` + `exec_tickets` story; implementation cost. | **Maybe later** for wire tokens; not required to pick PDP shape |
| **RBAC+ACL hybrids** | Roles plus per-object ACL. | Common enterprise default; heavy for single-player multiagent first. | **Drop for v1** |

### 0.2 OS process / IPC lens (owner direction)

Agent ≈ process. Survey **OS permission shapes** before inventing chat-shaped ACLs. Analogues to study (not copy wholesale):

| OS idea | Rough mapping in ReAssay | Notes |
|---|---|---|
| **Process credentials** (uid/gid, capability set, token) | Agent grant + turn `principal_token` | Spawn = fork/exec with **attenuated** credential (只下不上). |
| **Discretionary FS ACL / mode bits** | `wp_scopes` / path prefixes / `allowed_ops` | Object permission on workspace paths. |
| **IPC rights** (who may `kill`/`signal`, connect to a Unix socket, open a pipe end, Mach port send right, Windows process handle + access mask) | **通讯录** = “may this process **send/address** that process?” | Per-process allow-list (or held send-capability), not a global directory. Looking someone up ≠ them being able to talk back (needs reciprocal right / other end’s capability). |
| **Inheritance on fork** | Child grant + optional seed book edges at spawn | Parent explicitly passes rights; child cannot invent wider IPC targets. |
| **No ambient authority** (ocap OS lore: EROS/KeyKOS, Capsicum, seL4 endpoints) | No “any agent may message any peer” | Matches refuse-mesh; discoverability ≠ permission. |

通讯录 rows are therefore **authority state** (IPC allow / send-capability ledger), persisted and audited like other grants—not a side channel owned only by “messaging.” Payload path remains recorded context append / CAS ([`agent_comm.md`](agent_comm.md)); permission check is Authorizer.

### 0.3 OS-IPC deepen (what to keep / drop)

Concrete OS mechanisms to **study for composition**, not to reimplement as a kernel:

| Mechanism | Keep? | Why / how it would show up |
|---|---|---|
| **Linux capabilities (capset) + ambient/inheritable/bounding** | Keep idea | Grant fields = discrete caps; spawn clears ambient, passes only an attenuated inheritable set (只下不上). |
| **Capsicum / CloudABI capability mode** | Keep idea | Entering a turn / Boxfile = capability mode: only pre-opened rights (path prefixes, endpoints) usable. |
| **seL4 / Mach send & recv rights on endpoints** | Keep for IPC | 通讯录 edge ≈ **send right** to peer’s endpoint; return path needs recv or reciprocal send. Dual rights explicit. |
| **Unix domain socket + SO_PEERCRED** | Maybe | Peer authentication after connect; less central if all IPC is mediated by Gateway (we already are). |
| **POSIX signals / kill(2) permission** | Drop as model | Too coarse (same-uid = all signals); ReAssay needs typed ops (delegate vs return vs interrupt). |
| **Windows ACCESS_MASK on process/file handles** | Keep idea | Bitmask of allowed ops on a held handle ≈ `allowed_ops` ∩ path scope on a grant. |
| **setuid / saved-uids** | Drop | Ambient privilege restore fights ocap; human plane is admin token, not setuid. |
| **ACL on named pipes / IPC objects** | Compose lightly | If we ever expose named IPC objects; for v1, book-as-send-cap is enough. |
| **seccomp-bpf / landlock** | Defer to Boxfile OS sandbox | Runtime containment ≠ Authorizer algebra; keep honest Windows notes in §1. |

**Working composition sketch (still unlocked):**

1. **Credential** = immutable `session_grants` row (ops, scopes, net, endpoints, apps, secrets, max_depth) + turn token.
2. **Object check** = path/endpoint under that credential (ACL-under-cap).
3. **IPC check** = sender holds send-right (通讯录 edge) to peer; separate from FS.
4. **MAC overlay** = taint / Two-Room (BLP-ish no-write-down; Biba-ish untrusted-input) as predicates that **further restrict**, never widen.
5. **Human plane** = admin token outside agent credential lattice (like a separate privilege domain, not a parent uid).

### 0.4 Owner questions (blocked — need your call)

Survey cannot finish the Authorizer pin without these. Answer in any order; “再说” is fine.

1. **IPC model:** Is 通讯录 a **ledger of edges** (ACL-ish: rows saying A→B), a **bag of send-capabilities** (ocap: holding a token *is* the right), or **both** (ledger for audit + capability for check)?
2. **Reciprocal spawn:** On parent→child spawn, do we **always** mint both A→B and B→A, only A→B (parent may push; child returns via different channel), or **configurable**?
3. **Inbound control:** Is “not in my book” enough to block being messaged, or do we need an explicit **recv right / refuse list** (OS often separates send vs listen)?
4. **Human vs agent:** Can the human plane inject into any agent context without a book edge, or must admin also appear as a book peer / bypass class?
5. **Interrupt / halt / kill-child:** Same permission as “send message”, a **separate cap** (like `CAP_KILL`), or always allowed down the `parent_session_id` tree only?
6. **Grant widen refusal:** Is meet (∩) the only attenuation, or do we also need **explicit deny** / tombstones that survive parent re-grant?
7. **Two-Room vs labels:** Keep boolean `tainted_private` only, or move toward a small **label lattice** (public / private_approved / local_only) aligned with `data_tier`?
8. **Boxfile:** Does a Boxfile subprocess get a **fresh attenuated grant**, share the session grant, or a **non-agent** containment profile (sandbox only, no 通讯录)?
9. **Windows honesty:** For unsandboxed Job Objects, is the rule “always `WaitingHuman` when tainted”, or a workspace trust flag that **opts into** weaker containment?
10. **Wire tokens:** Stay with opaque `principal_token` + DB `exec_tickets`, or invest in **macaroon/biscuit** caveats later for attenuated delegation across process boundaries?

Until answered: **no new PDP algebra in code**; substrate (`session_grants`, tickets, taint flags) may be wired as data paths only.

### Tentative recommendation (not locked)

**Compose: ocap attenuation + lattice meet for agent grants (including inter-process send rights)**, shaped by **OS process/IPC analogies** (§0.2–0.3), plus **BLP/Biba-style monotonic taint** where Two-Room cares, plus **ABAC-ish predicates** at the PEP. Path ACL under the grant. Treat 通讯录 as **IPC permission**, designed with the same PDP—not a separate product. RBAC/macaroons: later or never for MVP.

Next: owner answers §0.4 → rewrite §1+ as Authorizer pin (or mark subsections 再说). Until then §1–2 = **draft inventory**, not contract. `agent_comm` / `agent_address_book` remain **unscheduled** for implementation.

---

## 1. Core Rules & Design Tradeoffs *(draft inventory — unsettled)*

| Design Choice | Rule | Tradeoff / Open |
|---|---|---|
| **Read-Only First Default** | Every new session, workspace grant, and external app connector defaults to **pure read-only** (`RO`, `read_only`, mutations off); writes and `Boxfile` execution (`exempt_exec`—including `boxfile.run_probe` which runs arbitrary repo code) require explicit opt-in. | Maximizes default safety; adds one explicit toggle before editing or executing repo code. |
| **Per-Operator Local Gate (PDP vs. PEP) & Localhost Hardening** | Each operator checks authority + feasibility locally against the Go Host Gateway **`Authorizer` PDP** (Phase 1–3 SQLite) on its **canonical OS path target**—never raw source text or unvalidated `base_snap_id`. External side effects require a single-use `exec_tickets` row bound to turn-scoped `principal_token` and consumed atomically with `revoked = 0` + `wait_state = 'Ready'` checks. Localhost HTTP binds `127.0.0.1` with strict `Host`/`Origin` allowlists and a per-boot random admin token (anti-CSRF / DNS-rebinding). | Keeps local footprint lean without PG daemon overhead (PG `ROLE`/`RLS` deferred to Phase-4 multiuser). Anti-CAS-Oracle rule forbids raw `blob_sha256` external calls. |
| **Immutable Vertical Grant Attenuation** | `session_grants` is immutable (append-only trigger; never mutated in place). $\mathcal{C} = \langle \text{allowed\_ops} \subseteq \Sigma_{\text{all}},\; \text{exempt\_exec},\; \text{wp\_scopes},\; \text{net\_domains},\; \text{allowed\_endpoints},\; \text{allowed\_apps},\; \text{secret\_refs},\; \text{max\_depth} \rangle$. Child grants attenuate monotonically ($\mathcal{C}_{\text{child}} = \mathcal{C}_{\text{parent}} \sqcap \mathcal{C}_{\text{req}}$, `max_depth - 1`, `allowed_apps` lattice `read_only <= mutating`, `enabled = 1`) with segment-safe OS `path_prefixes`. | Prevents delegated widening, overlapping-mount prefix escapes, and retroactive grant tampering. |
| **OS-Keychain Secret Broker** | API keys & app credentials live **strictly in OS keychain / Gateway memory**—never in SQLite and never inherited by `Boxfile` child envs. PEP looks up `secret_ref` exclusively from the target `meta_endpoints`/`meta_app_connectors` row (never caller-routable to `curl`), injects headers at TLS egress, and scrubs secret strings (`[REDACTED]`). | Protects keys from `Boxfile` env leakage and cross-endpoint routing (exact scrubbing is defense-in-depth, not a substitute for endpoint trust). |
| **Audited Destructive Gate & Windows Honesty** | Physical blob/history purge (mark-and-sweep reachability only), remote `git push`, and mutating external apps require separate authority classes + `WaitingHuman` + bounded wait timeout. **Windows `Boxfile` boundary**: Two-Room network/FS containment against `Boxfile` subprocesses holds under OS sandboxes (Linux `bwrap` / future Docker); on unsandboxed local Windows Job Objects, tainted `Boxfile` runs require `WaitingHuman` or an explicit workspace trust flag. | Keeps security claims honest on Windows while per-call approval UX and Phase-4 multiuser ownership remain open. |

---

## 2. Two-Room Taint Monotonicity & Typed External Exemptions

To block arbitrary exfiltration **without** breaking cloud LLM calls or future external apps, raw network egress is strictly separated from registered typed exemptions:

| Grant Field | Scope | Allowed When `tainted_private = TRUE`? | Governance & Tradeoff |
|---|---|---|---|
| **`net_domains`** | Raw arbitrary HTTP (`curl`) | **NEVER (`net_domains = ∅`)** | Strict Two-Room rule: `net_domains != ∅` requires `NONE` on all private workspaces (and no overlapping/nested `host_path` across private/public workspaces). |
| **`allowed_endpoints`** | Registered LLM APIs (`meta_endpoints`, `enabled = 1`) | **Only `data_tier IN ('local_only', 'private_approved')`** | Lets users approve DeepSeek/OpenAI/Anthropic for private repos while blocking `public_only` routers. |
| **`allowed_apps`** | Registered external apps (`meta_app_connectors`, `enabled = 1`: MCP, future desktop/SaaS apps; **browser remains uncertain/open**) | **Only `data_tier IN ('local_only', 'private_approved')` matching `access_mode`** | *Tradeoff*: `public_only` external connectors are blocked once tainted. **No silent untainted Room-1 delegation** from tainted sessions (free-text `task_contract_json` could smuggle secrets); breaking taint requires explicit `WaitingHuman` payload inspection. |

- **No-Write-Down (`*-property`) & Untrusted Input Integrity**: Grants with `RO`/`RW` on any private workspace—or tainted sessions—cannot hold `RW` on non-private workspaces (`is_private = 0`, `QuarantineInbox`, `Skills`). Conversely, reading `QuarantineInbox` inside sessions holding `RW` or `exempt_exec` requires explicit opt-in or `WaitingHuman` (prompt-injection boundary).
- **Synchronous Pre-Read Monotonic Taint**: Any private workspace read flips `sessions.tainted_private := 1` and `context_streams.tainted_private := 1` **synchronously in SQLite BEFORE returning any byte** (never deferred to post-exec batching), enforced monotonic by SQLite triggers and inherited across `/compact`, `Preset` switch, prefix fork, and child spawns; optional external OTLP export blocks tainted spans unless `localhost` or `private_approved` + redacted.
