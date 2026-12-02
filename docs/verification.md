# Empirical Verification Posture, Retired TLA+ Reference, and Primary-Source Evidence

> **Module Boundary**
> - **Owns**: ReAssay's empirical verification strategy (executable negative security tests, deterministic replay checks, real task benchmarks), the retirement record for the exploratory TLA+ specifications in [`../spec/`](../spec/README.md), and verified primary-source systems literature.

---

## 1. Why TLA+ / TLC Is Retired as a Required Gate

**Decision**: TLA+ / TLC is **not** a required verification or exit gate for ReAssay.

- **Cost vs. Return**: Maintaining formal TLA+ specifications synchronized with evolving architecture carries real modeling and maintenance cost.
- **Uncontrollable External UB**: Complex real-world agent execution involves external processes, remote APIs, host filesystems, and optional optimistic reconciliation (`History-adjusting`) where external undefined behavior cannot be eliminated by a closed-world formal model.
- **Chosen Verification Strategy**: Enforce boundaries through **executable negative security tests** (Host Gateway `Authorizer` bypass attempts, Anti-CAS-Oracle probes, tainted raw `net_domains` / `public_only` endpoint/app switches, No-Write-Down `*-property`, concurrent duplicate `context.send` billing, Lost Update / Write Skew), **deterministic `execution_history` forward/compensation round-trip tests**, **runtime auditing**, and **empirical multi-language task benchmarks** ([`experiment.md`](experiment.md)).

### Historical TLA+ Exploratory Reference (`spec/`)
The four untouched `.tla` files in [`../spec/`](../spec/README.md) remain solely as historical exploratory sketches (retaining earlier `Tape`, `Session`, and `fs.rm_restore` identifiers; TLC was never executed and is not required):

| Historical TLA+ File | Related Current Concept Docs | Original Modeled Properties |
|---|---|---|
| [`Spec_Authority.tla`](../spec/Spec_Authority.tla) | [`authority.md`](authority.md), [`context.md`](context.md), [`schema_and_contracts.md`](schema_and_contracts.md) | Monotonic vertical grant attenuation, static Two-Room isolation, dynamic `tainted_private` monotonicity, turn-scoped `principal_token` revocation. |
| [`Spec_Storage.tla`](../spec/Spec_Storage.tla) | [`filesystem.md`](filesystem.md), [`workspace.md`](workspace.md), [`execution_history.md`](execution_history.md) | Write-once `File` CAS immutability and earlier 1-to-1 inverse sketches (since unified into 3-primitive CAS compensation in `execution_history.md`). |
| [`Spec_Concurrency.tla`](../spec/Spec_Concurrency.tla) | [`concurrency.md`](concurrency.md), [`execution_history.md`](execution_history.md) | Central HLC monotonicity, two-phase `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅`, scoped branch halt, non-blocking probes. |
| [`Spec_SingleWriterTape.tla`](../spec/Spec_SingleWriterTape.tla) | [`context.md`](context.md), [`execution_history.md`](execution_history.md), [`concurrency.md`](concurrency.md) | Single-writer per-sequence lease exclusivity and session wait-state write exclusion (historically named `BlockingGate` in the archived `.tla` sketch). |

---

## 2. Verified Primary-Source Literature & References

1. **Single-Writer SQLite, Serializable Snapshot Isolation, Lost Update & Write Skew**:
   - SQLite single-writer WAL transaction & isolation semantics ([SQLite Transactions](https://www.sqlite.org/lang_transaction.html), [Isolation](https://www.sqlite.org/isolation.html), [Transactional Guarantees](https://www.sqlite.org/transactional.html)).
   - PostgreSQL SSI `SIREAD` predicate locks and `rw-antidependency` cycle aborts for optional Phase-4 multiuser scaling ([`README-SSI`](https://github.com/postgres/postgres/blob/master/src/backend/storage/lmgr/README-SSI), [`arXiv:1208.4179`](https://arxiv.org/pdf/1208.4179.pdf)); FoundationDB lock-free conflict resolver window ([FDB Technical Overview](https://github.com/apple/foundationdb/wiki/Technical-Overview-of-the-Database)); dynamic discovery (`grep`/`ls`) vs. static Bazel input declarations ([Bazel Hermeticity](https://bazel.build/basics/hermeticity)).
   - Agent replay substrate gap: `Shepherd` ([`arXiv:2605.10913`](https://arxiv.org/abs/2605.10913)), `AgentRewind` ([`arXiv:2608.14380`](https://arxiv.org/abs/2608.14380)), `TimeTravelContainer` ([`arXiv:2611.32255`](https://arxiv.org/abs/2611.32255)), and `OrcaReplay` ([GitHub](https://github.com/Continuum-AI-Corp/OrcaReplay/)).
2. **Logical Clocks & Future Distributed Execution References**:
   - Kulkarni et al., *Logical Physical Clocks and Consistent Snapshots in Globally Distributed Databases* (HLC); Lingua Franca / Ptides Safe-to-Process for future multi-node execution ([ACM TECS](https://dl.acm.org/doi/fullHtml/10.1145/3448128)).
3. **Graph Execution Bounds, Telemetry & Local Isolation**:
   - `Ironclad Rivet` bounded loops ([Rivet Loops](https://rivet.ironcladapp.com/docs/user-guide/loops)); `LangGraph` `recursion_limit` vs. unbounded fan-out and empty-list join pitfalls ([LangGraph Graph API](https://docs.langchain.com/oss/python/langgraph/graph-api), [Fan-Out Bound Analysis](https://ranjankumar.in/langgraph-multi-agent-fan-out-width-bound)).
   - OpenTelemetry Trace Data Model & GenAI Semantic Conventions ([OTel Trace Data Model](https://opentelemetry.io/docs/specs/otel/trace/data-model/), [OTel GenAI Conventions](https://github.com/open-telemetry/semantic-conventions-genai)); **design references** (not runtime dependencies) for `workflow` / `experiment` / `trace`: Langfuse Datasets & Experiments ([Langfuse Docs](https://langfuse.com/docs/evaluation/experiments/datasets)) and `n8n` OpenTelemetry node-item execution telemetry ([n8n Span Reference](https://docs.n8n.io/deploy/host-n8n/keep-n8n-running/trace-executions-with-opentelemetry/span-reference)).
   - Linux `bubblewrap` (`bwrap(1)`) & Kernel OverlayFS (`metacopy=off,redirect_dir=off`, live `lowerdir` hazards: [Kernel OverlayFS Docs](https://docs.kernel.org/filesystems/overlayfs.html), [`oh-my-pi#4627`](https://github.com/can1357/oh-my-pi/issues/4627)); Windows Job Objects (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`).
4. **Tooling, Context Rot, Vendor Tool Contracts & Evaluation Variance**:
   - [`clice`](https://github.com/clice-io/clice) (modern Clang-based C/C++ LSP with crash-isolated workers and C++20 modules; optional evaluation candidate only).
   - Context length & stale near-miss degradation ([Chroma Context Rot](https://www.trychroma.com/research/context-rot)), lossy compaction risks ([`arXiv:2606.22528`](https://arxiv.org/abs/2606.22528)), and SWE-bench single-run McNemar variance ([`arXiv:2609.17394`](https://arxiv.org/abs/2609.17394)).
   - Curated 7-vendor model-visible tool & capability research in [`reference/README.md`](reference/README.md).
