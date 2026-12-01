# Concurrency — Working Draft

> Status: required design area. Current target is **singleplayer + multiagent**: one human owner may run multiple agents. **Multiplayer + multiagent** is a future topology, not a current capability.

## Two concurrency modes

Both modes are intended to be available as explicit alternatives, not guarantees to combine silently. How a user selects a mode and which one is the default remain open.

| Mode | Guarantee sought | Cost and limit |
|---|---|---|
| Reversible-first (default) | Every committed reversible workspace mutation has explicit forward/backward records and can be reconstructed. Potentially irreversible operations wait at the conflict/block point, subject to a maximum timeout. | Does not promise serializable reads or prevent stale-read/write conflicts. On timeout, execution must stop, cancel, or request a human decision; it must not wait forever or silently continue. |
| History-adjusting compensation (manual opt-in) | May adjust derived logical history to address conflicts such as a write based on a stale read. | User explicitly enables this risk-bearing mode. It may revise the interpreted logical order and has unresolved/undefined cases. It cannot rewrite the actual execution record or widen permissions. Do not claim correctness until the behavior is specified. |

Preserve actual execution times and central HLC facts separately from the ideal/dependency order, which a reconciliation mode may revise. Record each reconciliation so its effect can be inspected and reversed where possible. The history-adjusting mode's undefined cases still need investigation before it can make a correctness claim.

## Central ordering

One central HLC is the sole temporal ordering source. Every committed Context append, filesystem instruction group, and relevant trace event receives an order from it. HLC is for ordering actual concurrent events; it does not itself schedule parallel work or infer dependency, read/write conflict, lost update, duplicate effect, or authorization. Keep dependency edges and observed read versions as sequence relationships linked to HLC-stamped events, not as another clock or competing time order. The current default history is actual execution/commit order; logical history adjustment is never implicit.

## Parallel execution model

Parallelism is a normal execution path, not a later optimization. Compile a model response's sibling tool calls and supported shell composition into nodes with explicit dependencies, observed versions, read/write sets, and side-effect class. Schedule nodes concurrently when the dependency graph permits and their effects do not conflict. Pipeline stages have streaming producer→consumer edges and may overlap while bytes flow; `&&`/`||` and ordinary command sequence create completion/status-dependent control edges. A dynamic fan-out (for example, discovered paths) can only be scheduled after its target set is materialized and checked.

Use read/write locks over actual files and directory/subtree enumeration scopes. Concurrent reads may proceed together; conflicting writes serialize or wait according to the selected mode. Record start, finish/cancel, observation, and commit events with the central HLC, plus stable call/node IDs and dependency links. A commit HLC orders commits; it does not stand in for the versions an operation read. Never hold workspace locks while waiting for the model/provider. Context sequence locks protect only appends to the same message history.

## Execution time vs ideal order

The ideal sequence (causal/dependency order) and actual execution time are different things. A dependency may require a later instruction to wait; independent work may execute concurrently; cancellation may stop work before it reaches its ideal commit position. Record actual start/completion/cancellation and commit order while preserving the dependency/ideal order needed to interpret results. Do not use execution time as a substitute for ideal order.

Execution should be cancellable at defined safe points. In reversible-first mode, a wait on an irreversible operation has a maximum duration and a defined timeout outcome. Cancellation before commit produces no visible mutation; cancellation during a multi-step operation must either roll back the uncommitted unit or leave a recorded, reconstructible committed prefix. External side effects that cannot be rolled back need a separate status and permission boundary. Exact safe points, timeout value/outcome, atomicity, and scheduling tradeoffs remain open for manual design.

## Read/write locking

Use the classic reader-writer locking model: multiple readers may hold a read lock together; a writer holds an exclusive write lock; readers and writers do not overlap while a writer owns the protected state. Acquire locks at a clearly named scope (workspace/path/subtree or Context sequence), release them on every completion/cancellation path, and do not hold a lock while waiting on a model/provider or long-running external process.

This is the familiar Linux `rw_semaphore`/reader-writer model, not a bespoke optimistic merge protocol as the default admission mechanism. Linux documents `rw_semaphore` as multiple-reader/single-writer; fairness can vary by implementation/configuration, so reader-vs-writer preference and starvation policy remain explicit tradeoffs. See [Linux kernel lock types](https://docs.kernel.org/locking/locktypes.html). History-adjusting mode may add reconciliation beyond these locks; it does not make the locks or conflict rules disappear.

## Filesystem correctness

For every mutating instruction, bind the operation to its protection scope and HLC. Read locks allow concurrent observations; write locks serialize conflicting mutation and block readers of that scope. Directory operations (`move`, recursive `remove`) require subtree scope. A read-only result is labeled with the HLC/state it observed. Whether locks are held across an entire command group or reacquired per atom is a key atomicity/latency tradeoff.

## Context correctness

Context message history is append-only. Concurrent appends to the same expected next sequence need single-writer serialization or compare-and-append validation. Distinct Context streams may append independently, but their commits still receive central HLC values. A single model response may contain sibling tool calls; append the response and stable call IDs, then schedule independent calls in parallel and join results by call ID. Dependency or effect conflicts impose edges; array position alone does not require serialization. Retrying a `send` must not duplicate a provider call or append; idempotency/call identity is an open requirement.

## Mixed operations and atomicity

An agent turn may produce a filesystem edit, tool result, and Context append. It is unclear which of these must commit atomically. Never claim an atomic transaction across SQL, model provider calls, and host filesystem unless the mechanism provides it. Define recoverable boundaries and compensation/reconstruction behavior for partial completion.

## Subagents, blocked points, and topology

Bash job control and process commands (background `&`, builtins such as `jobs`, `wait`, and `kill`, plus pipeline processes) are distinct from ReAssay reader/writer locks. Decide whether the shell subset exposes them; if so, associate each process/job with owner, cancellation, observed snapshot, and committed HLC. Ordinary Bash job semantics do not establish filesystem lock correctness.

Concurrent agents may read a common snapshot or write disjoint paths. Same-path/subtree overlap must be detected. Competing candidates may be evaluated independently and one accepted against a specific base, but no merge policy is assumed. Background jobs need ownership, cancellation, result collection, and state/HLC provenance.

Multiple agents under one human owner are in scope now. Multiple human owners sharing one workspace are not. Multiplayer + multiagent coordination, including dispatching tasks when an agent reaches a blocked point, remains future work; no queue, ownership handoff, or multiplayer conflict policy is chosen here. Workflow owns any later dispatch rule.

## SQLite and SQL constraints

SQLite supports serializable transactions but only one simultaneous write transaction per database. This may serialize local commits and be acceptable at low write rates, but can bottleneck concurrent subagents and central HLC allocation. WAL supports readers alongside a writer; it does not create multiple writers. Compare SQLite with a client/server SQL engine using measured commit contention, durability, backup, and process topology. Database transactions do not automatically make external filesystem/model effects atomic.

## Invariants and mode-specific checks

1. No read observes a partially committed write operation.
2. A snapshot reconstructed at HLC `h` equals the committed workspace state at `h`.
3. Context sequence is strictly append-only and unique per `(context, seq)`.
4. HLC order agrees with committed event order; no second ordering clock.
5. Retried operations do not duplicate non-idempotent effects.
6. Conflict detection includes directory/subtree effects, not only exact file paths.
7. Cancellation releases locks and leaves either no visible mutation or a recorded committed prefix.
8. Permission validation is repeated for each commit/resume; concurrency cannot widen grants.

Reversible-first mode must demonstrate snapshot reconstruction and bounded timeout/cancellation behavior; stale reads may still produce a semantically wrong result. History-adjusting mode must separately define and evaluate stale-read detection, history-revision semantics, reconciliation failure, and undefined-behavior boundaries.

## Open decisions

Path read/write set representation; subtree conflict detection; commit protocol; central HLC allocator; SQLite suitability; external side-effect boundaries; idempotency; retry vs halt; maximum wait timeout and timeout outcome; branch isolation/acceptance; history-adjustment and undefined-behavior boundaries; precise snapshot semantics. Formal methods may be explored, but proof claims require executed checks and should not replace empirical concurrency tests.
