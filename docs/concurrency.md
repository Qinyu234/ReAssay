# concurrency

Concurrency exists to let independent work proceed, not to establish one total correctness order. A write checks its expected state and fails closed when that state changed; the caller decides whether to retry, fork, or stop.

Compensation is automatic when enabled. The operation must explicitly turn compensation on; once on, the runtime applies the recorded compensation without asking again. A conflict must never silently overwrite data or report a fabricated success. HLC orders events; it does not resolve conflicts or authorize a write.

## File locking and commit (initial design draft)

Status: initial design draft. Lock granularity and lease duration are not final. Multidevice handoff and sync are explicitly out of scope. The following invariants are fixed:

- A lock is a write claim over a path scope. It is not a permission grant; `authority` must already allow the write.
- A claim names its principal, scope, and expected snapshot or `trace_id`.
- Overlapping writes contend. Reads do not take a lock.
- Commit is compare-and-swap: the expected snapshot must still match. A mutating Tier 2 batch commits as one `traceability` batch.
- A stale commit fails closed and leaves no partial write.
- Release, transfer, and takeover are explicit. Takeover revokes the previous claim; that holder's later writes fail closed.
- No silent lock expiry, lock stealing, or last-writer-wins. A stale or abandoned claim requires explicit human takeover.




