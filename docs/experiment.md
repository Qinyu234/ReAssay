# `Experiment`: Passive OTel Lineage Baseline and Open Evaluation Explorations

> **Module Boundary**
> - **Status**: **Open Design Problem** (deferred for active evaluation UI/engines until the Phase-1 kernel and real local traces exist).
> - **Owns**: Phase-1 passive trace lineage baseline built on **`Snapshot + OpenTelemetry ES`** ([`backtracking.md`](backtracking.md)) + Langfuse export, and open design questions for statistical grading, variance analysis, and A/B harness comparisons (including benchmarking model-specific `Preset` edit adapters across Claude, Codex, Gemini, DeepSeek, Qwen, Kimi, GLM, and Hunyuan).
> - **Delegates To**: [`file.md`](file.md) (immutable `File` substrate), [`workspace.md`](workspace.md) (immutable `Workspace` snapshot mounting for read-only evaluation), [`tape.md`](tape.md) (`Preset` edit adapters & `(provider * model * thinking_effort)` metadata), [`workflow.md`](workflow.md) (Langfuse OTLP trace bridge).

---

## 1. Phase 1 Passive Baseline (Zero Premature Complexity)

Phase 1 intentionally avoids building a speculative experiment engine or scoring dashboard. Instead, every run records clean immutable ground truth via the unified **`Snapshot + OTel ES`** contract:
- Every `Tape` turn, competition candidate, and `Boxfile` execution emits an OpenTelemetry Span carrying `(input_snap_id, output_snap_id, tape_id, seq, preset_id, edit_lowering_adapter, model_spec, hlc_stamp, gate_outcome)`.
- Raw spans and events export via OTLP to **Langfuse** for ad-hoc trajectory inspection.

---

## 2. Open Evaluation Problems (To Be Designed After Real Usage)

1. **Multi-Trial Variance & Paired Significance**:
   - Single-run pass/fail comparisons on coding benchmarks suffer high variance (McNemar indistinguishability). Open design: how to structure paired repeated trials over identical `base_snap_id` inputs and report `pass@k`, `pass^k`, token/latency percentiles, conflict/halt rates, and paired significance tests cleanly.
2. **Domain-Agnostic Read-Only `Grader` Isolation**:
   - How external evaluators (unit test suites, formal proof checkers like Lean, benchmark scripts, or human rubrics) mount immutable `output_snap_id` trees strictly read-only (`mode = RO`, `net_domains = ∅`) and emit structured multi-dimensional metrics without coupling domain logic into the ReAssay kernel.
3. **Controlled Harness & `Preset` Adapter Ablations**:
   - Once `Experiment` is designed, ReAssay becomes a controlled testbed for comparing model-specific `Preset` edit adapters (`verbatim_replace` vs. `apply_patch_v1` vs. domestic-model harness tools for DeepSeek/Qwen/Kimi/GLM/HY), compaction policies, and `(provider * model * thinking_effort)` routing tradeoffs.
