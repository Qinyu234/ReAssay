# ReAssay

## naming
因为最近写生产系统，实验模型架构，搭建工作流。唯一的感受是我在不断enum enum with parallelled debug, 然后assay debug emum 
但是搜了一下assay被复用了n次，于是叫做reasssay。

**ReAssay** is a local-first, reversible state-machine substrate for autonomous coding and strictly vertical subagent engineering.

Instead of building an all-encompassing "AI OS" or adopting unconstrained runtime plugin architectures (such as `dsh`/Cordis middleware chains or `pi` mutable in-process extensions, which lack behavioral promises and break isolation), ReAssay separates domain modules cleanly from three universal cross-cutting systems—and keeps its Phase-1 contracts language-agnostic (PostgreSQL Schema + JSON-RPC Gateway + OpenTelemetry `ES` + Web SPA).

---

## Core Architectural Pillars

1. **Models as Stateless Enumerators + `Preset`-Level Edit Adaptation**: Models act as memoryless next-step policies over linear `Tape` prefixes across **three mainstream wire APIs** (**OpenAI** incl. OpenAI-compatible domestic models DeepSeek/Qwen/Kimi/GLM/Hunyuan, **Anthropic**, **Google Gemini**) with explicit `(provider * model * thinking_effort)` selection. Because file-edit schemas vary widely by model harness (Claude `str_replace`, Codex `apply_patch`, domestic vendor harnesses), **`sed` is removed from `Filesystem`**; each `Preset` owns its model-adapted edit contract lowering deterministically into the single kernel primitive `splice`. Skills stay radically simple as plain visible Markdown documents (`AGENTS.md` / `SKILL.md` / `skills/`).
2. **Closed Reversible Storage Kernel + Local `Boxfile` Exemptions**: `Filesystem` uses write-once immutable `zstd` CAS blobs and a closed reversible kernel (`cat`, `ls`, `grep`, `diff`, `splice`, `rm`, `rm_restore`, `mv`, `mkdir`, `rmdir`), while compilers, tests, package managers, and `git` run locally via `reassay.box.toml` with incremental `mtime`-preserving mirrors (and zero-overhead Windows Job Objects on Windows, no WSL2 or AppContainer memory tax).
3. **Three Orthogonal Cross-Cutting Systems (`Authority / Concurrency / Backtracking`)**:
   - **`Authority`**: Universal instruction gate splitting PDP (PostgreSQL `ROLE`/`RLS`/`SECURITY DEFINER`) and PEP (Host Gateway/Proxies), turn-scoped `principal_token` revocation, parent-configured vertical subagent grants (with disjoint `path_prefixes` support), and **Two-Room Taint Monotonicity** (`tainted_private => net_domains = ∅`).
   - **`Concurrency`**: Single-machine **HLC** causal ordering, two-phase short SQL transactions checking **`(ReadSet ∪ WriteSet) ∩ WritesSince = ∅`**, strictly **zero-merge vertical subagents** (Mode A: Completely Isolated Parallel Execution; Mode B: Central-Acceptance Competition via atomic `adopt_winner_snap`), non-blocking read-only probes (`stale_verification`), single-writer `Tape` leases, and `YieldedTool` async detach.
   - **`Backtracking`**: Append-only Copy-on-Branch `forward/backward` instruction streams internally, exposed externally through the **unified `Snapshot` + OpenTelemetry `Events & Spans` (`ES`)** interface (zero-translation Langfuse compatibility), scoped branch halt restore, and decoupled per-page Time-Travel.
4. **Eye-Friendly Nord Web UI & Strictly Vertical Subagents**: Delivered as a pure Web SPA in **Nord Dark** (optional **Nord Light**) across three screens (`Workspace`, `Session`, `Workflow`), using CodeMirror 6 + `@pierre/diffs` + `@pierre/trees` + `dockview` + `@xyflow/react` + **Langfuse** OTLP handoff.

---

## Architecture Map (Flat 6 Domain + 3 Cross-Cutting + 2 Contract Docs)

| Category | Document | Core Responsibility |
|---|---|---|
| **Domain** | [`docs/filesystem.md`](docs/filesystem.md) | Partitioned CAS `Filesystem`, write-once immutable `zstd`, model-agnostic kernel ISA (`splice`; `sed` moved to `Preset`), local `Boxfile` exemptions & Windows Job Object boundary, `curl` transport guards. |
| **Domain** | [`docs/tape.md`](docs/tape.md) | Pure autoregressive `Tape` (6 primitives), `Preset`-level model edit adaptation (Claude/Codex/Gemini/DeepSeek/Qwen/Kimi/GLM/HY), plain-doc Skills, 3-API adapters & `(provider * model * thinking_effort)`. |
| **Domain** | [`docs/workspace.md`](docs/workspace.md) | Page 1 (`Workspace`): Nord theme, Reader-First Logical vs. Visual lines, CodeMirror 6 human edits $\to$ `splice`/`rm`, `@pierre/diffs`, `@pierre/trees`, `dockview`. |
| **Domain** | [`docs/session.md`](docs/session.md) | Page 2 (`Session`): Linear triage + vertical subagent tree (zero-merge Mode A Isolated Partition & Mode B Central-Acceptance Competition), `/compact`, taint-guarded `Preset` switch, model tuple selector, `BlockingGate`. |
| **Domain** | [`docs/workflow.md`](docs/workflow.md) | Page 3 (`Workgraph / Trace` over unified `Snapshot + OTel ES` + Langfuse OTLP link) & open explorations (Feedback FSM harness, ECS choreography, horizontal composite nodes, future Cloud exec). |
| **Domain** | [`docs/experiment.md`](docs/experiment.md) | Open `Experiment` explorations (Phase-1 passive `Snapshot + OTel ES` lineage + Langfuse export, `pass@k` vs. `pass^k`, paired significance, read-only `Grader`, `Preset` edit-adapter ablations). |
| **Cross-Cutting** | [`docs/authority.md`](docs/authority.md) | Universal instruction gate, PDP/PEP split, turn-scoped `principal_token`, parent-configured subagent grant lattice (`path_prefixes`), Two-Room Taint Monotonicity, Use-Only `Secret` broker, post-proof destructive ops gate. |
| **Cross-Cutting** | [`docs/concurrency.md`](docs/concurrency.md) | Single-machine HLC, two-phase `(ReadSet ∪ WriteSet)` validation, zero-merge vertical isolation + `adopt_winner_snap`, non-blocking read-only probes, `Tape` leases, `YieldedTool`, `Watchdog`. |
| **Cross-Cutting** | [`docs/backtracking.md`](docs/backtracking.md) | Append-only Copy-on-Branch internal `forward/backward` streams exposed via unified `Snapshot` + OpenTelemetry `Events & Spans` (`ES`), scoped branch halt restore, decoupled per-page rewind. |
| **Contracts** | [`docs/schema_and_contracts.md`](docs/schema_and_contracts.md) | Language-agnostic PostgreSQL DDL (`meta.*`, `file.*`, `tape.*`, `run.*`, `trace.*`), security triggers, Gateway JSON-RPC envelope, OTel `ES` tables, and 3-API provider mapping matrix. |
| **Verification** | [`docs/verification.md`](docs/verification.md) | Pre-code TLA+ specification mapping (`spec/`) and verified primary-source systems literature. |

---

## Repository Navigation

- [`docs/README.md`](docs/README.md) — Flat documentation index (`6 domain + 3 cross-cutting + 2 contracts/verification`).
- [`spec/README.md`](spec/README.md) — Pre-code TLA+ formal specifications (`Spec_Authority`, `Spec_Storage`, `Spec_Concurrency`, `Spec_SingleWriterTape`).
- [`shim/README.md`](shim/README.md) — Optional zero-dependency loopback RPC client helpers (`Python`, `TypeScript`, `Rust`, `Go`, `Java`).
