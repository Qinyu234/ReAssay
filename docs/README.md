# ReAssay docs

The object set is fixed. We do not add a seventh object to absorb a boundary problem.

## Implementation stack

- **Core**: Rust. One native binary for filesystem, workspace, HLC, snapshots, authority, concurrency, workflow IR, and experiment records.
- **Human UI**: TypeScript.
- **Workflow source**: restricted Python subset, compiled to immutable graph IR.
- **Shim targets**: Rust, Python 3, Java, TypeScript, Go.
- **Script source**: restricted Python subset, executed from validated AST/IR, never as arbitrary CPython.

Rust is chosen for the core instead of Go because the critical path is ownership-heavy: file locks, snapshot lifetimes, AST lowering, cancellation, and concurrent effect records. TypeScript is UI-only; no core state lives there.

## Horizon

The target deployment is **multiplayer + multiagent + multidevice**. The six objects stay fixed; records must remain addressable across multiple human principals, multiple agents, and multiple devices.

Current documents define the minimal local semantics first. Multidevice synchronization, replication, and cross-device locking are explicitly **not designed** in this draft.

## Six objects

| Object | Owns |
|---|---|
| `filesystem` | Real file bytes and path operations inside one root. |
| `workspace` | The active roots and the arrangement around them: mounts, discovery, ignore scopes, and toolchain slots. |
| `context` | The exact append-only event stream and token window supplied to the model. |
| `session` | A continuous series of contexts, carrying one pinned `agent_spec`, the initial read/write scope, and registered exec permissions. |
| `workflow` | Runnable procedures and their recorded runs: steps, attempts, artifacts, and terminal state. |
| `experiment` | Controlled comparisons over workflow runs: assignment matrix, repetitions, oracles, and metrics. |

## Three cross-cutting documents

| Document | Owns |
|---|---|
| `concurrency` | Conflict behavior, file locking and commit draft, and automatic compensation after explicit opt-in. |
| `traceability` | Canonical effect records and snapshots, trace identity, and the scope of protected trace evidence. |
| `authority` | Parent-child permissions, read/write contention, registered execution, and script registration. |

## Two pages

| Page | Owns |
|---|---|
| `human_interface` | Human view, inspection, steering, approval, and recovery. |
| `model_actuation` | Accepted model calls and their lowering into the six objects. |

## Rewrite order

1. Confirm the six objects (this page).
2. Three cross-cutting documents.
3. Two page documents.
4. Six object documents, starting with `filesystem`.







