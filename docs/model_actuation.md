# `model_actuation`

One of the `6+3+2` interaction surfaces. [`human_interface.md`](human_interface.md) covers human intent, review, steering, recovery, and app/root lifecycle; this document covers **accepted model utterances that may actuate the runtime**. Free prose does not run.

## Definition

A closed call language of JSON `{ "name", "arguments" }`. Every accepted call has one class:

- **read** — inspect bytes or metadata within the current read scope;
- **write** — mutate nodes the caller owns;
- **exec** — run a toolchain or command under the execution rule.

Permission and authorization are owned by [`authority.md`](authority.md). Exact tool names, schemas, aliases, and tool-local failure mapping belong to the adapter that owns the tool; they are not kernel state.

## Necessity

A model can act only through a finite accept set. Surface imitation belongs in the adapter; every accepted call must lower to a minimum unit in the six objects or be refused. It must not grow a parallel kernel or a hidden side channel.

Call → result/failure records preserve concrete arguments (including rewritten arguments), source/provenance, constraints, authority checks, outputs, errors, model/preset where recorded, and correlation; [`human_interface.md`](human_interface.md) renders them expandable. Full visibility adds no hidden calls, side channels, or claims about private model reasoning.

**Composition before new atoms.** A capability is lowered by composing existing atoms, even across objects, whenever the composition is honest. A dedicated instruction is justified only when the capability needs single-instruction atomicity — for example an atomic multi-row commit, an idempotent send, or a multi-scope rewind that must check irreversible markers in one step.

## Supported

| Habit surface | Class | Lowers to |
|---|---|---|
| `Read` / `Glob` / `Grep` / `list_directory` / `view` | **read** | `filesystem`: `cat` / `glob` / `grep` / `ls`; `workspace`: `resolve` |
| `Write` / `Edit` / `StringReplace` / `apply_patch` | **write** | `filesystem`: `tee` / bounded `sed` (adapter lowering) |
| `mkdir` / `rmdir` / `mv` / `rm` / `chmod` | **write** | corresponding `filesystem` mutations |
| `Command <simple>` | **exec** | allowlisted filesystem atoms or `boxfile.run_probe` |
| `history.query` / `history.diff` / `history.reconstruct` | **read** | `history` read projections |
| `history.rewind` / `history.fork` | **exec** (recorded) | [`history.md`](history.md); rewind follows authorization |
| `workflow` inspect / advance | **exec** (recorded) | [`workflow.md`](workflow.md); durable recorded transition table over steps |
| `experiment` run / compare | **exec** (recorded) | [`experiment.md`](experiment.md); candidate |
| `spawn_child` | **exec** (delegation) | [`session.md`](session.md) plus [`authority.md`](authority.md); candidate |
| External push / purge / public egress from private data | **exec — irreversible** | [`authority.md`](authority.md) |

Surface names may mimic vendors. Aliases live in the adapter or preset, never in kernel state.

## Basic / minimum units & syntax

**Units:** **call** → **name** → **arguments** → **result** → **failure**.

**Form:** one JSON object per call. `<req>` / `[opt]`.

### Read

| Usage (habit) | Meaning |
|---|---|
| `Read <path> [window]` | bounded content read |
| `Glob [dir] [pattern] [depth]` | bounded path match |
| `Grep <pattern> [path] [flags]` | content search |

### Write (reversible when recorded)

Edit is read-before-edit: it must be based on a read of the same base, and a base changed by anyone else fails closed with a stale anchor. The exact-string uniqueness rule is the edit contract, not an adapter preference. A multi-file patch may be one adapter call; it lowers to several writes and exactly one `history.commit_batch`, because the batch is the atomic unit.

| Usage | Meaning |
|---|---|
| `Write <path> <content>` | create or overwrite |
| `Edit <path> <old> <new>` | exact replacement; unique unless the adapter says otherwise |
| `mkdir` / `rmdir` / `mv` / `rm` / `chmod` | thin tree mutations only |

### Exec

| Usage | Rule |
|---|---|
| `Command <simple>` | closed declarative command; no pipes, redirects, variables, subshells, or control flow |
| irreversible command | concrete approval plus authorization before execution |

### Tool failures

Failures are **tool-local**, not a global error constitution. The adapter documents what its callers need to know, for example:

- read: missing path, path outside mount, stale snapshot;
- edit: stale or ambiguous anchor, including a base changed by a human or external tool;
- write: missing ownership, outside mount, node-kind mismatch;
- command: non-allowlisted shape or missing irreversible authorization;
- history: unavailable snapshot, irreversible marker before the rewind target.

**Syntax:** one call object. The adapter owns its schema and aliases; the kernel owns permission checks and lowering. Concurrency ordering is owned by [`concurrency.md`](concurrency.md); trace projection by [`traceability.md`](traceability.md).
