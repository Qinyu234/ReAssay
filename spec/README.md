# ReAssay TLA+ Specifications Index

- [`Spec_Authority.tla`](Spec_Authority.tla) / [`Spec_Authority.cfg`](Spec_Authority.cfg) — Monotonic vertical grant lattice, static Two-Room isolation, dynamic `tainted_private` monotonicity across `Preset` switches / context carries, and turn-scoped `principal_token` revocation.
- [`Spec_Storage.tla`](Spec_Storage.tla) / [`Spec_Storage.cfg`](Spec_Storage.cfg) — Write-once immutable CAS blobs, snapshot refinement (`oracleSnaps`), and reversible Bash kernel operations (`splice`, `rm`, `rm_restore`, non-overwriting `mv`, `checkout_copy`).
- [`Spec_Concurrency.tla`](Spec_Concurrency.tla) / [`Spec_Concurrency.cfg`](Spec_Concurrency.cfg) — Single-machine HLC monotonicity, two-phase `(ReadSet ∪ WriteSet)` conflict validation preventing both Write Skew and Lost Update, scoped branch halt, and non-blocking read-only probes.
- [`Spec_SingleWriterTape.tla`](Spec_SingleWriterTape.tla) / [`Spec_SingleWriterTape.cfg`](Spec_SingleWriterTape.cfg) — `Tape` 6 primitives, per-sequence single-writer lease invariant, and non-vacuous `BlockingGate` (`Ready`, `YieldedTool`, `BlockedHuman`, `Halted`) write/lease exclusivity.
