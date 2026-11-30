# ReAssay

## naming
因为最近写生产系统，实验模型架构，搭建工作流。唯一的感受是我在不断enum enum with parallelled debug, 然后assay debug emum 
但是搜了一下assay被复用了n次，于是叫做reasssay。

**ReAssay** is a local-first, reversible state-machine substrate for autonomous coding and strictly vertical subagent engineering.

### Design Thesis
> Text is the boundary of human specification. Today's agent capability is **`Taste + Model + Scaffold`**, where `Scaffold` is the mandatory bridge converting `Context -> Execution`. As human `Taste` is progressively absorbed by alignment and joint model-harness co-training, future agents will increasingly bootstrap their own environments. ReAssay's goal is therefore **not** a rigid monolithic harness or an unconstrained runtime plugin ecosystem (like `dsh`/Cordis middleware chains or `pi` mutable in-process extensions), but a **minimal, reversible, universal subset of primitives** from which models can safely assemble the environment they are trained for—kept language-agnostic across PostgreSQL Schema + JSON-RPC Gateway + OpenTelemetry `ES` + Human-Owned Nord Web SPA.

---

## Core Architectural Pillars

1. **Models as Stateless Enumerators + `Preset`-Level Edit Adaptation**: Models act as memoryless next-step policies over linear `Tape` prefixes across **three mainstream wire APIs** (**OpenAI** incl. OpenAI-compatible domestic models DeepSeek/Qwen/Kimi/GLM/Hunyuan, **Anthropic**, **Google Gemini**) with explicit `(provider * model * thinking_effort)` selection. Because file-edit schemas vary widely by model harness (Claude `str_replace`, Codex `apply_patch`, domestic vendor harnesses), **`sed` is removed from the `File` kernel**; each `Preset` owns its model-adapted edit contract lowering deterministically into pure `file.splice` + `fs.bind`. Skills stay radically simple as plain visible Markdown documents (`AGENTS.md` / `SKILL.md` / `skills/`).
2. **Two-Layer Storage Split (`File` Pure Content vs. `Workspace` `Filesystem`) + Local `Boxfile` Exemptions**: The bottom **`File`** layer stores write-once immutable `zstd` CAS blobs and exposes only pure content primitives (`file.read`, `file.grep`, `file.diff`, `file.splice`), while **`Workspace`** is managed by the **`Filesystem`** namespace layer (`fs.resolve`, `fs.ls`, `fs.bind`, `fs.rm`/`fs.rm_restore`, `fs.mv`, `fs.mkdir`/`fs.rmdir`). External commands preserve POSIX Bash ergonomics while lowering internally into effect-typed `File + Filesystem` steps so `Authority` and `Concurrency` footprints are exact. Local toolchains run via `reassay.box.toml` with incremental `mtime`-preserving mirrors (and zero-overhead Windows Job Objects on Windows, no WSL2 or AppContainer memory tax).
3. **Three Orthogonal Cross-Cutting Systems (`Authority / Concurrency / Backtracking`)**:
   - **`Authority`**: Universal instruction gate splitting PDP (PostgreSQL `ROLE`/`RLS`/`SECURITY DEFINER`) and PEP (Host Gateway/Proxies), turn-scoped `principal_token` revocation, parent-configured vertical subagent grants (with disjoint `path_prefixes` support), and **Two-Room Taint Monotonicity** (`tainted_private => net_domains = ∅`).
   - **`Concurrency`**: Single-machine **HLC** causal ordering, two-phase short SQL transactions checking **`(ReadSet ∪ WriteSet) ∩ WritesSince = ∅`**, strictly **zero-merge vertical subagents** (Mode A: Completely Isolated Parallel Execution; Mode B: Central-Acceptance Competition via atomic `adopt_winner_snap`), non-blocking read-only probes (`stale_verification`), single-writer `Tape` leases, and `YieldedTool` async detach.
   - **`Backtracking`**: Append-only Copy-on-Branch `forward/backward` instruction streams internally, exposed externally through the **unified `Snapshot` + OpenTelemetry `Events & Spans` (`ES`)** interface (zero-translation Langfuse compatibility), scoped branch halt restore, and decoupled per-page Time-Travel.
4. **Eye-Friendly Nord Web UI & Strictly Vertical Subagents**: Delivered as a pure Web SPA in **Nord Dark** (optional **Nord Light**) across three screens (`Workspace`, `Session`, `Workflow`), using CodeMirror 6 + `@pierre/diffs` + `@pierre/trees` + `dockview` + `@xyflow/react` + **Langfuse** OTLP handoff.

---

## Architecture Map (Flat 6 Domain + 3 Cross-Cutting + 2 Contract Docs)

| Category | Document | Core Responsibility |
|---|---|---|
| **Domain** | [`docs/file.md`](docs/file.md) | Bottom pure immutable `File` CAS substrate (write-once `zstd`), pure content ISA (`file.read/grep/diff/splice`), and effect-typed Bash lowering. |
| **Domain** | [`docs/tape.md`](docs/tape.md) | Pure autoregressive `Tape` (6 primitives), `Preset` edit adaptation, plain-doc Skills, DeepSeek MVP baseline + extended providers (OpenRouter/OpenCode/Volcengine/custom-port Ollama; Alibaba excluded) & `(provider * model * thinking_effort)`. |
| **Domain** | [`docs/workspace.md`](docs/workspace.md) | `Workspace` managed by `Filesystem` (`fs.*` namespace ISA, local `Boxfile` & Windows Job Object boundary, `curl` `QuarantineInbox`) + Page 1 Human-Owned Nord Reader UI (CodeMirror 6, `@pierre/diffs`, `@pierre/trees`, `dockview`). |
| **Domain** | [`docs/session.md`](docs/session.md) | Page 2 (`Session`): Linear triage + vertical subagent tree (zero-merge Mode A Isolated Partition & Mode B Central-Acceptance Competition), `/compact`, taint-guarded `Preset` switch, model tuple selector, `BlockingGate`. |
| **Domain** | [`docs/workflow.md`](docs/workflow.md) | Page 3 (`Workgraph / Trace` over unified `Snapshot + OTel ES` + Langfuse OTLP link) & semi-clarified Agent-Accommodating FSM (`Signal / Index Extraction`, Dynamic Entity + Communication View, deferred Cloud exec). |
| **Domain** | [`docs/experiment.md`](docs/experiment.md) | Open `Experiment` explorations (Phase-1 passive `Snapshot + OTel ES` lineage + Langfuse export, `pass@k` vs. `pass^k`, paired significance, read-only `Grader`, `Preset` edit-adapter ablations). |
| **Cross-Cutting** | [`docs/authority.md`](docs/authority.md) | Universal instruction gate, PDP/PEP split, turn-scoped `principal_token`, parent-configured subagent grant lattice (`path_prefixes`), Two-Room Taint Monotonicity, Use-Only `Secret` broker, post-proof destructive ops gate. |
| **Cross-Cutting** | [`docs/concurrency.md`](docs/concurrency.md) | Single-machine HLC, two-phase `(ReadSet ∪ WriteSet)` validation, zero-merge vertical isolation + `adopt_winner_snap`, non-blocking read-only probes, `Tape` leases, `YieldedTool`, `Watchdog`. |
| **Cross-Cutting** | [`docs/backtracking.md`](docs/backtracking.md) | Append-only Copy-on-Branch internal `forward/backward` streams exposed via unified `Snapshot` + OpenTelemetry `Events & Spans` (`ES`), scoped branch halt restore, decoupled per-page rewind. |
| **Contracts** | [`docs/schema_and_contracts.md`](docs/schema_and_contracts.md) | Language-agnostic PostgreSQL DDL (`meta.*`, `file.*`, `tape.*`, `run.*`, `trace.*`), security triggers, Gateway JSON-RPC envelope, OTel `ES` tables, and 3-API provider mapping matrix. |
| **Verification** | [`docs/verification.md`](docs/verification.md) | Pre-code TLA+ specification mapping (`spec/`) and verified primary-source systems literature. |

---

## Repository Navigation

- [`ROADMAP.md`](ROADMAP.md) — Phased execution roadmap (Phase 0 $\to$ Phase 4), hard exit gates, and permanent non-goals.
- [`docs/README.md`](docs/README.md) — Flat documentation index (`6 domain + 3 cross-cutting + 2 contracts/verification`).
- [`spec/README.md`](spec/README.md) — Pre-code TLA+ formal specifications (`Spec_Authority`, `Spec_Storage`, `Spec_Concurrency`, `Spec_SingleWriterTape`).
- [`shim/README.md`](shim/README.md) — Optional zero-dependency loopback RPC client helpers (`Python`, `TypeScript`, `Rust`, `Go`, `Java`).
