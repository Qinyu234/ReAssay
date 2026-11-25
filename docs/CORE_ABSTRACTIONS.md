# Core Abstractions

This document defines the current technical contract for Workspace, Project, and Session. The terms **MUST**, **MUST NOT**, and **MAY** are normative.

## 1. Workspace

### 1.1 Definition

A **Workspace** is a registered environment in which work can be inspected or changed. A filesystem is the common Workspace type. Other applications, such as a browser or Blender, may also be exposed as Workspaces when operating through files alone is not an adequate way to work.

A Workspace has a stable `workspace_id`, a type, a registration record, and a type-specific resource locator. Registration makes the Workspace addressable by the system; it does not grant unrestricted access to its host resources.

### 1.2 Registration and authority

Workspace registration and all Workspace operations MUST pass through a trusted kernel-side service. Clients and models MUST NOT access a registered Workspace by bypassing that service.

The service MUST check that an operation targets a registered Workspace, resolve the operation using that Workspace's type-specific adapter, and enforce the caller's granted scope.

### 1.3 Restricted operation language

The user/model-facing operation language is a restricted Bash-like language. `filesystem` is the initial Workspace type and operation domain.

- The accepted commands, operators, arguments, and path rules form a closed, documented vocabulary.
- Unsupported syntax or commands MUST be rejected before execution. The service MUST NOT pass unparsed input to a general-purpose shell.
- Read operations MAY be registered without an inverse.
- A state-changing operation MUST map to a pre-registered atomic operation with a defined inverse and preconditions. If no valid inverse can be prepared before mutation, the operation MUST be rejected.
- Each accepted source operation MUST retain a mapping to the atomic operations it executed, including failed or skipped stages.

“Reversible” is defined at the operation's declared scope. It does not imply restoration of unrecorded metadata or reversal of external side effects. An operation whose effects cannot be reversed MUST NOT be presented as reversible.

Other Workspace types MAY provide different interaction adapters. They MUST preserve the same registration, authorization, declared-effects, and evidence requirements. They need not pretend that every application action is a filesystem action.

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
| `kill` | End the Session | Appends a terminal event and seals the tape |
| `read` | Read the Session metadata and ordered events, optionally by a bounded range | No mutation |
| `grep` | Search readable Session content and return matching event references and excerpts | No mutation |

No other operation may create, update, truncate, reorder, or delete Session history. Storage administration and schema migration are outside this public operation surface and MUST preserve the append-only contract.

### 3.3 Operation rules

- `create` MUST assign the Session ID and initial lifecycle state at the trusted service boundary. Caller-supplied identity, sequence numbers, or terminal state MUST be rejected.
- `append` MUST accept only event types allowed by the Session schema. Sequence number, timestamp, and event identity are server-assigned. It MUST reject writes after `kill`.
- `send` MUST record the submitted user message and the model result as distinct events. Tool calls and tool results MUST be recorded as separate events. A Workspace-changing tool call MUST go through the Workspace service in §1; a Session service MUST NOT perform the Workspace mutation itself.
- `send` means sending the message and effective context to the selected model. A recorded send means the request was handed off at the sending boundary; it does not by itself prove provider receipt, model processing, or a completed response. Delivery and response are separate events when known.
- `send` MUST use a fixed Session sequence boundary. Only events acknowledged as committed before that boundary may enter the request context. An `append` that was intended as input to that send but arrives after the boundary is stale and MUST be rejected; it MUST NOT be silently inserted into an already-started request or a later turn.
- `send` MUST associate the request, response, and tool events with one turn identifier. Provider failures MUST be represented explicitly; they MUST NOT appear as successful assistant responses.
- Provider delivery cannot generally be guaranteed exactly once. `send` MUST use an idempotency key or an equivalent request identity so retries can be recognized and do not silently duplicate a completed turn. An ambiguous provider outcome MUST remain distinguishable from success and failure.
- `kill` MUST be terminal. After it succeeds, `append` and `send` MUST fail. `read` and `grep` remain available.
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

## 4. Configuration and Checkpoints

A **Configuration** identifies a selected set of extensions and their settings. It MUST have a stable identity and identifiable revisions. A Session `send` records the revision used to construct the effective model context and permitted capabilities.

A Configuration checkpoint identifies a reusable extension setup. It is distinct from a Workspace checkpoint, which captures a state of Workspace resources, and a Session checkpoint, if introduced, which would capture a point in the conversation tape. The checkpoint contract MUST name which state it captures; the unqualified word “checkpoint” MUST NOT imply all three.

## 5. Relationships and Non-Assumptions

- A Workspace may exist independently; a Project commonly references one or more Workspaces.
- A Project need not have an Experiment. An Experiment commonly relates to a Project, but its precise contract is not defined in this document.
- A Session is a model-conversation record. Whether it must be attached to a Project or Workspace is not specified here.
- These definitions do not choose a database, process layout, network protocol, UI, or particular agent framework.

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

This unified causal wait limit is separate from an overall request/run deadline and from a resource-lock timeout. Their numeric values and configuration location remain open.

An expired request deadline also does not prove that a provider or external tool stopped. If its outcome is unknown, report it as unresolved; do not retry an irreversible action as if it never happened.

HLC source: [Logical Physical Clocks](https://cse.buffalo.edu/~demirbas/publications/hlc.pdf). Go concurrency references: [Go FAQ](https://go.dev/doc/faq#goroutines) and [Go memory model](https://go.dev/ref/mem).

### 6.4 Concurrency choices and recommendation

The concurrency constraint is driven mainly by irreversible actions, not by a requirement to serialize every operation. The architecture has these choices:

| Choice | Behavior | Trade-off |
|---|---|---|
| Serialize all operations | One global or per-resource order for reads and writes | Easiest to reason about, but reduces concurrency unnecessarily |
| Dependency order with bounded waits | Run independent reversible work concurrently; gate irreversible work on confirmed predecessors with the unified wait limit | Preserves useful concurrency; requires explicit dependency and completion records |
| Timestamp-based optimistic order | Infer that an operation is safe from timestamps and proceed without waiting for predecessor confirmation | Higher apparent availability, but causal correctness can fail probabilistically; not recommended |

**Recommended initial choice: dependency order with bounded waits.** Keep the strict Session sequence boundary: `send` uses only committed events before its boundary, and late input intended for that send is rejected as stale. Allow independent reversible operations to run concurrently when they do not conflict. Before an irreversible action, wait for its explicitly declared causal predecessors using the unified wait limit. Permission checks happen before data is accepted and again before it is sent to a provider if its authorization scope can change.

Within those boundaries, a practical first concurrency model is:

1. Run independent read-only work concurrently, after permission checks.
2. Run work in different Workspaces concurrently only when their resources and permissions do not overlap.
3. For conflicting reversible changes, use resource-level serialization or conflict detection; prepare inverses and record the actual commit order. Do not serialize unrelated reversible work without a demonstrated need.
4. For irreversible operations, wait for declared causal predecessors up to `irreversible_wait_limit`. On timeout, fail closed and do not perform the action.
5. For a composite command, preserve explicit dependencies. Do not infer causal dependencies from timestamps alone.
6. On failure, stop starting later dependent work. Undo completed reversible changes in reverse commit order. If an effect may have happened but cannot be confirmed or reversed, report it as unresolved rather than claiming rollback.

This gives a **partial order**: dependent operations have a required order; independent operations need not be ordered. A simple commit sequence can break ties for durable history, but that chosen sequence does not mean independent operations were causally dependent.

HLC helps correlate events across processes; dependency records establish the required order, and the wait limit bounds how long the system waits for confirmation. HLC does not prove that a predecessor completed, choose which conflicting operation wins, or replace resource-level conflict control. Go goroutines, channels, and `context` deadlines can implement this model, but they are implementation tools rather than the concurrency contract. The Go `context` package carries deadlines and cancellation across API boundaries: [package documentation](https://pkg.go.dev/context).
