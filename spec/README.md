# ReAssay TLA+ Specifications Index

- [`Spec_Storage.tla`](Spec_Storage.tla) / [`Spec_Storage.cfg`](Spec_Storage.cfg) — Snapshot refinement (`oracleSnaps`), reversible Bash mutations (`sed`, `rm`, `rm_restore` path-absent precondition, `checkout_copy`), and `FOR SHARE` / `SKIP LOCKED` `zstd` tier lock exclusivity.
- [`Spec_TimeGate.tla`](Spec_TimeGate.tla) / [`Spec_TimeGate.cfg`](Spec_TimeGate.cfg) — Bounded countdown model of $T_{\text{delivery\_exp}} < T_{\text{commit\_wait}} < T_{\text{watchdog\_max}}$, Hiccup Meter global stall masking, two-phase `ReadSet`/`WriteSet` `SERIALIZABLE` commit, `NoLeakedIrreversibleOnRollback`, and `WriteSkewPrevented`.
- [`Spec_SingleWriterTape.tla`](Spec_SingleWriterTape.tla) / [`Spec_SingleWriterTape.cfg`](Spec_SingleWriterTape.cfg) — `Tape` 6 primitives, per-sequence single-writer lease invariant, `Session` `YieldedTool` / `BlockedHuman` gates, and monotonic `BEFORE INSERT` capability lattice meet.
