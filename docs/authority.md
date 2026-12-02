# `authority` *(Unsettled / AI-Drafted Baseline)*

> **Status**: Permission modeling is currently an unsettled design area and an acknowledged knowledge gap of the author. This specification is **entirely AI-drafted** and is being iteratively revised through real-world usage and feedback.

- **Owns**: Universal policy & grant lattice across all domains (`filesystem`, `workspace`, `context`, `workflow`, `Boxfile`, `curl`, `allowed_endpoints`, `allowed_apps`), turn-scoped `principal_token` + `exec_tickets`, Two-Room taint + No-Write-Down (`*-property`), OS-keychain Secret broker, and audited destructive-ops gate.
- **Links**: [`filesystem.md`](filesystem.md) · [`concurrency.md`](concurrency.md) · [`schema_and_contracts.md`](schema_and_contracts.md).

---

## 1. Core Rules & Design Tradeoffs

| Design Choice | Rule | Tradeoff / Open |
|---|---|---|
| **Read-Only First Default** | Every new session, workspace grant, and external app connector defaults to **pure read-only** (`RO`, `read_only`, mutations off); writes and `Boxfile` execution (`exempt_exec`—including `boxfile.run_probe` which runs arbitrary repo code) require explicit opt-in. | Maximizes default safety; adds one explicit toggle before editing or executing repo code. |
| **Per-Operator Local Gate (PDP vs. PEP) & Localhost Hardening** | Each operator checks authority + feasibility locally against the Go Host Gateway **`Authorizer` PDP** (Phase 1–3 SQLite) on its **canonical physical target**—never raw source text or unvalidated `base_snap_id`. External side effects require a single-use `exec_tickets` row bound to turn-scoped `principal_token` and consumed atomically with `revoked = 0` + `wait_state = 'Ready'` checks. Localhost HTTP binds `127.0.0.1` with strict `Host`/`Origin` allowlists and a per-boot random admin token (anti-CSRF / DNS-rebinding). | Keeps local footprint lean without PG daemon overhead (PG `ROLE`/`RLS` deferred to Phase-4 multiuser). Anti-CAS-Oracle rule forbids raw `blob_sha256` external calls. |
| **Immutable Vertical Grant Attenuation** | `session_grants` is immutable (append-only trigger; never mutated in place). $\mathcal{C} = \langle \text{allowed\_ops} \subseteq \Sigma_{\text{all}},\; \text{exempt\_exec},\; \text{wp\_scopes},\; \text{net\_domains},\; \text{allowed\_endpoints},\; \text{allowed\_apps},\; \text{secret\_refs},\; \text{max\_depth} \rangle$. Child grants attenuate monotonically ($\mathcal{C}_{\text{child}} = \mathcal{C}_{\text{parent}} \sqcap \mathcal{C}_{\text{req}}$, `max_depth - 1`, `allowed_apps` lattice `read_only <= mutating`, `enabled = 1`) with segment-safe physical `path_prefixes`. | Prevents delegated widening, overlapping-mount prefix escapes, and retroactive grant tampering. |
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
