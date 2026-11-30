# Verification Mapping and Primary-Source Evidence

> **Module Boundary**
> - **Owns**: Mapping between ReAssay's cross-cutting systems (`Authority`, `Concurrency`, `Backtracking`) and formal TLA+ specifications in [`../../spec/`](../../spec/README.md), plus verified primary-source systems literature.

---

## 1. Pre-Code TLA+ Specification Mapping (`spec/`)

Following Lamport's *Real-Time is Really Simple* ([`charme2005.pdf`](https://lamport.azurewebsites.net/pubs/charme2005.pdf)), all specifications avoid unbounded integer clocks via finite countdown domains:

| TLA+ Module | Verified Modules | Checked Safety Invariants |
|---|---|---|
| [`Spec_Storage.tla`](../../spec/Spec_Storage.tla) + [`.cfg`](../../spec/Spec_Storage.cfg) | [`backend/filesystem.md`](../backend/filesystem.md), [`backtracking.md`](backtracking.md) | `RefinementMatchesOracle`, `BackwardInverseRestoresParent`, `RmRestoreNeverClobbersExisting`, `LockExclusivityInvariant` (`FOR SHARE` vs. `SKIP LOCKED`). |
| [`Spec_TimeGate.tla`](../../spec/Spec_TimeGate.tla) + [`.cfg`](../../spec/Spec_TimeGate.cfg) | [`concurrency.md`](concurrency.md), [`backtracking.md`](backtracking.md) | `BarrierInequalityHolds` ($T_{\text{delivery\_exp}} < T_{\text{commit\_wait}} < T_{\text{watchdog\_max}}$), `NoLeakedIrreversibleOnRollback`, `WriteSkewPrevented`. |
| [`Spec_SingleWriterTape.tla`](../../spec/Spec_SingleWriterTape.tla) + [`.cfg`](../../spec/Spec_SingleWriterTape.cfg) | [`authority.md`](authority.md), [`backend/tape.md`](../backend/tape.md), [`frontend/interaction_and_session.md`](../frontend/interaction_and_session.md) | `SingleWriterPerSeq`, `ArchiveImmutability`, `MonotonicGrantLattice` ($\mathcal{C}_{\text{child}} \sqsubseteq \mathcal{C}_{\text{parent}}$), `NoSendWhileBlockedOrYielded`. |

---

## 2. Verified Primary-Source Evidence

1. **`ReadSet` Conflict Detection & Write Skew**:
   - PostgreSQL SSI `SIREAD` predicate locks and `rw-antidependency` cycle aborts ([`README-SSI`](https://github.com/postgres/postgres/blob/master/src/backend/storage/lmgr/README-SSI), [`arXiv:1208.4179`](https://arxiv.org/pdf/1208.4179.pdf)); FoundationDB lock-free Resolver window ([FDB Technical Overview](https://github.com/apple/foundationdb/wiki/Technical-Overview-of-the-Database)); dynamic discovery (`grep`/`ls`) vs. static Bazel input declarations ([Bazel Hermeticity](https://bazel.build/basics/hermeticity)).
   - Replay substrate gap: `Shepherd` ([`arXiv:2605.10913`](https://arxiv.org/abs/2605.10913)), `AgentRewind` ([`arXiv:2608.14380`](https://arxiv.org/abs/2608.14380)), `TimeTravelContainer` ([`arXiv:2611.32255`](https://arxiv.org/abs/2611.32255)), and `OrcaReplay` ([GitHub](https://github.com/Continuum-AI-Corp/OrcaReplay/)) lack joint per-span `ReadSet` + snapshot digest indexing.
2. **Explicit Time Windows & Commit-Wait**:
   - Lingua Franca / Ptides Safe-to-Process ($\text{STP} = t_q + D + L + E$) and explicit tardy violation handling ([ACM TECS](https://dl.acm.org/doi/fullHtml/10.1145/3448128), [LF Distributed Execution](https://www.lf-lang.org/docs/0.11.0/writing-reactors/distributed-execution/)).
3. **Graph Execution Bounds, `n8n` Telemetry & Local `OverlayFS` Pitfalls**:
   - `Ironclad Rivet` bounded `Loop Controller` ([Rivet Loops](https://rivet.ironcladapp.com/docs/user-guide/loops)); `LangGraph` `recursion_limit` vs. unbounded dynamic `Send` fan-out and empty-list join bypass ([LangGraph Graph API](https://docs.langchain.com/oss/python/langgraph/graph-api), [Fan-Out Width Bound Analysis](https://ranjankumar.in/langgraph-multi-agent-fan-out-width-bound)).
   - `n8n` per-node OTel item telemetry (`n8n.node.items.input`, `n8n.node.items.output`, `n8n.node.termination_reason`, `n8n.workflow.version_id`) and `Schema / Table / JSON` node payload inspection ([n8n Span Reference](https://docs.n8n.io/deploy/host-n8n/keep-n8n-running/trace-executions-with-opentelemetry/span-reference), [n8n Work with Data](https://docs.n8n.io/build/work-with-data), [n8n Understand Executions](https://docs.n8n.io/build/understand-workflows/understand-executions)).
   - `bubblewrap` non-ancestor path invariants ([`bwrap(1)`](https://man.archlinux.org/man/extra/bubblewrap/bwrap.1.en), [Kernel OverlayFS Docs](https://docs.kernel.org/filesystems/overlayfs.html)), live `lowerdir` corruption and WSL2 `fuse-overlayfs` overhead ([`oh-my-pi#4627`](https://github.com/can1357/oh-my-pi/issues/4627)), and `metacopy=off,redirect_dir=off` xattr rules ([Linux Foundation OverlayFS Deck](https://events19.linuxfoundation.cn/wp-content/uploads/2017/11/overlayfs_-Current-Status-and-Upcoming-Future_Yi-Zhang.pdf)).
4. **Context Rot & Paired Evaluation Variance**:
   - Input length / stale near-miss degradation ([Chroma Context Rot](https://www.trychroma.com/research/context-rot)), lossy compaction risks ([`arXiv:2606.22528`](https://arxiv.org/abs/2606.22528)), and SWE-bench single-run McNemar indistinguishability ([`arXiv:2609.17394`](https://arxiv.org/abs/2609.17394)).
