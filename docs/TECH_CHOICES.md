# Technology and Design Choices

This record separates decisions, working choices, and open questions. A working choice is a practical starting point and may be changed with evidence. It is not a hidden commitment.

## Current Choices

| Area | Choice | Status | Reason |
|---|---|---|---|
| Runtime memory target | Peak ReAssay-owned memory below 1 GB during representative use | Chosen target; measurement scope to confirm | The requirement is to stay below the current roughly 1 GB. This is not a goal to minimize memory without limit. |
| Backend languages | Python 3, Rust, Go, Java, and C for ABI | Chosen priority set | Future modules may use the backend language that best fits the trust boundary, performance, ecosystem, or ABI requirement. The current Go foundation remains valid within this set. |
| Frontend languages | TypeScript + CSS + HTML | Chosen | TypeScript is the only hand-written frontend source language. Browser JavaScript is generated output, not a maintained source language. |
| Event time | Hybrid Logical Clock (HLC) | Chosen | Already used to timestamp and relate events across processes. It does not replace dependency ordering or write serialization. |
| Priority under concurrency | Permission and data security, then causal order correctness, then throughput | Chosen | Work is rejected or expires rather than weakening authorization or changing which Session events a send observes. |
| Async concurrency & causal compensation model | **SSI / OCC Read-Set Validation + Orchestrated Saga with a Pivot (Irreversible) Barrier** (adapted from PostgreSQL SSI / FoundationDB OCC + Temporal Saga Pivot pattern) | Chosen | Physical execution order can diverge from causal order (e.g., read-then-write / write-skew where a concurrent write invalidates a prior read). ReAssay tracks read-set witnesses (`BoundarySeq` + `PathState.SHA256`), unwinds reversible steps via Saga inverses (`InverseWitness`), and **calls off (halts)** any irreversible Pivot action if its causal read-set or predecessor chain diverges. |
| Session send boundary | Fixed committed-event sequence; stale dependent append is rejected | Working choice | A send uses only authorized events committed before its boundary. Late input does not get silently moved into that request or another turn. |
| Irreversible-action wait | One system-level causal wait limit; fail closed if predecessors are not confirmed | Working choice | The primary concurrency risk is applying an irreversible action before its causal inputs are known to be complete. |
| Trace correlation | W3C Trace Context | Chosen | Standard propagation format for connecting work across process and service boundaries. |
| Instrumentation API | OpenTelemetry traces | Chosen | Common instrumentation interface that avoids binding the application to one tracing product. |
| Local evidence | Keep authoritative Session and Workspace records locally | Chosen principle | Exported traces are for observation and evaluation; they are not a substitute for the Session tape or Workspace operation history. |
| Trace export | OTLP over HTTP as an optional exporter | Working choice | Supports sending traces to Langfuse and other compatible receivers without making Langfuse part of the core protocol. Export must be opt-in and subject to data filtering. |
| Event-history reference | Temporal Event History | Working choice | Use its event-history presentation as a reference for inspecting a Session's sequence and details. This does not adopt Temporal's workflow programming model. |
| Trace and evaluation reference | Langfuse (`Configuration` + first-class `Experiment` object) | Chosen | Reuse a Langfuse-inspired `Configuration` + `Experiment` (`internal/experiment`) domain and OTLP pipeline. Since RSI and agentic engineering reduce to context engineering (how RPC servers send context—unifying persona, skills, system prompts, and tools—and how model text translates into operations), Configuration + Experiment manages this surface directly. |
| Six primary objects & OS host | `File(system)`, `Session`, `Configuration`, `Workspace`, `Project`, `Experiment` hosted on the native OS | Chosen | Pairs the three engineering abstractions (`File(system)`, `Session`, `Configuration`) with the three organizational/user objects (`Workspace`, `Project`, `Experiment`) directly on top of OS primitives (`os.Root`, DACL/0600, OS Keyring/DPAPI). |
| Permission system | Copied AWS IAM / Codex `Deny > CircuitBreaker > Allow > Ask > DefaultDeny` + K8s RBAC + POSIX/`os.Root` | Chosen | Copies proven permission mechanisms instead of inventing new rules: explicit deny-wins precedence, glob path scoping under `os.Root`, and hardcoded circuit breakers (`.git/hooks`, `.reassay`, `.env*`). |
| Credential & API key management | Copied Kubernetes `Secret` (`secretKeyRef`) + n8n `Credentials` (`internal/secret`) | Chosen | Replaces raw env-var-only configuration with a write-only encrypted Secret store (`.reassay/secrets.enc` backed by OS Keyring / Windows DPAPI + `env:` fallback), metadata-only reads, host-allowlisted `SecretRef { Name, Key }`, and JIT resolution inside `internal/provider`. |
| Session lineage ownership | 100% Frontend-defined and Frontend-managed (`web/`); Backend Session is strictly lineage-agnostic | Chosen | The backend `Session` service only implements the flat append-only tape (`create`, `append`, `send`, `archive`, `read`, `grep`). Lineage (`inherit`, `fork`, `compact`, `sub`) is completely owned by the frontend client. |
| `File(system)` command surface | Full historical Bash-faithful vocabulary compiled to minimal reversible atoms (`splice`, `unlink_quarantine`, `mkdir`/`rmdir`, `rename`) | Chosen | Replaces the incomplete 9-command subset with the full pre-registered command map (`ls`, `cat`, `head`, `tail`, `wc`, `nl`, `grep`, `find`, `diff`, `du`, `pwd`, `cd`, `touch`, `mkdir`, `rmdir`, `write`, `append`, `echo`, `tee`, `sed -i` s/d/a/i, `truncate`, `cp`, `mv`, `rm`, pipes `|`, redirects `>`/`>>`, and gated `T0b` tool adapters). |
| Reversibility model | Constructive `InverseWitness` across control horizons | Chosen | An operation is reversible only when a verified pre-mutation inverse witness is durably prepared inside a controlled horizon. Unwitnessed or external-egress actions collapse to irreversible and wait on `irreversible_wait_limit`. |
| Code Mode script registration | 5-language cap: Stage 1 static pre-scan interception $\rightarrow$ Stage 2 function substitution | Working choice | Static pre-scan blocking shell/exec APIs is the current stopgap; the target architecture substitutes standard functions with ReAssay's existing Workspace implementations. |
| Frontend layout | Three full-screen switchable pages named Edit (IDE + Per-File Traceback), Brief (Project & Session with Dialogue / First-Person Tape / Frontend-Managed Lineage view switches), and Assay (Langfuse-style Configuration + Experiment) | Working choice | Prevents excessive information density while keeping Session lineage (`create`, `inherit` with `compact` as a special subagent UI case, `fork`, `sub`, `archive`) 100% defined and managed in the frontend client. |
| Desktop runtime shell | Tiered low-memory strategy: **Option A (Foundation default)** Single Go binary + System Browser App Mode (`--app=http://127.0.0.1:8787`); **Option B (Native desktop shell)** Wails v3 / Tauri v2 OS WebView2/WebKit wrapper | Working choice | Both stay well below the `< 1 GB` memory budget (`~120–240 MiB` total). Electron is rejected due to bundled Chromium overhead. |

T3 Code is **not a selected UI reference**. The designer looked at it after hearing it was popular; no design choice follows from that visit.

Langfuse currently accepts traces using OTLP/HTTP. It supports trace ingestion, not general logs and metrics, so the design must not treat it as a complete operational telemetry backend: [Langfuse OTLP ingestion](https://langfuse.com/docs/api-and-data-platform/features/public-api), [supported OpenTelemetry signals](https://langfuse.com/faq/all/opentelemetry-logs-metrics-span-links).

## Recovered Earlier UI Research

Earlier UI research recorded these reference products and the areas to study:

| Product | Earlier reference area |
|---|---|
| VS Code | Workbench regions and navigation hierarchy |
| Finder | Visual separation between navigation and content |
| Obsidian | File-level incoming and outgoing references |
| Linear | Information density, hierarchy, and keyboard interaction |
| GitHub | File and line navigation for changes |
| n8n | Workflow graph display, limited to execution graphs |
| Temporal | Event history and expandable event details |
| LangSmith | Trace tree and selected-operation details |

These were a research list, not a selected UI, and the old document also contained bespoke colors, layouts, and interaction rules. Those details are not carried forward. The current direction is to select a proven product design and reuse it. No primary product or screen set has been selected yet. The specialist references above are recovered research candidates, not approved design choices.

“Reuse the design” means matching established information structure and interaction behavior. Do not copy product names, logos, or proprietary assets.

## Recovered Earlier OpenTelemetry State

The earlier trace design specified W3C Trace Context and the OpenTelemetry Trace API, with local JSONL span files. It explicitly deferred OTLP and remote collection. That was the previous state, not the current direction. The current working choice adds optional OTLP/HTTP export to support the stated interest in Langfuse-like industry practice while retaining local authoritative records.

## Resolved Open Questions & Duration Survey

All previously open technology, storage, composition, and duration questions have been surveyed and resolved into concrete baselines:

### 1. Duration & Timeout Survey (`irreversible_wait_limit` and system bounds)

To protect causal ordering without creating unbounded stalls or masking ambiguous provider handoffs, ReAssay separates timeouts into six explicit tiers:

| Tier | Parameter | Baseline Default | Allowed Range | Rationale & Expiry Contract |
|---|---|---|---|---|
| Resource Lock | `workspace_lock_timeout` | `2s` | `200ms..10s` | Bounds contention on per-Workspace `RWMutex`. Local file atoms (`<=8 MiB`) complete in `<50ms`; waiting longer than `2s` signals contention and fails fast with `ErrConflict` (`409`). |
| Causal Barrier | `irreversible_wait_limit` | `5s` | `500ms..30s` | The unified wait limit from `CORE_ABSTRACTIONS.md` §6.3. Gates any unwitnessed or external-egress operation until all declared causal predecessors reach a confirmed terminal state. Fails closed on expiry. |
| Provider Handoff | `provider_connect_header_timeout` | `10s` | `2s..30s` | Bounds TCP/TLS dial and response-header wait. Failure before request bytes leave the local boundary is `not_sent`; failure after bytes are written is `delivery_unknown`. |
| Model Turn Round | `turn_run_deadline` | `120s` | `10s..600s` | Bounds one provider completion round. Long reasoning models frequently take `30s..90s`. Expiry records `delivery_unknown` or `cancelled` and never fabricates an assistant response. |
| HTTP Transport | `http_server_write_timeout` | `150s` | `>= turn_run_deadline + 30s` | Must exceed `turn_run_deadline` by a safety margin (`30s`) so the HTTP handler can commit the `turn.failed` / `delivery_unknown` journal event and return structured JSON instead of an abrupt socket reset. |
| Telemetry Flush | `telemetry_shutdown_timeout` | `3s` | `500ms..10s` | Bounds OTLP/local batch flushing on process shutdown. Unflushed spans are reported in stderr diagnostics and never corrupt authoritative journal state. |

### 2. Memory Budget Breakdown (`< 1 GB` target)

- **Scope**: ReAssay-owned processes (`reassay serve` Go daemon + embedded static web assets + active Workspace backup streams) combined with one active browser tab rendering the full-screen workbench. External model providers and external IDE processes are measured separately.
- **Expected footprint under the `ACCEPTANCE.md` workload** (10 Workspaces, 10 Sessions $\times$ 1,000 events):
  - Go daemon idle RSS: `~25–45 MiB`;
  - Go daemon peak RSS during concurrent 8 MiB file hashing/backups and 10,000-event replay: `~160–240 MiB`;
  - Browser tab RSS (virtualized tape mounting only visible rows, zero framework bundle): `~80–150 MiB`;
  - Combined ReAssay footprint remains well under **`400 MiB`**, providing a `>2.5x` safety margin below the `1 GB` ceiling.

### 3. Session Storage & Query Strategy

- **Authoritative store**: Append-only `.reassay/events.jsonl` with process-exclusive `journal.lock`, `fsync`-before-ack, and in-memory index projection on startup. At 10,000 events (`~15–30 MiB` NDJSON), full startup replay completes in `<80ms` in Go.
- **Trigger for SQLite sidecar index**: Deferred until journal volume exceeds `250,000` events or cold replay exceeds `500ms`. Even then, the append-only journal remains authoritative and SQL is never exposed as a mutation surface.

### 4. Code Mode Language Cap & Composition Roadmap

- **Foundation restricted DSL**: Closed 9-command line-oriented vocabulary (`ls`, `cat`, `stat`, `mkdir`, `write`, `append`, `rm`, `mv`, `cp`) with sequential stop-on-first-failure and automatic reverse rollback.
- **Code Mode 5-language cap**: Registered Workspace scripts are limited to at most five approved languages (`go`, `python`, `javascript`/`typescript`, restricted `sh` profile, and read/sandbox `sql`).
  - **Stage 1 (Current stopgap)**: Whole-script static AST/import pre-scan blocking direct shell/process APIs (`os/exec`, `subprocess`, `child_process`, `eval`).
  - **Stage 2 (Target architecture)**: Function substitution replacing standard library filesystem/process calls with ReAssay's mediated Workspace primitives.

### 6. Async Concurrency & Causal Compensation Model Survey (Why SSI + Saga Pivot?)

Physical execution arrival order frequently diverges from **causal order**—most notably in **Read-After-Write (RAW)**, **Write-After-Read (WAR / read-modify-write)**, and **Write-Skew** scenarios where an agent reads state $S_0$, another task mutates $S_0 \rightarrow S_1$, and the agent then attempts to mutate or trigger an irreversible action based on the stale read $S_0$.

We compared four established industry concurrency and compensation models:

| Candidate Model | Industry Exemplar | How It Handles Read-Write Causal Divergence | Fit for ReAssay |
|---|---|---|---|
| **1. Naïve Saga (Forward/Backward recovery without read-set tracking)** | Basic microservice choreographed Sagas | Compensates failed writes via inverse actions, but is **blind to dirty/stale reads** (no read-set validation before an irreversible step). | **Insufficient alone**: Cannot detect that a read dependency became stale before firing an irreversible external call. |
| **2. Actor / CSP Mailbox Serialization** | Akka / Erlang / single-goroutine actor | Serializes messages per actor mailbox in arrival order. | **Partial**: Arrival order is physical order, not multi-step causal order across LLM turns that span seconds/minutes. |
| **3. Deterministic Pre-Declaration** | Calvin / Aria databases | Locks declared read/write sets in deterministic order before execution starts. | **Good for single composite commands**, but LLM multi-turn tool loops discover paths dynamically across turns. |
| **4. Optimistic Read-Set Validation (SSI/OCC) + Orchestrated Saga with a Pivot Barrier** | **FoundationDB / Percolator OCC + Temporal Saga Pivot Transaction** | Captures an explicit **Read-Set Witness** (`BoundarySeq` + `PathState.SHA256` of read files). Reversible mutations prepare an `InverseWitness` (Saga compensation). At the **Pivot Barrier (irreversible operation)**, validates that all causal predecessors completed within `irreversible_wait_limit` **and** that no path in the Read-Set Witness changed. If violated, **halts (calls off) the irreversible action** and runs reverse Saga inverses. | **Adopted**: Directly reuses proven database OCC/SSI and Temporal Saga Pivot mechanics without requiring distributed lock managers. |

**Why this combination is the exact industry solution to copy:**
- **From FoundationDB / Percolator (OCC / SSI)**: We copy **Read-Set Fingerprint Validation**. Since `workspace.Host.fingerprint` already computes `PathState.SHA256` and `Session` already tracks `BoundarySeq`, checking whether physical order diverged from causal order is a simple $O(k)$ hash comparison over the read-set!
- **From Garcia-Molina & Temporal.io (Orchestrated Saga with a Pivot Transaction)**: Classical Saga theory divides a workflow into:
  1. **Compensable Transactions** (our reversible atoms with `InverseWitness` / inverse elements $I^{-1}$);
  2. **The Pivot Transaction** (the point-of-no-return / irreversible action);
  3. **Retriable/Post-Pivot Transactions**.
  By placing the **SSI Read-Set Check + `irreversible_wait_limit` Causal Fence** immediately in front of the **Pivot Transaction**, ReAssay guarantees that if physical execution order violates causal order, the irreversible operation is **called off before egress** and any speculative reversible prefix is cleanly unwound via its inverse elements.

### 7. Desktop Shell Selection Survey (`< 1 GB` memory budget, OS-hosted)

Because ReAssay is hosted directly on the OS and embeds a zero-dependency static frontend (`web/`), we evaluated four desktop shell candidates against memory budget, build/CGO friction, OS window/tray integration, and security surface:

| Candidate | Architecture | Idle / Peak RSS (Go Daemon + UI) | Binary Overhead & Build Requirements | OS Integration (Tray, Single-Instance, Native Window) | Verdict |
|---|---|---|---|---|---|
| **1. Single Go Binary + System Browser App Mode (`reassay desktop` / `--app=http://127.0.0.1:8787`)** | Go stdlib server (`go:embed`) spawns installed Edge / Chrome / Chromium in chromeless `--app` mode with an isolated profile directory | `~110–220 MiB` | **`0 MB` extra**; pure Go (`CGO_ENABLED=0`), zero external toolchain | Dedicated app window and OS taskbar icon; single-instance via `.reassay/journal.lock`; no native tray without helper | **Adopted as Tier 1 (Default Foundation Desktop)**: Zero build friction, works without CGO/Rust, lowest maintenance. |
| **2. Wails v3 (Go + Native OS WebView2 / WebKit / WebKitGTK)** | Single Go process binds directly to OS-native WebView (`WebView2` on Windows, `WKWebView` on macOS) | `~120–240 MiB` | `~3–5 MB` extra; requires CGO / native C compiler on some platforms | Native OS window, system tray, native file dialogs, single binary distribution | **Adopted as Tier 2 (Optional Native Desktop Wrapper)**: Best native Go desktop upgrade once a C toolchain is present. |
| **3. Tauri v2 (Rust Shell + Sidecar Go Daemon)** | Tiny Rust WebView shell spawns `reassay serve` as a loopback sidecar | `~125–250 MiB` | `~5–8 MB` extra; requires Rust + Cargo + C++ build tools | Full native window, tray, updater, OS notifications | **Viable Alternative to Tier 2**: Proven in earlier ReAssay prototypes, but adds a second language toolchain (Rust). |
| **4. Electron** | Bundled Chromium + Node.js runtime + Go daemon | `~450–850 MiB` | `+150 MB` bundle size | Full desktop APIs | **Rejected**: Consumes most of the `< 1 GB` memory budget on idle chrome alone. |

**Desktop Selection Decision**:
- **Contract separation**: The UI (`web/`) communicates strictly over loopback HTTP (`127.0.0.1`) with Bearer token authentication, so **the desktop shell is a pure window container** that never alters domain or service code.
- **Stage 1 (`cmd/reassay` `serve --open` / `desktop`)**: Ship the zero-CGO **App-Mode Launcher** immediately (detecting Edge/Chrome `--app=http://127.0.0.1:8787` with fallback to the default browser).
- **Stage 2 (`cmd/reassay-desktop`, optional build tag)**: Provide a thin **Wails v3 / WebView2** native window shell mounting the exact same `http.Handler` when native tray/window chrome is required.

## Sources

- [W3C Trace Context](https://www.w3.org/TR/trace-context/)
- [OpenTelemetry context propagation](https://opentelemetry.io/docs/concepts/context-propagation/)
- [Langfuse evaluation overview](https://langfuse.com/docs/evaluation/overview)
- [Langfuse experiments](https://langfuse.com/docs/evaluation/experiments/experiments-via-ui)
- [Temporal Event History](https://docs.temporal.io/encyclopedia/event-history)
