# ReAssay Documentation Index

- [`../README.md`](../README.md) — Top-level overview, core principles, architecture map, and repository entry points.
- [`../ROADMAP.md`](../ROADMAP.md) — Phased roadmap (Phase 0 $\to$ Phase 4), verification exit gates, and permanent non-goals.

## Six Core Domain Modules
- [`file.md`](file.md) — Bottom pure immutable **`File`** content substrate (`file.blobs`, write-once `zstd`), pure content ISA (`file.read`, `file.grep`, `file.diff`, `file.splice`), and effect-typed Bash lowering for clean `Authority` & `Concurrency` footprint calculation.
- [`tape.md`](tape.md) — Pure autoregressive `Tape` stream (6 primitives), immutable `Preset` with **model-adapted edit tools**, **minimalist plain-document Skills**, explicit `(provider * model * thinking_effort)` split, **DeepSeek Official API** Phase-1 baseline, and extended provider presets (OpenRouter, OpenCode, Volcengine, custom-port Ollama; Alibaba excluded).
- [`workspace.md`](workspace.md) — **`Workspace`** managed by **`Filesystem`** (`Path -> File` namespace ISA `fs.*`, canonical `/` paths, local `Boxfile` exemptions & Windows Job Object boundary, `curl` `QuarantineInbox`) + Page 1 **Human-Owned Nord UI** (Reader-First Logical vs. Visual lines, CodeMirror 6 $\to$ `file.splice + fs.bind`, `@pierre/diffs`, `@pierre/trees`, `dockview`).
- [`session.md`](session.md) — Page 2 (`Session` / `mental_flow`): Linear triage + strict **vertical subagent tree** under **two zero-merge modes** (Completely Isolated Parallel Execution & Central-Acceptance Competition), `/compact`, taint-guarded `Preset` switch, `(provider * model * thinking_effort)` selector, `BlockingGate`, and decoupled rewind.
- [`workflow.md`](workflow.md) — Page 3 (`Workgraph / Trace` over unified `Snapshot + OTel ES` via `@xyflow/react` + `d3-dag` + Langfuse OTLP link) and **semi-clarified `Workflow` direction** (Agent-Accommodating FSM, `Signal / Index Extraction`, Dynamic Entity + Communication View, deferred Cloud exec).
- [`experiment.md`](experiment.md) — Open `Experiment` explorations: Phase-1 passive `Snapshot + OTel ES` lineage + Langfuse export, statistical variance (`pass@k` vs. `pass^k`), read-only `Grader`, and `Preset` edit-adapter ablations.

## Three Cross-Cutting Systems
- [`authority.md`](authority.md) — Universal instruction-adapted `Authority` gate: PDP (PostgreSQL) vs. PEP (Host Gateway/Proxies), turn-scoped `principal_token` revocation, parent-configured vertical subagent grants (including disjoint `path_prefixes`), Two-Room Taint monotonicity, Use-Only `Secret` broker, and post-proof gate for destructive operations.
- [`concurrency.md`](concurrency.md) — Single-machine bounded `Concurrency`: **HLC** causal ordering, two-phase short SQL transactions checking `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅`, zero-merge vertical isolation + atomic `adopt_winner_snap`, non-blocking read-only probes (`stale_verification`), single-writer `Tape` leases, `YieldedTool`, and `Watchdog`.
- [`backtracking.md`](backtracking.md) — Append-only + Copy-on-Branch (`抄写`) law, internal `forward/backward` instruction streams exposed externally through the **unified `Snapshot` + OpenTelemetry `Events & Spans` (`ES`)** interface, scoped branch halt restore, and per-page decoupled Time-Travel.

## Contracts & Verification
- [`schema_and_contracts.md`](schema_and_contracts.md) — Language-agnostic PostgreSQL DDL (`meta.*`, `file.*`, `tape.*`, `run.*`, `trace.*`), security triggers, Gateway JSON-RPC wire envelope, OTel `ES` schema, and 3-API provider mapping matrix.
- [`verification.md`](verification.md) — TLA+ formal specification mapping (`../spec/`) and primary-source systems literature.
