# Core Abstractions

This document defines the normative technical contract for ReAssay's **six first-class domain objects** hosted on the **Operating System (OS)**: **`File(system)`**, **`Workspace`**, **`Project`**, **`Session`** (special append-only definition), **`Configuration`** (including K8s/n8n-style `Secret` references), and **`Experiment`**, together with its copied OS/IAM permission model. The terms **MUST**, **MUST NOT**, and **MAY** are normative.

## 0. Six Primary Objects Hosted on the OS

ReAssay is hosted directly on the native Operating System. It organizes state around six first-class objects across two paired layers:

1. **`File(system)` $\leftrightarrow$ `Workspace`**: `File(system)` is the underlying engineering substrate (the pre-registered Bash-faithful command grammar and minimal reversible atomic operators); `Workspace` is the user-facing registered environment that binds a `File(system)` root (or an application adapter such as a browser/Blender) to OS-enforced confinement (`os.Root`) and permission grants.
2. **`Session` (Special Definition)**: Strictly an append-only conversation tape on the backend (`create`, `append`, `send`, `archive`, `read`, `grep`). **The backend is 100% agnostic to Session lineage (`inherit`, `fork`, `compact`, `sub`); lineage is defined, persisted, and managed purely by the frontend client.**
3. **`Configuration` (with K8s/n8n `Secret` Reference)**: Immutable numbered revisions unifying outbound/inbound context-engineering traits (`persona`, `skills`, `system_prompt`, `tools`) and binding API keys exclusively via a **Kubernetes `Secret` / n8n `Credentials` `secret_ref` (`secretKeyRef`)** mechanism.
4. **`Project`**: Reusable ordered reference list of `workspace_id`s without copying or owning Workspace contents.
5. **`Experiment`**: First-class evaluation object that binds a Project, dataset/task cases, candidate `Configuration` revisions (arms), and reproducible execution/trace comparison results.

## 1. Workspace and `File(system)`

### 1.1 Definition

A **Workspace** is a registered environment in which work can be inspected or changed. A filesystem is the common Workspace type. Other applications, such as a browser or Blender, may also be exposed as Workspaces when operating through files alone is not an adequate way to work.

A Workspace has a stable `workspace_id`, a type, a registration record, and a type-specific resource locator. Registration makes the Workspace addressable by the system; it does not grant unrestricted access to its host resources.

### 1.2 Registration and authority

Workspace registration and all Workspace operations MUST pass through a trusted kernel-side service. Clients and models MUST NOT access a registered Workspace by bypassing that service.

The service MUST check that an operation targets a registered Workspace, resolve the operation using that Workspace's type-specific adapter, and enforce the caller's granted scope.

### 1.3 Full Pre-Registered `File(system)` Command Vocabulary & Minimal Reversible Atoms

The user/model-facing operation language for a `File(system)` Workspace is the **complete pre-registered Bash-faithful command vocabulary** (restoring the full historical command map rather than the incomplete 9-command subset).

- **Grammar vs. Atomic Calls**: The surface grammar accepts Bash-faithful filesystem commands, redirects (`>`, `>>`), and in-memory text pipes (`|`), and compiles every mutation into a small set of **minimal reversible atomic calls**:
  1. **`splice` / `splice_restore` (byte-slice or line-range delta)**: The universal file-content mutation atom. `write`, `append`, `echo > / >>`, `tee`, `truncate`, and `sed -i` (`s`, `d`, `a`, `i`) all compile down to minimal-diff `splice` atoms with an exact `splice_restore` `InverseWitness` (recording byte offset, deleted slice, inserted slice, and pre/post `SHA256`), avoiding full-file rewrites on incremental edits.
  2. **`unlink_quarantine` / `restore_quarantine` (tombstone deletion)**: `rm` never performs unrecoverable erasure; it moves/copies the target into durable quarantine (`.reassay/workspace-quarantine/<op>/<atom>`) with mode and digest witness so `restore_quarantine` is an exact inverse.
  3. **`mkdir` / `rmdir`**: Single-directory creation and empty-directory removal (`mkdir` inverse is `rmdir`; `rmdir` inverse is `mkdir` with recorded mode).
  4. **`rename` / `rename_back`**: Atomic within-workspace move (`mv <src> <dst>`) without silent overwrite.
- **Complete Pre-Registered Surface Command Map**:
  - **Parse-Time Virtual Navigation**: `pwd`, `cd <dir>` (resolved at parse/compile time against the Workspace virtual root `/<workspace>` without changing host process CWD).
  - **Read & Inspection Verbs** (read-only; recorded as read-set witnesses `PathState.SHA256`, never mutating the filesystem chain):
    `ls [-a] [-l|--long] [path]`, `cat <path...>`, `head [-n N] <path>`, `tail [-n N] <path>`, `wc [-l|-c|-w] <path>`, `nl / read <path> [start] [end]` (1-based line-paginated read), `grep [-n] [-i] [-F] <pattern> [path]`, `find [path] -name <glob>`, `diff <pathA> <pathB>`, `du [-s] [path]`.
  - **Reversible Mutation Verbs** (compiled to `splice`, `unlink_quarantine`, `mkdir`/`rmdir`, or `rename` with pre-mutation `InverseWitness`):
    `touch <path>`, `mkdir <path>`, `rmdir <path>`, `write <path> --text <text>`, `append <path> --text <text>`, `echo [-n] <text> > <path>`, `echo [-n] <text> >> <path>`, `tee [-a] <path...>`, `sed -i '<addr>s/pat/rep/[g]' <path>`, `sed -i '<line>,<to>d' <path>`, `sed -i '<line>a <text>' <path>`, `sed -i '<line>i <text>' <path>`, `truncate -s <size> <path>`, `cp <src> <dst>`, `mv <src> <dst>`, `rm <path>`.
  - **In-Memory Pipe & Redirect Composition**: A read/text source (`echo`, `cat`, `head`, `tail`, `grep`, `find`, `diff`) MAY pipe (`|`) through pure in-memory filters (`grep`, `head`, `tail`, `wc`, `nl`) and terminate in stdout or a single reversible redirect/sink (`> <path>`, `>> <path>`, `| tee [-a] <path...>`).
  - **Gated External Tool Adapters (`T0b`)**: Registered build/VCS tools (`git`, `cargo`, `go`, `uv`, `npm`, `javac`) run only when granted by the permission profile, scrub host root paths to virtual Workspace paths in output, and classify effects honestly (`reversible` via pre/post snapshot diff where confined to the Workspace, or `irreversible` when crossing external egress such as `git push`).
- Unsupported syntax or unregistered commands MUST be rejected before execution. The service MUST NOT pass unparsed input to a general-purpose shell.
- Each accepted source stage MUST retain its exact mapping to the compiled atomic operations (`StageIndex -> []Atom`), including failed or skipped stages.

“Reversible” is defined at the operation's declared scope. It does not imply restoration of unrecorded metadata or reversal of external side effects. An operation whose effects cannot be reversed MUST NOT be presented as reversible.

Other Workspace types MAY provide different interaction adapters. They MUST preserve the same registration, authorization, declared-effects, and evidence requirements. They need not pretend that every application action is a filesystem action.

### 1.5 Constructive reversibility and Code Mode script registration

Reversibility is determined by **constructive proof across a control horizon**, never by arbitrary action labels or model judgement:

1. **Constructive witness rule**: No state-changing operation is reversible by default. An operation is classified as `reversible` only when the trusted kernel prepares and verifies a durable `InverseWitness` (such as pre-mutation content digests, backups, or quarantine artifacts) before the mutation becomes visible. Any operation that cannot produce a valid `InverseWitness`—or that crosses an external egress boundary such as outbound network calls—automatically collapses to `irreversible` (or is rejected if outside policy) and is subject to the causal predecessor wait rule in §6.3.
2. **Code Mode and registered Workspace scripts**: Beyond atomic filesystem commands, everyday development workflows require registered Workspace scripts ("Code Mode"). Because scripts can invoke host processes or filesystem APIs that bypass the Workspace service, script registration enforces a two-stage strategy across **at most five approved languages**:
   - **Stage 1 (Current stopgap — static pre-scan and interception)**: Before registration or execution is permitted, the service scans the entire script and its local imports for shell-execution, process-spawning, and unmediated host APIs (for example: `os/exec`, `syscall.Exec`, `subprocess`, `os.system`, `child_process`, or `eval`) and blocks or intercepts them.
   - **Stage 2 (Target architecture — function and symbol substitution)**: Instead of merely blocking calls, the runtime/loader performs **function replacement (shim/intrinsic substitution)**, transparently substituting standard library filesystem, process, and I/O calls with ReAssay's own Workspace and Journal implementations so that script operations automatically inherit permission checks, `InverseWitness` preparation, and authoritative operation evidence.

### 1.4 Composite commands

Atomic operations define what the service is allowed to do. Composite command syntax defines how a caller asks for several operations to be combined. These are separate concerns: the syntax may evolve, but it MUST compile only to registered atomic operations.

The service parses and validates a composite command internally. It MUST NOT execute the original text through a general shell. The composition syntax is an internal design choice and has not yet been specified. Any future syntax MUST define ordering, conditional, and failure behavior; parallel execution also requires explicit dependency and conflict rules.

For each composite command, record its start and finish. For each atomic operation, record its start and finish, result, and position in the execution order. Use HLC timestamps for cross-process event correlation and a monotonic clock for elapsed duration. Preserve the mapping from source stages to the atoms they caused.

## 2. Project

### 2.1 Definition

A **Project** is a named, reusable collection of Workspace references used to arrange related work. A Project is not itself a Workspace and does not copy or own the underlying Workspace contents merely by referencing them.

A Project has a stable `project_id`, metadata, and an ordered or otherwise explicitly ordered collection of `workspace_id` references. Each reference MUST resolve to a registered Workspace or be reported as unavailable; it MUST NOT silently create a replacement Workspace.

### 2.2 Membership rules

- A Workspace MAY exist without belonging to any Project.
- A Project commonly has one or more Workspaces. The minimum Workspace count is an implementation policy and MUST be stated by the API; it is not assumed here.
- A Workspace MAY be referenced by more than one Project so useful workspaces and applications can be reused.
- Adding or removing a Workspace reference changes Project membership only. It MUST NOT copy, move, or delete the Workspace.
- Projects MAY arrange local or remote Workspaces. The registration record identifies how the Workspace is reached; the Project does not assume that all Workspaces are local.

Project membership is a reference relationship. Access to a Workspace is still checked by the kernel-side service for each operation; membership alone is not authorization.

## 3. Session

### 3.1 Definition

A **Session** is the live context tape for one model conversation. It is an append-only, ordered record of the context and events used by that conversation. Its purpose is to reconstruct what the model was given, what it returned, and which tool or Workspace results entered the conversation.

A Session has a stable `session_id`, creation metadata, an explicit lifecycle state, and a monotonically ordered event sequence. Existing events MUST NOT be edited or removed through the Session API.

The Session is logically independent from Workspace mutation history. A Session event may refer to a Workspace operation, but changing or restoring Workspace state MUST NOT rewrite Session history.

### 3.2 Complete operation surface

The complete Session operation surface is:

| Operation | Meaning | State effect |
|---|---|---|
| `create` | Create a new Session with its immutable identity and initial metadata | Creates an empty active tape |
| `append` | Add one permitted event to the active tape | Adds one event at the next sequence number |
| `send` | Submit a user message and the Session's effective context to the selected model, then record the request and resulting response/events | Appends events; may call an external provider |
| `archive` | Archive and seal the Session | Appends a terminal event and seals the tape |
| `read` | Read the Session metadata and ordered events, optionally by a bounded range | No mutation |
| `grep` | Search readable Session content and return matching event references and excerpts | No mutation |

No other operation may create, update, truncate, reorder, or delete Session history. Storage administration and schema migration are outside this public operation surface and MUST preserve the append-only contract.

### 3.3 Operation rules

- `create` MUST assign the Session ID and initial lifecycle state at the trusted service boundary. Caller-supplied identity, sequence numbers, or terminal state MUST be rejected.
- **Strict Backend Lineage Agnosticism**: The backend `Session` service has **zero awareness** of Session lineage (`inherit`, `fork`, `compact`, `sub`, parent session pointers, or branching trees). A backend Session is strictly a flat, standalone append-only event tape. All Session lineage graphs, branching topologies, compaction summaries, and parent-child associations are **100% defined, stored, and managed by the frontend client**.
- `append` MUST accept only event types allowed by the Session schema. Sequence number, timestamp, and event identity are server-assigned. It MUST reject writes after `archive`.
- `send` MUST record the submitted user message and the model result as distinct events. Tool calls and tool results MUST be recorded as separate events. A Workspace-changing tool call MUST go through the Workspace service in §1; a Session service MUST NOT perform the Workspace mutation itself.
- `send` means sending the message and effective context to the selected model. A recorded send means the request was handed off at the sending boundary; it does not by itself prove provider receipt, model processing, or a completed response. Delivery and response are separate events when known.
- `send` MUST use a fixed Session sequence boundary. Only events acknowledged as committed before that boundary may enter the request context. An `append` that was intended as input to that send but arrives after the boundary is stale and MUST be rejected; it MUST NOT be silently inserted into an already-started request or a later turn.
- `send` MUST associate the request, response, and tool events with one turn identifier. Provider failures MUST be represented explicitly; they MUST NOT appear as successful assistant responses.
- Provider delivery cannot generally be guaranteed exactly once. `send` MUST use an idempotency key or an equivalent request identity so retries can be recognized and do not silently duplicate a completed turn. An ambiguous provider outcome MUST remain distinguishable from success and failure.
- `archive` MUST be terminal. After it succeeds, `append` and `send` MUST fail. `read` and `grep` remain available.
- `read` and `grep` MUST NOT alter tape contents, lifecycle state, or sequence numbers.

The effective model context is constructed from Session history plus the selected Configuration and any explicit context-selection rules. The service MUST be able to identify which Configuration revision was used for a `send`; secrets MUST NOT be copied into the tape or model-visible context.

### 3.4 Failure and error

**Failure is a broader outcome than error.** An error is a reported problem, such as a rejected request or provider error. A failure means the required information or result did not reach the next step completely. Information can be missing or incomplete even when no explicit error was reported; that is still a failure.

For a `send`, distinguish at least:

1. **Not sent**: the sending boundary did not accept the request.
2. **Sent; delivery unknown**: the request was handed off, but receipt or processing cannot be confirmed.
3. **Received or processed**: the provider confirms the request reached the relevant stage.
4. **Response received**: a model response was returned and recorded.
5. **Failed**: the required information transfer or result was incomplete. Record any known error separately as the reason or evidence for failure.

Do not report “sent” as “delivered” or “completed.” Do not infer “not sent” from a timeout after handoff. When the outcome cannot be determined, preserve the known send fact and mark the later stage unknown; do not silently retry as though the first attempt never happened.

### 3.5 SQL as an implementation option

SQL is a candidate storage and query implementation for Sessions, not an additional Session operation. A relational schema MAY store Session headers, ordered events, turn identities, and references. Database-level updates or deletes MUST NOT be exposed as a way to rewrite a Session tape.

`read` and `grep` define the public query behavior. They do not require clients to issue arbitrary SQL. Indexing and search strategy are implementation choices as long as ordering, authorization, and append-only semantics are preserved.

## 4. Configuration, K8s/n8n-Style `Secret` References, and Checkpoints

A **Configuration** identifies a selected set of extensions and their settings. It MUST have a stable identity and identifiable revisions. A Session `send` records the revision used to construct the effective model context and permitted capabilities.

### 4.1 Context Engineering (Outbound & Inbound)

In practice, recursive self-improvement (RSI) and agentic engineering reduce to **context engineering** across two transformation boundaries:

1. **Outbound context assembly**: how RPC/service endpoints select, order, and transmit context to the model (unifying practical constructs such as persona, skills, system prompts, and tool declarations into customizable Configuration traits).
2. **Inbound action translation**: how the model's emitted text and structured tool tokens are parsed and translated into mediated kernel operations.

Because persona, skills, system instructions, and tools are all facets of the same context-engineering surface, they may be freely customized within Configuration revisions and evaluated through Langfuse-style Configuration + Experiment workflows without altering the underlying Session or Workspace kernel contracts.

### 4.2 Credential Management: Copied Kubernetes `Secret` / n8n `Credentials` Pattern

API keys and provider credentials MUST NOT rely on ad-hoc raw strings or bare host environment variable names alone. ReAssay directly copies the industry-standard **Kubernetes `Secret` (`secretKeyRef`) + n8n `Credentials`** architecture:

1. **Separated Secret Store (`internal/secret`)**:
   - Secrets are managed as dedicated write-only objects (`sec_...` / named secret + key) stored outside the append-only Session/Configuration journal in an OS-protected vault (`.reassay/secrets.enc` encrypted with AES-256-GCM using an OS Keyring / Windows DPAPI master key, plus optional `env:` provider fallback for headless CI).
2. **Write-Only Value & Metadata-Only Reads**:
   - Callers with Secret-admin permission can `Put` (create/rotate) and `Delete` a secret value, or `List`/`Get` secret metadata (`id`, `name`, `provider_type`, `keys`, `updated_at`, `fingerprint`).
   - No API, CLI command, journal record, or UI endpoint ever returns or logs the plaintext secret value after write.
3. **`SecretRef` Binding in Configuration Revisions**:
   - A `Configuration` revision binds credentials exclusively by reference: `SecretRef { Name string, Key string }` (mirroring K8s `valueFrom.secretKeyRef`).
   - RBAC / Permission profiles control which caller or Configuration may bind a given `SecretRef` and which allowed `base_url` host patterns that credential may be sent to (preventing credential exfiltration to attacker-controlled endpoints).
4. **Just-in-Time (JIT) Egress Resolution**:
   - The `SecretRef` is resolved to plaintext in memory **only inside `internal/provider` at the exact moment of outbound HTTP request construction**, never persisted in `Turn` events, traces, or error diagnostics.

### 4.3 Checkpoints

A Configuration checkpoint identifies a reusable extension setup. It is distinct from a Workspace checkpoint, which captures a state of Workspace resources, and a Session checkpoint, if introduced, which would capture a point in the conversation tape. The checkpoint contract MUST name which state it captures; the unqualified word “checkpoint” MUST NOT imply all three.

## 5. Experiment (Sixth First-Class Object) and Copied Permission Architecture

### 5.1 Experiment Contract

An **Experiment** (`exp_...`) is a first-class evaluation object used to adapt to evolving models and context-engineering configurations (modeled on Langfuse Experiments and counterfactual replay):

- **Definition**: An Experiment belongs to or references a `Project` (optional) and binds:
  1. **Arms (`[]ExperimentArm`)**: Two or more candidate `Configuration` revisions (`configuration_id` + `revision`) or counterfactual command variants.
  2. **Tasks / Dataset Items (`[]ExperimentTask`)**: Pinned initial Workspace state (`PathState.SHA256` tree or seed script) + initial prompt/input payload + deterministic outcome graders.
  3. **Runs & Evidence (`[]ExperimentRun`)**: For each `(Task, Arm)` pair, records the spawned `session_id`, `workspace_operation` IDs, OTel trace ID, latency/token metrics, and grader pass/fail verdict.
- **Relationship Rules**:
  - A `Workspace` does not have to belong to a `Project`.
  - A `Project` commonly references one or more `Workspaces`, and does not have to have an `Experiment`.
  - An `Experiment` commonly belongs to a `Project` and evaluates `Configuration` revisions across isolated `Workspace` / `Session` runs.

### 5.2 Permission System: Directly Copied from OS, AWS IAM, K8s RBAC, and Codex/Claude Profiles

ReAssay does not invent a custom permission theory. It copies and combines three proven permission mechanisms on top of the host **Operating System**:

1. **Evaluation Precedence (Copied from AWS IAM & OpenAI Codex Sandbox)**:
   - Every access check evaluates rules in strict order: **`Explicit Deny` > `Circuit Breaker` > `Explicit Allow` > `Ask / Escalation` > `Default Deny`**.
   - Narrower scope rules override broader ancestor profiles. Unmatched actions always fail closed (`ErrForbidden`).
2. **Resource & Path Scoping (Copied from K8s RBAC + POSIX / Codex Glob Profiles)**:
   - **Subject (`Caller`)**: Authenticated principal (`local-owner`, `local-cli`, or scoped agent/token subject).
   - **Resource Verbs**:
     - `workspace` / `filesystem`: `read` (inspect/list/grep/diff), `write` (reversible mutations with `InverseWitness`), `exec_tool` (gated `T0b` external tools), `admin` (register/grant).
     - `session`: `read`, `append`, `send`, `archive`.
     - `configuration` / `project` / `experiment`: `read`, `write`.
     - `secret`: `use` (bind `SecretRef` in a Configuration and resolve at allowed provider host), `admin` (create/rotate/delete secret).
   - **Path & Critical-Path Circuit Breakers (Copied from Claude Code & OS `os.Root`)**:
     - Grants within a `File(system)` Workspace support canonical forward-slash path globs (e.g., `src/**`).
     - Hardcoded circuit breakers unconditionally block mutations to `.git/config`, `.git/hooks/**`, `.reassay/**`, `.env*`, and any symlink/junction escaping `os.OpenRoot`, even if a broad `Allow` rule is present.
3. **OS-Level Enforcement**:
   - Path containment is enforced by OS kernel handles (`os.Root` / `openat2`-style semantics), file permissions use POSIX `0600`/`0700` or Windows owner-only protected DACLs, and secrets use OS Keyring / Windows DPAPI.

## 6. Implementation and Time

### 6.1 Priority rule

The priority order is:

1. **Permission and data security**: unauthorized information must not be read, appended, or sent to a model.
2. **Causal order correctness**: a model request must use exactly the authorized Session events committed before its sequence boundary.
3. **Concurrency and throughput**: parallel work is allowed only when it preserves the first two requirements.

When these goals conflict, reject or expire work rather than weaken permission checks or reorder causal inputs. HLC timestamps help correlate events, but authorization decisions and Session sequence boundaries determine what data a request may use.

### 6.2 Current implementation choices

- The current implementation language is **Go**. This records the present state; it is not a claim that Go is the final language choice.
- The current concurrency approach is traditional, using ordinary concurrency and synchronization. The desired system-wide concurrency model and ordering guarantees are not yet defined.
- **Hybrid Logical Clocks (HLC)** are used to provide useful timestamps and ordering information across events. HLC does not by itself serialize concurrent operations, decide which conflicting write wins, or impose a maximum operation duration.

### 6.3 Time limits

The main reason for a unified wait limit is to protect causal order around **irreversible operations**. Before such an operation runs, the system must wait for its known causal predecessors to finish or reach a recorded terminal state. An unbounded wait harms availability; proceeding without confirmation risks applying an irreversible effect in the wrong order.

Use one system-level `irreversible_wait_limit` for waiting on those predecessors. It bounds the wait; it does not make an unknown order safe. If the limit expires before the required predecessors are confirmed, the irreversible operation MUST NOT run. Return an explicit failure/expired result, record what is known, and leave the effect unapplied. Do not reinterpret timeout as permission to proceed.

This unified causal wait limit is separate from an overall request/run deadline and from a resource-lock timeout. The baseline duration choices are:

| Timeout / Wait Limit | Default Duration | Configurable Bounds | Contract Behavior on Expiry |
|---|---|---|---|
| `workspace_lock_timeout` | `2s` | `200ms..10s` | Fail fast with `ErrConflict` / `409 conflict`; do not mutate host state |
| `irreversible_wait_limit` | `5s` | `500ms..30s` | Fail closed; do not execute the irreversible action; record expired/failed evidence |
| `provider_connect_header_timeout` | `10s` | `2s..30s` | If before handoff: `not_sent`; if after request bytes leave the boundary: `delivery_unknown` |
| `turn_run_deadline` (per provider round) | `120s` | `10s..600s` | Record `delivery_unknown` or `cancelled`; do not auto-retry or fabricate an assistant response |
| `http_server_write_timeout` | `150s` | `>= turn_run_deadline + 30s` | Must exceed `turn_run_deadline` so the service can commit and return `delivery_unknown` Turn evidence rather than dropping the connection with a generic 500 |
| `telemetry_shutdown_timeout` | `3s` | `500ms..10s` | Flush bounded batch queues; report unresolved export in diagnostics without failing journal writes |

An expired request deadline also does not prove that a provider or external tool stopped. If its outcome is unknown, report it as unresolved; do not retry an irreversible action as if it never happened.

HLC source: [Logical Physical Clocks](https://cse.buffalo.edu/~demirbas/publications/hlc.pdf). Go concurrency references: [Go FAQ](https://go.dev/doc/faq#goroutines) and [Go memory model](https://go.dev/ref/mem).

### 6.4 Concurrency choices and recommendation

The concurrency constraint is driven mainly by irreversible actions, not by a requirement to serialize every operation. The architecture has these choices:

| Choice | Behavior | Trade-off |
|---|---|---|
| Serialize all operations | One global or per-resource order for reads and writes | Easiest to reason about, but reduces concurrency unnecessarily |
| **MVCC / SSI causal dependency tracking + Saga compensation with an irreversible barrier** (Calvin / Percolator / Temporal pattern) | Track exact read-set and write-set dependencies (`PathState.SHA256` / `BoundarySeq`); run reversible steps concurrently; if physical execution order violates causal read-after-write or write-after-read order, abort/halt before any irreversible barrier and run reverse Saga inverses | Industry-proven separation of physical execution order and causal order; prevents stale reads from triggering irreversible actions |
| Timestamp-based optimistic order | Infer that an operation is safe from timestamps and proceed without waiting for predecessor confirmation | Higher apparent availability, but causal correctness can fail probabilistically; not recommended |

**Recommended initial choice: MVCC/SSI causal read/write-set validation combined with a Two-Phase Saga (Reversible Phase $\rightarrow$ Irreversible Barrier).**

#### 6.4.1 Execution order vs. causal order (Read-Write / Write-Read anomalies)

**Physical execution order (or journal arrival sequence) is not causal order.** Two concurrent operations can execute in wall-clock order $A \rightarrow B$ while their causal intent requires $B \rightarrow A$, or both may read the same state $S_0$ before one mutates it to $S_1$:

- **Read-Then-Write / Write-Skew (Stale Read Anomaly)**: Agent/Task $T_1$ reads file `a.txt` at state $S_0$ (recording read dependency `SHA256(S_0)` or Session `BoundarySeq = K`). Before $T_1$ emits its write or external action, concurrent Task $T_2$ mutates `a.txt` to $S_1$. Here, physical execution order ($T_1\text{.read} \rightarrow T_2\text{.write} \rightarrow T_1\text{.act}$) diverges from $T_1$'s causal assumption that `a.txt` is still at $S_0$.
- **Consequence**:
  - If $T_1$'s next step is **reversible**, it either fails preflight validation (`Before` fingerprint mismatch $\rightarrow$ `ErrConflict`) or, if speculatively applied in a composite workflow, is rolled back using its prepared `InverseWitness` (inverse element).
  - If $T_1$'s next step is **irreversible**, it **MUST be halted (called off)** at the irreversible barrier. An irreversible action must never execute on top of an invalidated causal read-set.

#### 6.4.2 Industry concurrency & async compensation patterns adopted

Rather than inventing a custom concurrency theory, ReAssay directly adapts three battle-tested industry mechanisms:

1. **Serializable Snapshot Isolation (SSI) / Optimistic Read-Set Validation (PostgreSQL SSI / Google Percolator / FoundationDB)**
   - Every operation or Turn explicitly captures its **Read-Set Witness**: the fixed Session `BoundarySeq` plus the `PathState.SHA256` fingerprints of inspected Workspace paths.
   - At commit time—or right before crossing an irreversible barrier—the kernel re-validates that no path in the causal read-set was mutated by a concurrent writer since the snapshot was taken. If the read-set is stale, causal order and execution order have diverged: the operation is aborted before side effects escape.
2. **Orchestrated Saga with a Pivot Transaction (Hector Garcia-Molina Saga / Temporal Workflow Saga + Pivot pattern)**
   - In distributed systems (and Temporal/Saga design), an asynchronous workflow is structured around a **Pivot Transaction** (the irreversible barrier):
     - **Phase 1 — Compensable / Reversible Prefix**: Steps have a constructed inverse (`InverseWitness`). If a causal conflict or failure is detected anywhere in Phase 1, the orchestrator halts forward progress and executes compensating inverses in strict **reverse commit order** ($I_k^{-1} \circ \dots \circ I_1^{-1}$).
     - **Phase 2 — The Pivot / Irreversible Barrier**: Before executing an irreversible step, the orchestrator enforces a **Causal Fence**: it waits up to `irreversible_wait_limit` for all causal predecessors to confirm completion and re-verifies the entire Read-Set Witness. If any predecessor fails, times out, or invalidates the read-set, the irreversible step is **called off (halted)** and Phase 1 is unwound via its inverses.
3. **Deterministic Lock & Dependency Reservation (Calvin / Aria database pattern)**
   - When a composite command or subagent fan-out declares its affected paths upfront, locks/leases are acquired in canonical path order, turning runtime deadlocks into deterministic dependency queues.

Within those boundaries, the concrete operational rules are:

1. Run independent read-only work concurrently, after permission checks, while recording the observed `PathState.SHA256` / `BoundarySeq` read-set.
2. Run work in different Workspaces concurrently only when their resources and permissions do not overlap.
3. For conflicting reversible changes, use resource-level serialization plus read-set/precondition fingerprint verification (`Before` state check); prepare inverses and record the actual commit order.
4. For irreversible operations (the Saga Pivot), enforce the causal fence: wait for declared causal predecessors up to `irreversible_wait_limit` **and** validate that the causal read-set has not been invalidated by concurrent writes. On timeout or read-set divergence, **call off the irreversible action** (fail closed) and unwind any dependent reversible prefix.
5. For a composite command, preserve explicit dependencies. Do not infer causal dependencies from HLC timestamps alone.
6. On failure or causal divergence, stop starting later dependent work. Undo completed reversible changes in reverse commit order. If an effect may have happened but cannot be confirmed or reversed, report it as unresolved rather than claiming rollback.

This gives a **partial order**: dependent operations have a required order; independent operations need not be ordered. A simple commit sequence can break ties for durable history, but that chosen sequence does not mean independent operations were causally dependent.

HLC helps correlate events across processes; dependency records establish the required order, and the wait limit bounds how long the system waits for confirmation. HLC does not prove that a predecessor completed, choose which conflicting operation wins, or replace resource-level conflict control. Go goroutines, channels, and `context` deadlines can implement this model, but they are implementation tools rather than the concurrency contract. The Go `context` package carries deadlines and cancellation across API boundaries: [package documentation](https://pkg.go.dev/context).
