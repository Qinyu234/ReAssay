# `concurrency`

Cross-cutting ordering document. Not a tool schema.

**Owns:** commit order, claims and expiring leases, conflict behavior, branch isolation, and idempotent, drained execution of irreversible effects.
**Does not own:** permission grants, snapshot content, trace rows, or tool-local failures.

## Definition

`concurrency` turns parallel writers into one honest order: **commit order in [`history.md`](history.md) is execution order**. A writer claims an expected head or sequence together with a lease expiry; a mismatch or an expired claim fails closed instead of silently overwriting another writer.

## Necessity

Humans, model turns, tool calls, child sessions, and workflow steps overlap. Without explicit claims, the newest write wins, a stale read can overwrite newer state, and a crash leaves the recorded order ambiguous. The system needs one small conflict rule before any elaborate scheduler.

## Supported

| Family | Current rule |
|---|---|
| Execution order | The order of successful commits to `history`; no separate scheduler defines truth. |
| Claimed writes | A context write claims `(context_id, expected_seq)`; an effect write claims the branch head or expected sequence. Every claim carries a `ttl_ms` lease; an expired claim is void and may be retaken. No lock survives a model send, a long tool run, or a crash. |
| Conflict + isolation | Fail closed; re-read and retry explicitly, with minimal, local correction. No silent merge, truncate, or last-writer-wins. A conflict never mutates the live host tree, so parallel attempts use branches and forks instead of sharing one mutable head. |
| External writes | Human, IDE, and tool writes are facts, not claims: they invalidate stale model claims, are attributed as drift, and are never overwritten silently or auto-merged. |
| Host resources | Ports, build directories, caches, and database files are leased with fencing; a TTL expiry is not proof that the process died. |
| Append-only + compensation | Streams and effect logs are append-only; a rewind appends a restore entry, never deletes records. Compensation is off by default; inverse and compensation primitives are explicit opt-in candidates. |
| Irreversible execution | Bind a deterministic idempotency key, deduplicate against committed and in-flight attempts, and wait up to `max_wait` for in-flight duplicates before the effect fires. A duplicate reuses the recorded outcome; an uncertain outcome halts for a human and is never blind-retried. |
| Continuation | A continued workflow re-reads the last recorded event; an old in-memory head is not a valid claim. A cancelled or stopped parent cascades to descendants without claiming new work. |

**Not compatible by design:** permanent cross-agent blocking locks; truncating history to resolve a conflict; pretending an external effect was compensated; a hidden supervisor that serializes without recording the claim; automatically retrying an irreversible call whose outcome is unknown.

## Basic / minimum units & syntax

**Units:** **writer** → **claim** → **head/sequence** → **outcome**.

| Unit | Role |
|---|---|
| **writer** | A turn, tool, human edit, child session, or workflow step. |
| **claim** | Expected `(stream/head, expected_seq)` plus a lease expiry. |
| **head/sequence** | The committed point the writer believes it is extending. |
| **outcome** | Commit, fail-closed conflict, cancel, expiry, or explicit branch halt. |

**Syntax:** a writer cannot commit without a matching unexpired claim; a stale or expired claim fails closed and the caller re-reads and retries explicitly. A rewind is a forward restore entry, not a log truncation.

## Extension boundary

HLC ordering, fenced auto-expiring leases, typed read/write sets, scoped branch halt, process-death proof before slot reuse, human presence leases, and send reservations may be added from measured contention. They must preserve the core claim: conflict is explicit and fail-closed, and no database lock is held across a model send or a long tool run.

These are implementation candidates, not current core syntax. See [`reference/capability_inventory.md`](reference/capability_inventory.md) for candidate status.

## Not owned

**Permission scopes and approvals:** [`authority.md`](authority.md). **Snapshot content and rollback truth:** [`history.md`](history.md). **Read-only event projection:** [`traceability.md`](traceability.md). **Tool-call schema:** [`model_actuation.md`](model_actuation.md).
