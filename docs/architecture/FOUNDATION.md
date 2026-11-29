# ReAssay Foundation

Status: active implementation contract. If this document conflicts with
`../CORE_ABSTRACTIONS.md`, the core abstractions document wins.

## 1. Shape of the system

ReAssay is a local-first trusted service with a small web client. It is not a
coding harness and does not execute a general-purpose shell.

```text
browser / CLI
      |
  HTTP API (transport only)
      |
  Application services (authority and business rules)
      |             |
  Journal store   Provider adapter
      |
  append-only local records
```

Workspace, Project, Configuration, and Session are separate application
services. They communicate through explicit service calls, not shared mutable
domain objects. The HTTP layer validates transport shape and authentication; it
does not implement business rules. The UI renders server-authoritative records.

## 2. Package boundaries

ReAssay is hosted directly on the **Operating System (OS)** and models **six primary domain objects**: **`File(system)`**, **`Workspace`**, **`Project`**, **`Session`** (special lineage-agnostic tape), **`Configuration`**, and **`Experiment`**, supported by copied OS/IAM permissions (`internal/access`) and K8s/n8n-style Secret references (`internal/secret`):

- `cmd/reassay`: process startup, CLI parsing, and Tier 1 Desktop App-Mode launcher (`reassay desktop` / `reassay serve --open`) only.
- `internal/api`: HTTP routing, JSON shape, authentication context, and response
  mapping only.
- `internal/clock`: Hybrid Logical Clock implementation.
- `internal/id`: stable prefixed identifiers (`ws_`, `prj_`, `cfg_`, `rev_`, `sec_`, `ses_`, `evt_`, `op_`, `atm_`, `turn_`, `exp_`).
- `internal/store`: append-only JSONL journal, replay, and queries.
- `internal/access`: copied permission engine (`Deny > CircuitBreaker > Allow > Ask > DefaultDeny`, K8s RBAC resource verbs, glob path scoping, and critical-path circuit breakers).
- `internal/secret`: copied Kubernetes `Secret` / n8n `Credentials` write-only encrypted store (`.reassay/secrets.enc` with OS Keyring / DPAPI master key + `env:` fallback) and `SecretRef` metadata/resolution.
- `internal/workspace`: `File(system)` + `Workspace` engine — registration, full pre-registered Bash-faithful command grammar (pipes, redirects, read verbs, mutation verbs, and gated `T0b` tool adapters), minimal reversible atomic operations (`splice`, `unlink_quarantine`, `mkdir`/`rmdir`, `rename`), `InverseWitness` preparation, execution, and operation history.
- `internal/project`: `Project` metadata and ordered `Workspace` membership references.
- `internal/configuration`: immutable `Configuration` revisions binding context-engineering traits and `SecretRef` (`secretKeyRef`).
- `internal/session`: append-only `Session` conversation tape, fixed send boundary,
  idempotency, and turn lifecycle (**100% agnostic to Session lineage**).
- `internal/experiment`: first-class `Experiment` object binding Project, tasks/dataset, candidate Configuration arms, runs, and outcome graders.
- `internal/provider`: mock and OpenAI-compatible chat adapters with just-in-time `SecretRef` resolution and host allowlist enforcement.
- `internal/telemetry`: local trace evidence, W3C Trace Context propagation, and optional OTLP/HTTP export.
- `web`: TypeScript + CSS + HTML browser client served by the Go process through generated JavaScript assets (exclusively owns and manages Session lineage graphs in the frontend).

Rules:

1. Domain packages do not import `internal/api`, `cmd`, or `web`.
2. `internal/store` knows records, not Workspace or Session semantics.
3. Application services own validation and append domain events. Storage does
   not invent domain events.
4. Interfaces are introduced only at a real trust boundary or with two concrete
   adapters. The provider boundary has two adapters; the journal store does not.
5. No global service locator. Dependencies are passed explicitly to constructors.
6. No secrets enter the journal, traces, API responses, or model context.

## 3. Authoritative record

The initial storage choice is one append-only NDJSON file per data directory:
`.reassay/events.jsonl`. SQL remains a future option, not a public operation.

Each line is one record:

```json
{
  "seq": 1,
  "timestamp": { "wall_ms": 0, "counter": 0, "node": "node-id" },
  "kind": "workspace.registered",
  "aggregate_type": "workspace",
  "aggregate_id": "ws_...",
  "payload": {}
}
```

Properties:

- `seq` is contiguous, starts at 1, and is assigned by the store.
- Records are never updated or deleted through any public API.
- A malformed or truncated journal fails closed on startup. The service does not
  silently repair authoritative history.
- Writes are serialized within the process, appended, and `fsync`ed before the
  append is acknowledged.
- A process-exclusive `journal.lock` file prevents two Store instances or
  processes from opening the same data directory concurrently. A stale lock
  fails closed and is never removed automatically.
- If a write is short, fails, or `fsync` fails, the Store enters a failed state.
  No later append is accepted from that instance; committed in-memory records
  remain readable until close.
- Requested Unix modes are enforced on existing paths. On Windows, an explicit
  owner-only DACL is applied to the data directory, journal, and lock file.
- Journal paths must be regular files, not symlinks, junctions, directories, or
  device/FIFO targets.
- Replay requires every timestamp field to be present and rejects duplicate JSON
  object keys. Missing fields are not treated as legitimate zero values.
- Filesystem diagnostics omit absolute host paths while preserving underlying
  sentinel errors such as permission denied.
- Domain state is reconstructed by replay. A future snapshot may optimize replay
  but may not replace the append-only contract.
- HLC correlates records. Session sequence boundaries and explicit dependencies,
  not HLC, determine causal order.

## 4. Identity and time

Identifiers are lowercase prefixed random values such as `ws_`, `prj_`, `cfg_`,
`rev_`, `ses_`, `evt_`, `op_`, and `turn_`. Identity is assigned by the trusted
service boundary, never by clients.

Every record carries an HLC timestamp. Elapsed durations use a monotonic clock.
HLC does not serialize mutations or prove predecessor completion.

`clock.Clock` exposes `Err() error`. If the representable HLC range is exhausted,
the clock enters a saturated error state and `Now` returns the zero timestamp;
callers must check `Err` before using a new timestamp. The journal checks this
before assigning a sequence.

## 5. Local security boundary

The default listener is `127.0.0.1:8787`. On first startup the server creates a
random local token in `.reassay/token` with owner-only file permissions.

- All `/api/*` requests require the token.
- The server validates `Host` to prevent DNS-rebinding access.
- The locally served page receives the token for same-origin API calls. Remote
  binding is not enabled in the foundation release.
- API requests have body-size limits and strict JSON decoding.
- Responses never contain provider credentials or token values.
- Workspace access is checked by the Workspace service for every operation.

## 6. Restricted Workspace operation language

The initial language is deliberately small and closed. It is parsed internally;
source text is never passed to `sh`, `cmd`, PowerShell, or another shell.

### 6.1 Lexical rules

- One command per line. Blank lines are ignored.
- No pipes, redirects, globs, environment expansion, command substitution,
  background operators, comments, or shell boolean operators.
- Arguments use whitespace separation. Single and double quotes group text.
- Backslash escapes the next character inside or outside quotes.
- Unknown commands, flags, argument counts, and malformed quoting are rejected
  before any command runs.

### 6.2 Commands

| Command | Form | Effect | Inverse scope |
|---|---|---|---|
| `ls` | `ls [--long] <path>` | list a directory | read-only |
| `cat` | `cat <path>` | read a UTF-8 text file | read-only |
| `stat` | `stat <path>` | path metadata | read-only |
| `mkdir` | `mkdir <path>` | create one directory | remove the new empty directory |
| `write` | `write <path> --text <text>` | create or replace file content | restore previous bytes or remove new file |
| `append` | `append <path> --text <text>` | append UTF-8 text | truncate to previous byte length |
| `rm` | `rm <path>` | remove one regular file | restore recorded bytes and mode |
| `mv` | `mv <src> <dst>` | rename without overwrite | rename back |
| `cp` | `cp <src> <dst>` | copy a regular file without overwrite | remove the copy |

Limits and preconditions:

- Paths are relative to the registered Workspace root, use forward slashes, and
  reject absolute paths, volume names, `..`, `.` as a file target, and NUL.
  Backslash is a lexical escape outside quoted text and a literal escaped
  character inside quotes; it is never treated as a path separator.
- Symlinks and reparse points are rejected. Parent resolution uses `os.Root`.
- Text is UTF-8. Foundation limits are 8 MiB per file operation and 1 MiB per
  command source.
- Directories are not recursively removed in the foundation release.
- Overwrite is allowed only by `write`; `mv` and `cp` require a missing target.
- A mutation prepares and validates its inverse before changing the host.
- Commands run sequentially. The first failure stops later stages. Completed
  reversible mutations are undone in reverse commit order. If undo cannot be
  confirmed, the result is unresolved, not rolled back.
- Every source stage retains its atomic-operation mapping, including failed and
  skipped stages.

### 6.3 Evidence

A composite execution records start and finish. Each atomic operation records
start, finish, result, source-stage position, affected paths, inverse evidence,
and whether it was committed, failed, skipped, or undone. HLC timestamps support
correlation; monotonic timestamps measure elapsed time.

## 7. Project, Configuration, and Session

### Project

- A Project has stable identity, name, metadata, and an ordered Workspace
  reference list.
- Adding/removing a member changes only membership. Missing Workspaces are
  reported as unavailable and never replaced.
- Membership is not authorization.

### Configuration

- A Configuration has stable identity and immutable numbered revisions.
- A revision selects provider/model settings, a system instruction, tool policy,
  and extension settings that are safe to persist.
- Credentials are referenced by environment-variable name, never stored.
- Session sends record the exact Configuration revision used.

### Session

- Public operations are exactly `create`, `append`, `send`, `archive`, `read`, and `grep`.
- Events are append-only and ordered by Session-local sequence.
- Internal Session implementation stays minimal. Lineage relationships (`inherit` for direct content continuation under a new `session_id`, provider, or model, with `compact` treated as a specialized subagent pattern for UI display; `fork` for branching; and `sub` for partial-order subagent fan-out/join) are stitched together at parse/read time rather than introduced as heavy kernel operations.
- `append` and `send` require `expected_seq`. A mismatch is rejected as stale.
- `send` atomically appends the user message and turn-start event at a fixed
  committed boundary. The provider receives only authorized events committed at
  or before that boundary.
- One idempotency key identifies one turn. Same key plus same request returns the
  existing outcome; same key plus different request is a conflict.
- User message, handoff, delivery evidence, response, tool call, tool result, and
  failure are distinct event kinds.
- Timeout after handoff is delivery-unknown. It is never reported as not-sent.
- A Session may have at most one active send. `archive` while a send is active is a
  conflict; after completion it seals the tape.
- Tool calls that change Workspaces go through the Workspace service and record
  the returned operation reference. Session never mutates a host path directly.

## 8. Concurrency contract for the foundation

- Journal appends and aggregate state transitions are serialized by their owning
  service.
- Provider network calls run outside service locks. The fixed context snapshot is
  immutable while the call runs.
- Independent Sessions and read-only queries may run concurrently.
- Conflicting Workspace mutations are serialized and checked against recorded
  path fingerprints. Unrelated Workspaces do not share a mutation lock.
- **Execution order vs. causal order (SSI Read-Set + Orchestrated Saga Pivot)**:
  Physical arrival order is not causal order. When an agent or composite workflow
  reads state $S_0$ and then writes or triggers an external action, ReAssay
  adapts the **FoundationDB/Percolator Optimistic Read-Set Validation (SSI/OCC)**
  and **Temporal/Garcia-Molina Saga Pivot** pattern:
  - **Read-Set Witness**: Read operations record observed `PathState.SHA256`
    fingerprints (and Session turns record `BoundarySeq`).
  - **Compensable Saga Prefix**: Reversible mutations prepare a verified
    `InverseWitness` (inverse element) before mutation. If physical execution
    diverges from causal order (a concurrent write invalidates the read-set or a
    stage fails), completed reversible steps are unwound in reverse commit order.
  - **Irreversible Pivot Barrier**: Any operation without a prepared
    `InverseWitness` or crossing an external egress boundary is treated as the
    Saga **Pivot Transaction**. Before executing it, the kernel waits up to
    `irreversible_wait_limit` for declared causal predecessors **and** verifies
    that the causal read-set remains intact. If a predecessor fails, times out,
    or the read-set was mutated concurrently, the irreversible operation is
    **called off (halted)** and never executed.
- Code Mode registered Workspace scripts are capped at five approved languages. Stage 1 uses a whole-script static pre-scan to intercept shell/process APIs as a temporary stopgap; Stage 2 replaces standard library host/filesystem calls via function substitution with ReAssay's own Workspace primitives.

## 9. Frontend direction

Use a **three-page full-screen workbench** ("Instrument Tape") so each primary workflow occupies the entire viewport without excessive information density. Reuse established information structure and keyboard behavior, not names, logos, colors, or proprietary assets.

Three full-screen pages:

1. **Edit (Workspace & File(system), IDE + Per-File Traceback)**: full-screen classic IDE file tree, code viewer with a **per-file traceback timeline** across atomic operations, restricted command terminal, Code Mode script gate, and operation undo (preserving VS Code, Finder, Obsidian, and GitHub structural references).
2. **Brief (Project & Session, Dialogue $\leftrightarrow$ Tape / Lineage View Switch)**: the daily operational hub for Projects and Sessions. Graphical Session lineage (`create`, `inherit` where `compact` is a specialized subagent display case, `fork`, `sub`, and `archive`) and the First-Person Model POV Tape (`@ seq K`) are in-place view switches over parse-time stitched records, not separate domain operations.
3. **Assay (Configuration & Experiment, Langfuse-Style Context Engineering)**: reuses a Langfuse-inspired design to manage immutable Configuration revisions and experiments—treating persona, skills, system prompts, and tools as unified context-engineering traits controlling how RPC servers send context to the model and how model text output translates into operations.

The client uses semantic HTML, visible focus, keyboard navigation, and no external
runtime assets.

## 10. Delivery sequence

1. journal core: clock, IDs, append-only store;
2. access and Workspace service;
3. Project and Configuration services;
4. Session service and provider adapters;
5. HTTP API and local authentication;
6. web client;
7. CLI, telemetry export, and broader tool policy.

Each module is implemented and tested by separate subagents against the contract
in this document. Integration and architecture audit happen before the next
module starts.
