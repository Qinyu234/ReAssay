# traceability

Traceability records object snapshots. Every accepted atomic instruction produces one trace, and every trace has one unique `trace_id`.

A `trace_id` projects to exactly one snapshot. Reads use the projected snapshot, never live state. Corrections append new traces; they never rewrite an existing snapshot.

Trace guarantees apply only to registered instructions. Unregistered activity may be observed, but it is not protected trace evidence.

Snapshots are instruction-granular: one accepted instruction produces one trace and one projected snapshot. Ordering uses a hybrid logical clock (HLC); the HLC is recorded with the trace and snapshot. HLC gives each observed event a unique order. Concurrency correctness comes from the expected-state check, not from HLC. HLC never resolves a conflict, merges writes, or hides a stale write.



