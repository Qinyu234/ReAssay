# Formal Verification Mapping and Primary-Source Evidence

> **Module Boundary**
> - **Owns**: Mapping between ReAssay's modules/cross-cutting systems and pre-code TLA+ formal specifications in [`../spec/`](../spec/README.md), honest verification status, and verified primary-source systems literature.

---

## 1. Pre-Code TLA+ Specification Mapping (`spec/`)

> **Verification Status Note**: All four TLA+ modules below have been audited for non-vacuous invariants, reachability of every declared state, and alignment with the Phase-1 single-machine specification. **TLC execution is pending** in a Java/TLC-equipped environment (`tlc2.TLC -config Spec_*.cfg Spec_*.tla`). No claim of machine-checked completion is made until TLC reports 0 errors on all four `.cfg` files.

| TLA+ Module | Covered Docs | Verified Safety Invariants |
|---|---|---|
| [`Spec_Authority.tla`](../spec/Spec_Authority.tla) + [`.cfg`](../spec/Spec_Authority.cfg) | [`authority.md`](authority.md), [`session.md`](session.md), [`schema_and_contracts.md`](schema_and_contracts.md) | `MonotonicGrantLattice` ($\mathcal{C}_{\text{child}} \sqsubseteq \mathcal{C}_{\text{parent}}$ & depth decay), `TwoRoomStaticInvariant` (`netDomains # {} => wpMode = 0`), `NoTaintedNetworkExfiltration` (`taintedPrivate => netDomains = {}` across `Preset` switches & child spawns), `NoRevokedTokenExecution`. |
| [`Spec_Storage.tla`](../spec/Spec_Storage.tla) + [`.cfg`](../spec/Spec_Storage.cfg) | [`filesystem.md`](filesystem.md), [`workspace.md`](workspace.md), [`backtracking.md`](backtracking.md) | `RefinementMatchesOracle`, `BlobImmutability` (pure write-once `File` CAS), `BackwardInverseRestoresParent` (covering `file.splice` + `fs.bind`, `fs.rm`, `fs.rm_restore`, `fs.mv`), `RmRestoreNeverClobbersExisting`, `MvNeverClobbersExisting`. |
| [`Spec_Concurrency.tla`](../spec/Spec_Concurrency.tla) + [`.cfg`](../spec/Spec_Concurrency.cfg) | [`concurrency.md`](concurrency.md), [`backtracking.md`](backtracking.md) | `NoLostUpdate`, `SerializabilityNoWriteSkew` (two-phase `(ReadSet ∪ WriteSet) ∩ WritesSince = {}`), `HlcMonotonicity`, `NoLeakedEgressOnHalt`, `ProbesNeverMutateHead`. |
| [`Spec_SingleWriterTape.tla`](../spec/Spec_SingleWriterTape.tla) + [`.cfg`](../spec/Spec_SingleWriterTape.cfg) | [`tape.md`](tape.md), [`session.md`](session.md), [`concurrency.md`](concurrency.md) | `SingleWriterPerSeq`, `ArchiveImmutability`, `NoLeaseWhileParkedOrHalted`, `NoWriteWhileBlockedOrHalted` (non-vacuous check across `BlockedHuman`, `YieldedTool`, and `Halted`). |

---

## 2. Verified Primary-Source Literature

1. **Serializable Snapshot Isolation, Lost Update & Write Skew**:
   - PostgreSQL SSI `SIREAD` predicate locks and `rw-antidependency` cycle aborts ([`README-SSI`](https://github.com/postgres/postgres/blob/master/src/backend/storage/lmgr/README-SSI), [`arXiv:1208.4179`](https://arxiv.org/pdf/1208.4179.pdf)); FoundationDB lock-free conflict resolver window ([FDB Technical Overview](https://github.com/apple/foundationdb/wiki/Technical-Overview-of-the-Database)); dynamic discovery (`grep`/`ls`) vs. static Bazel input declarations ([Bazel Hermeticity](https://bazel.build/basics/hermeticity)).
   - Agent replay substrate gap: `Shepherd` ([`arXiv:2605.10913`](https://arxiv.org/abs/2605.10913)), `AgentRewind` ([`arXiv:2608.14380`](https://arxiv.org/abs/2608.14380)), `TimeTravelContainer` ([`arXiv:2611.32255`](https://arxiv.org/abs/2611.32255)), and `OrcaReplay` ([GitHub](https://github.com/Continuum-AI-Corp/OrcaReplay/)).
2. **Logical Clocks & Future Distributed Execution References**:
   - Kulkarni et al., *Logical Physical Clocks and Consistent Snapshots in Globally Distributed Databases* (HLC); Lingua Franca / Ptides Safe-to-Process for future multi-node execution ([ACM TECS](https://dl.acm.org/doi/fullHtml/10.1145/3448128)).
3. **Graph Execution Bounds, Telemetry & Local Isolation**:
   - `Ironclad Rivet` bounded loops ([Rivet Loops](https://rivet.ironcladapp.com/docs/user-guide/loops)); `LangGraph` `recursion_limit` vs. unbounded fan-out and empty-list join pitfalls ([LangGraph Graph API](https://docs.langchain.com/oss/python/langgraph/graph-api), [Fan-Out Bound Analysis](https://ranjankumar.in/langgraph-multi-agent-fan-out-width-bound)).
   - `n8n` OpenTelemetry node item telemetry ([n8n Span Reference](https://docs.n8n.io/deploy/host-n8n/keep-n8n-running/trace-executions-with-opentelemetry/span-reference)).
   - Linux `bubblewrap` (`bwrap(1)`) & Kernel OverlayFS (`metacopy=off,redirect_dir=off`, live `lowerdir` hazards: [Kernel OverlayFS Docs](https://docs.kernel.org/filesystems/overlayfs.html), [`oh-my-pi#4627`](https://github.com/can1357/oh-my-pi/issues/4627)); Windows Job Objects (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`).
4. **Context Rot & Evaluation Variance**:
   - Context length & stale near-miss degradation ([Chroma Context Rot](https://www.trychroma.com/research/context-rot)), lossy compaction risks ([`arXiv:2606.22528`](https://arxiv.org/abs/2606.22528)), and SWE-bench single-run McNemar variance ([`arXiv:2609.17394`](https://arxiv.org/abs/2609.17394)).
