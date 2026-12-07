# `history`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Reference: [`reference/README.md`](reference/README.md). Upstream captures: [`reference/upstream/`](reference/upstream/).

## Definition

`history` is the **time-travel tape**: an append-only event log whose transactions carry forward operations and optional backward operations, plus content-addressed snapshots that make any past point cheap to reach. Its purpose is time travel — reconstruct, diff, fork, rewind — not observability. It is the canonical record of what happened and the only source of rollback truth. It records the bytes of files under the mounted roots that the snapshot policy includes, plus committed effects. State outside those roots — caches, installed environments, running daemons, listening ports, container layers — is not recorded and is not restored. A rewind therefore restores files, not a runnable environment.

## Necessity

Observability records that something ran; it cannot restore a tree. Time travel needs three things at once, and no single mechanism supplies all three:

| Need | Mechanism | Why the others cannot do it |
|---|---|---|
| What happened, in order | **event** log | A snapshot knows the state, not the story |
| Undo one step without replaying from the start | **backward** ops on a tx | Forward replay is O(n) and may re-trigger irreversible effects |
| Reach any past point cheaply | **snapshot** | Event-only replay is O(n); snapshot-only loses the causal chain |

`history` is therefore deliberately a hybrid: **events are the source of truth, snapshots are an accelerator, backward operations are an optimization that never replaces the log.** A rewind may re-point to a snapshot and skip replay, but the events it skipped stay recorded. One tape keeps "what happened" and "what can be restored" honest, so debugging, evaluation, and human recovery never depend on invented undo.

## Supported

| Family | Supported examples (upstream) |
|---|---|
| Append-only effect log | Temporal workflow event history; git commit graph |
| Row shape | OTel-compatible field names (`span_id`, HLC, status, attributes) so [`traceability.md`](traceability.md) can project without a second id system; the semantics here are time travel, not telemetry |
| Content-addressed snapshots | Git trees/blobs; compression policy is a proposal |
| Reconstruct / replay | Temporal worker replay; snapshot restore views |
| Diff | path and snapshot diffs; changed-file lists |
| Rewind / fork | Pi `/tree` `/fork` `/clone`; IDE restore; `history.rewind` / `history.fork` |
| Irreversible markers | external push, mutating egress, billed send — classified under [`authority.md`](authority.md) |
| Attribution | actor/source per row: model, human, tool, or external drift |
| Read time | OTel trace time window ([`traceability.md`](traceability.md)); `history.read_time` |

**Not compatible by design:** truncating the log to implement undo; fabricating external undo; deleting recorded events; equating a context compact with a file rewind; treating `trace` as canonical storage.

## Basic / minimum units & syntax

**Units:** **event** → **snapshot** → **tx** → **branch** → **read time**.

| Unit | Role |
|---|---|
| **event** | Append-only row (`span_id`, HLC, name, status, attributes, actor) — the unit of "what happened" |
| **snapshot** | Content-addressed tree root at an instant (`snap_id`); storage policy is a proposal |
| **tx** | One committed batch on the log (`tx_seq` + HLC); forward and optional backward ops |
| **branch** | Independent line of head pointers, including forks |
| **read time** | `(branch_id, snap_id, tx_seq, hlc)` projection used to pin reads and rewinds |

**Form:** usage by family. Internal hooks are not model-facing.

### Read time / query

| Usage | Meaning |
|---|---|
| `history.read_time <ws_id> <branch_id> [--at hlc]` | Latest committed point at or before HLC; no new table |
| `history.query <ws_id> [--branch id] [--from-hlc t] [--to-hlc t] [--cursor c] [--limit N]` | Keyset history page; returns the page's `read_time` |

### Record

| Usage | Meaning |
|---|---|
| `history.commit_batch <branch> <base_snap> <records...>` | Internal auto-hook; append a tx and a new snapshot |
| `history.record_irreversible <branch> <base_snap> <descriptor> [invocation_id...]` | Mark an external effect; `is_reversible = 0` |

### Reconstruct / diff / fork / replay

| Usage | Meaning |
|---|---|
| `history.reconstruct <snap_id> [path]` | Tree or one file at a snapshot |
| `history.diff <a> <b> [--scope paths\|snapshot\|workspace]` | Changed paths between snapshots |
| `history.fork <snap_id> <target_mount_path>` | Copy a branch and mount |
| `history.replay <scope> <t_a> <t_b> --mode state_scrub\|reexec` | Scrub state, or re-execute honestly when allowed |

### Rewind

| Usage | Meaning |
|---|---|
| `history.rewind <target> [--scope files\|context\|both] [--compensate]` | Append a restore to a tx or HLC; materialize target snapshot by default; explicit inverse/compensation only when requested |

**Syntax:** the log is append-only — a rewind appends a restore and never truncates. The three mechanisms do not compete: an event records, a snapshot accelerates, a backward op undoes one step. Dropping any one is a different design, not a simplification. The restore event is appended; branch heads advance to it; target snapshot contents are materialized; compensation is explicit. Crossing an irreversible marker requires explicit human acknowledgment, and the runtime never fabricates external undo. Failed or rejected calls record an audit event without minting a snapshot. Every row carries actor/source so model, human, and tool effects stay attributable.

**Composition rule:** `read_time`, `query`, `diff`, `reconstruct`, and `replay` all compose from snapshot and log atoms. Dedicated instructions are `commit_batch`, `record_irreversible`, and `rewind`: a commit must be atomic across rows, irreversible markers must be recorded, and a multi-scope rewind must check irreversible markers in one step.

Concurrency claims belong to [`concurrency.md`](concurrency.md). OTel-shaped correlation and read-only projections belong to [`traceability.md`](traceability.md). HLC, forward/backward op storage, and zstd thresholds remain implementation details.
