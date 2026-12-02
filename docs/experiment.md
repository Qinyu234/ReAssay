# `experiment` *(Placeholder — Intentionally Undesigned)*

> **Status**: **Not designed yet.** `experiment` is deliberately left as a lightweight placeholder until real Phase 1–3 runs and cases feed back concrete evaluation requirements.

- **Design References (Not Runtime Dependencies)**: **Langfuse** (Dataset / Experiment / Run model) and **n8n** serve only as conceptual references.
- **Links**: [`execution_history.md`](execution_history.md) · [`trace.md`](trace.md) · [`context.md`](context.md) · [`concurrency.md`](concurrency.md).

---

## Core Constraints to Preserve Until Design Starts
- **Why Local Snapshots & `trace` Matter**: Agent runs are expensive, test cases are scarce, models change rapidly, open-weight frontier models may grow scarcer, and closed APIs can shut down unpredictably—so Phase 1 passively records complete local `context`, `execution_history` snapshots, and `trace_span_*` lineage.
- **Benchmark Ecosystem Compatibility**: Plan clean import/export adapters rather than rewriting external benchmarks—ingest standard manifests (`SWE-bench`, `Terminal-Bench`, `Aider`, `LiveCodeBench`, etc.) via `import_from_git` $\to$ `base_snap_id`, and export standard unified diffs (`model_patch` via `eh.diff`), prediction JSONL, and trajectory logs for external containerized graders (**Inspect AI**, **Harbor**, official Docker suites).
- **Native Language Templates**: Keep native toolchains for **TypeScript, Rust, Go, Python 3, and Java** (no `model_client` top-level concept; infrequent metadata edits compensate via `comp.supersede_record`).
- **Deferred Until Real Runs Exist**: Paired multi-trial statistics (`pass@k`, `pass^k`, McNemar), read-only `Grader` isolation, and `Preset`/grammar/pipeline/concurrency ablation harnesses.
