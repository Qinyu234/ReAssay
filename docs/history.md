# `history`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Survey evidence: [`engineering/research/execution_history_product_survey.md`](engineering/research/execution_history_product_survey.md). Upstream: [`engineering/reference/upstream/`](engineering/reference/upstream/).

## Definition

`history` is the **append-only tape of committed effects**: OTel-shaped rows plus content-addressed snapshots, so that past states stay reconstructable, diffable, forkable, and rewindable. It is the canonical record of what happened and the only source of rollback truth. It records source state and committed effects; it does not claim to restore caches, installed environments, daemons, or ports.

## Necessity

Observability records that something ran; it cannot restore a tree. One tape keeps "what happened" and "what can be restored" honest, so debugging, evaluation, and human recovery never depend on invented undo.

## Supported

| Family | Supported examples (upstream) |
|---|---|
| Append-only effect log | Temporal workflow event history; git commit graph |
| OTel-shaped rows | span start/end/event, correlation ids, HLC, status, attributes |
| Content-addressed snapshots | Git trees/blobs; compression policy is a proposal |
| Reconstruct / replay | Temporal worker replay; snapshot restore views |
| Diff | path and snapshot diffs; changed-file lists |
| Rewind / fork | Pi `/tree` `/fork` `/clone`; IDE restore; `history.rewind` / `history.fork` |
| Irreversible markers | external push, mutating egress, billed send — classified under [`authority.md`](authority.md) |
| Attribution | actor/source per row: model, human, tool, or external drift |
| Read time | OTel trace time window ([`trace.md`](trace.md)); `history.read_time` |

**Not compatible by design:** truncating the log to implement undo; fabricating external undo; deleting recorded events; equating a context compact with a file rewind; treating `trace` as canonical storage.

## Basic / minimum units & syntax

**Units:** **event** → **snapshot** → **tx** → **branch** → **read time**.

| Unit | Role |
|---|---|
| **event** | OTel-shaped append-only row (`span_id`, HLC, name, status, attributes) |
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
| `history.rewind <target> [--scope files\|context\|both] [--compensate]` | Append a restore to a tx or HLC; snapshot restore by default |
| `history.rewind <target> --scope files\|context\|both --compensate` | Emit explicit inverse operations; opt-in only |

**Syntax:** the log is append-only — a rewind appends a restore and never truncates. The default rewind re-points the branch and materializes the target snapshot; compensation is explicit. Crossing an irreversible marker requires explicit human acknowledgment, and the runtime never fabricates external undo. Failed or rejected calls record an audit event without minting a snapshot. Every row carries actor/source so model, human, and tool effects stay attributable.

**Composition rule:** `read_time`, `query`, `diff`, `reconstruct`, and `replay` all compose from snapshot and log atoms. Only `commit_batch` and `rewind` are dedicated instructions, because a commit must be atomic across rows and a multi-scope rewind must check irreversible markers in one step.

Concurrency claims belong to [`concurrency.md`](concurrency.md). OTel-shaped correlation and read-only projections belong to [`trace.md`](trace.md). HLC, forward/backward snapshot storage, and zstd thresholds remain implementation details.
