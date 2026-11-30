# ReAssay Documentation Index

- [`../README.md`](../README.md) — Top-level overview, core principles, architecture map, and repository entry points.

## Six Core Domain Modules
- [`filesystem.md`](filesystem.md) — Partitioned CAS `Filesystem`, write-once immutable `zstd`, model-agnostic kernel ISA (`splice` target; `sed` excluded from kernel), local `Boxfile` exemptions (incremental `mtime` mirrors & Windows Job Object boundary), and `curl` transport guards.
- [`tape.md`](tape.md) — Pure autoregressive `Tape` stream (6 primitives), immutable `Preset` with **model-adapted edit tools** (Claude, Codex, Gemini, DeepSeek, Qwen, Kimi, GLM, Hunyuan), **minimalist plain-document Skills**, explicit `(provider * model * thinking_effort)` split, and 3-API edge adapters.
- [`workspace.md`](workspace.md) — Page 1 (`Workspace`): eye-friendly **Nord** visual system (**Nord Dark** primary, **Nord Light** optional), Reader-First Logical vs. Visual line bridge, CodeMirror 6 human editing lowered to `splice`/`rm`, `@pierre/diffs`, `@pierre/trees`, `dockview`, and Workspace snapshot scrubber.
- [`session.md`](session.md) — Page 2 (`Session` / `mental_flow`): Linear triage + strict **vertical subagent tree** under **two zero-merge modes** (Completely Isolated Parallel Execution & Central-Acceptance Competition), `/compact`, taint-guarded `Preset` switch, `(provider * model * thinking_effort)` selector, `BlockingGate`, and decoupled rewind.
- [`workflow.md`](workflow.md) — Page 3 (`Workgraph / Trace` over unified `Snapshot + OTel ES` via `@xyflow/react` + `d3-dag` + Langfuse OTLP link) and open `Workflow` explorations (Signal-Processing Feedback FSM, ECS choreography, horizontal composite nodes, future Cloud exec).
- [`experiment.md`](experiment.md) — Open `Experiment` explorations: Phase-1 passive `Snapshot + OTel ES` lineage + Langfuse export, statistical variance (`pass@k` vs. `pass^k`), read-only `Grader`, and `Preset` edit-adapter ablations.

## Three Cross-Cutting Systems
- [`authority.md`](authority.md) — Universal instruction-adapted `Authority` gate: PDP (PostgreSQL) vs. PEP (Host Gateway/Proxies), turn-scoped `principal_token` revocation, parent-configured vertical subagent grants (including disjoint `path_prefixes`), Two-Room Taint monotonicity, Use-Only `Secret` broker, and post-proof gate for destructive operations.
- [`concurrency.md`](concurrency.md) — Single-machine bounded `Concurrency`: **HLC** causal ordering, two-phase short SQL transactions checking `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅`, zero-merge vertical isolation + atomic `adopt_winner_snap`, non-blocking read-only probes (`stale_verification`), single-writer `Tape` leases, `YieldedTool`, and `Watchdog`.
- [`backtracking.md`](backtracking.md) — Append-only + Copy-on-Branch (`抄写`) law, internal `forward/backward` instruction streams exposed externally through the **unified `Snapshot` + OpenTelemetry `Events & Spans` (`ES`)** interface, scoped branch halt restore, and per-page decoupled Time-Travel.

## Contracts & Verification
- [`schema_and_contracts.md`](schema_and_contracts.md) — Language-agnostic PostgreSQL DDL (`meta.*`, `file.*`, `tape.*`, `run.*`, `trace.*`), security triggers, Gateway JSON-RPC wire envelope, OTel `ES` schema, and 3-API provider mapping matrix.
- [`verification.md`](verification.md) — TLA+ formal specification mapping (`../spec/`) and primary-source systems literature.
