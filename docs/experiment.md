# `experiment`: Agent Evaluation, Benchmark Ecosystem Compatibility, and Open Ablations

> **Module Boundary**
> - **Status**: Core evaluation goal (**open active-engine design**, deferred until Phase 1–3 headless execution and real local traces exist).
> - **Owns**: Evaluating agents in credible software engineering work to discover which capabilities, tool contracts, grammars, and concurrency modes actually matter—covering the Phase-1 passive lineage baseline, **common benchmark ecosystem compatibility** (importing standard task manifests and exporting standard patches/trajectories for external benchmark graders), paired A/B / repeated-trial methodology, read-only `Grader` isolation, and deterministic backtest vs. live re-run separation.
> - **Design References (Not Runtime Dependencies)**: **Langfuse** (Dataset / Experiment / Run / Trace / Observation data model) and **n8n** (node-item execution telemetry & step inspection patterns) serve strictly as **design references** for shaping ReAssay's `experiment`, `workflow`, and `trace` schemas—ReAssay does **not** couple to or require a running Langfuse or n8n service.
> - **No Separate `model_client` Concept**: Model/provider invocation is part of [`context`](context.md) and an experiment run, not a tenth top-level concept.
> - **Delegates To**: [`filesystem.md`](filesystem.md) & [`workspace.md`](workspace.md) (pinned multi-language project snapshots), [`context.md`](context.md) (exact initialized tool schemas, `Preset` edit adapters, `(provider * endpoint_id * model_id * thinking_effort)`), [`execution_history.md`](execution_history.md) (snapshot reconstruction & deterministic action replay), [`trace.md`](trace.md) (local OTel `ES` linkage), [`concurrency.md`](concurrency.md) (Reversible-first vs. History-adjusting comparison), [`authority.md`](authority.md) (grants; secrets never stored in evaluation artifacts).

---

## 1. Established Evaluation Scope & Record Separation

- **Phase-1 Five-Language Native Templates**: Agent-oriented project templates already exist for **TypeScript, Rust, Go, Python 3, and Java**. Each retains its own native toolchain and upstream/downstream suites rather than forcing one artificial uniform project. *([`clice`](https://github.com/clice-io/clice)—a modern Clang-based C/C++ LSP with crash-isolated worker processes and C++20 module support—remains only an optional evaluation candidate, not a commitment: the C++ ecosystem is largely broken, though C ABI interoperability remains essential for high-performance paths.)*
- **Comparison Dimensions**: Pin exact workspace `base_snap_id`, discovery scope, and `context` inputs to compare:
  - Model, provider, endpoint, thinking effort, and initialized `Preset` tool/edit definitions (`verbatim_replace` vs. `apply_patch_v1` vs. DSH `str_replace_editor` vs. Kimi/Qwen/Gemini/GLM/Hunyuan adapters);
  - Declarative Bash grammar / pattern-template profile (including pipeline handling) and `File + Filesystem` lowering;
  - Concurrency mode (`Reversible-first` vs. manual opt-in `History-adjusting`) and compaction policies.
- **Measured Signals**: Task pass/fail outcomes, tool/anchor failure rates, time and token cost, lock conflicts / halts / human interventions, and snapshot reconstruction fidelity.
- **Deterministic Backtest vs. Live Model Re-Run**: Replaying recorded compiled instructions from [`execution_history`](execution_history.md) to verify state reconstruction or grader behavior is strictly distinct from calling a stochastic model again via [`context`](context.md).
- **Strict Record Ownership**:
  - `experiment` owns what was compared (objective, dataset/case version, variant identity, run/attempt ID, grader scores, aggregate metrics, artifact references).
  - `context` owns exact model messages, initialized tool definitions, calls, results, and `/compact` boundaries.
  - `execution_history` owns compiled `forward_ops`/`compensation_ops` effects and snapshot reconstruction truth.
  - `trace` links all IDs using local OpenTelemetry `ES` tables (never replacing canonical `context` or `execution_history`).

---

## 2. Common Benchmark Ecosystem Compatibility (Import / Export Boundary)

Real-world coding and agent evaluation relies on established external benchmark ecosystems rather than bespoke isolated test harnesses. ReAssay's `experiment` layer must fit common benchmark workflows cleanly instead of forcing every benchmark to be rewritten inside ReAssay:

- **Standard Task / Dataset Ingestion**:
  - Support importing common benchmark instance manifests (JSONL / HuggingFace datasets such as **SWE-bench / SWE-bench Verified / SWE-bench Pro**, **Terminal-Bench**, **Aider polyglot**, **LiveCodeBench**, and external-app/web suites like **OSWorld / WebArena**): `(instance_id, repo, base_commit, problem_statement, environment_spec, metadata)`.
  - Map `(repo, base_commit)` directly onto ReAssay's `import_from_git` $\to$ pinned `base_snap_id` so every benchmark trial starts from an immutable, content-addressed Merkle snapshot.
- **Standard Submission & External-Grader Export**:
  - Export standard **unified diffs (`model_patch`)** computed deterministically from `eh.range_diff(base_snap_id, output_snap_id)`, standard **prediction JSONL** (`{ instance_id, model_name_or_path, model_patch }`), and portable trajectory logs (`context_events` + `trace_span_*`).
  - Allow official external containerized benchmark evaluators (e.g., SWE-bench Docker `FAIL_TO_PASS`/`PASS_TO_PASS` runners, **Inspect AI**, **Harbor**, or language-native CI containers) to score exported patches/snapshots externally and ingest their structured grading reports back into `experiment` runs.
- **Native Local Suites + External Benchmark Harnesses**: Use local read-only `Boxfile` graders for fast inner-loop ablations on the 5 language templates, and standard patch/trajectory export for official cross-system benchmark comparisons.

---

## 3. Phase 1 Passive Baseline (Zero Premature Complexity)

Phase 1 avoids building a speculative experiment dashboard or custom scoring engine. Instead, every run records clean immutable ground truth locally in SQLite through `execution_history`, `context`, and `trace`:
- Every `context.send` turn, competition candidate, `Boxfile` execution, and external app call emits a local OpenTelemetry Span pair (`trace_span_starts` + `trace_span_ends`) carrying `(input_snap_id, output_snap_id, context_id, seq, preset_id, edit_lowering_adapter, model_spec, hlc_stamp, concurrency_mode, gate_outcome)`.
- Local SQLite tables retain complete run/span/diff lineage directly—no external observability server is required.

---

## 4. Open Evaluation Problems (To Be Designed After Real Usage)

1. **Multi-Trial Variance & Paired Significance**: Single-run coding benchmark results suffer high variance (McNemar indistinguishability). Open design: structuring paired repeated trials over identical `base_snap_id` inputs and reporting `pass@k`, `pass^k`, token/latency percentiles, conflict/halt rates, and paired significance cleanly.
2. **Domain-Agnostic Read-Only `Grader` Isolation**: Mounting immutable `output_snap_id` trees strictly read-only (`mode = RO`, `net_domains = ∅`, `allowed_apps = ∅`) for deterministic unit test suites, formal proof checkers (e.g., Lean), external benchmark container adapters, human rubrics, or model-based graders without coupling domain logic into the ReAssay kernel.
3. **Controlled `Preset` & Grammar Ablations**: Quantifying how vendor-native edit contracts, stale-read rejection, declarative Bash syntax / template rules, pipeline handling, and compaction policies affect turn count, failure recovery, and reconstruction cost.
4. **Compensation Boundary, Schema, Retention & Privacy**: Infrequent `experiment` metadata mutations (case/arm/grader definitions, comparison selections) are compensated via append-only supersession (`comp.supersede_record` in `domain_compensations`), whereas executed live model trials and external grader runs are **never** un-executed ([`execution_history.md`](execution_history.md) §2). Case/dataset versioning schema, benchmark import/export adapter details, artifact payload storage location, retention windows, and privacy/redaction rules remain open. See [`reference/capability_inventory.md`](reference/capability_inventory.md) for the collected evaluation capability catalog.
