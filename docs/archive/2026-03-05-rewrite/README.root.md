# ReAssay

**ReAssay** is a local-first, reversible state-machine substrate for daily autonomous coding, strictly vertical subagent engineering, and reproducible agent evaluation. It explores the smallest useful set of primitives bridging model `context` (projection) to controlled execution—with explicit `forward`/`backward` snapshot history (`execution_history`), structured `trace` views, and stable language-agnostic contracts.

> **Documentation Architecture (`6 + 3` Core Concepts + Delegated Engineering Specs)**:
> - **Top-Level `6 + 3` Concept Docs (`docs/*.md`)**: Define strict module boundaries, aligned vocabulary, core primitive interfaces, and hard invariants.
> - **Delegated Engineering Specs (`docs/engineering/*.md`)**: Hold physical SQLite (WAL) DDL, JSON-RPC 2.0 wire contracts, pinned dependency verdicts, UI visual tokens, and automated quality gates for build/test agent swarms.

---

## Compatibility, Ecosystem & Usage Posture

| Dimension | Specification & Compatibility |
|---|---|
| **Topology & Platforms** | API boundaries support multiagent + future multiuser; runtime operates **singleplayer + multiagent** locally on **Windows** (zero-overhead Job Objects—no WSL2/AppContainer tax; honest non-sandboxed network posture) and **Linux** (`bubblewrap --unshare-net` + `OverlayFS` + `cgroup v2` atomic process-tree termination, with `go-landlock` defense-in-depth). |
| **Model Providers & Adapters** | Model/provider adapter layer borrowed from **Pi (`packages/ai`) / OpenCode** with **per-model adapted `thinking_effort`**. **Phase-1 MVP**: **DeepSeek Official API**. **Phase 2**: OpenAI (`Chat`/`Responses`), Anthropic (`Messages`), Google Gemini (`generateContent`), OpenRouter, OpenCode, Volcengine (Ark), Kimi, GLM, Hunyuan, and custom-port local **Ollama** (e.g., `http://127.0.0.1:11454/v1`). *Alibaba Cloud / DashScope excluded.* |
| **Project & Instruction Compatibility** | Multi-folder two-tree workspace roots (`meta_workspace_roots`) assuming exclusive workbench operation (no concurrent external IDE edits; startup drift reconciliation), `.gitignore` discovery (distinct from permission), and hierarchical read of **`AGENTS.md`**, **`AGENTS.override.md`**, **`CLAUDE.md`**, and **`GEMINI.md`**. |
| **Git & Benchmark Interop** | Zero lock-in to a custom repo format: import via `import_from_git(repo, commit_ish) -> snap_0` and export cleanly via `export_to_git(snap_k, branch_name)` or standard unified diffs (`model_patch`). |
| **Evaluation Language Templates** | Native toolchains preserved for **TypeScript, Rust, Go, Python 3, and Java**. |
| **External Tools & Future Apps** | Default hardened `git` & everyday dev toolchains (`Boxfile`); typed `allowed_apps` reserved for MCP / desktop / SaaS connectors and tiered reversible computer use (`browser` / `vm`). |

---

## Top-Level `6 + 3` Architecture Map

| Plane | Document | Core Responsibility |
|---|---|---|
| **Operational 1** | [`docs/filesystem.md`](docs/filesystem.md) | Exposed OS **`Filesystem`** surface where all Bash commands are replaced by registered native `fs_*` implementations (`Read`/`Edit`/`StringReplace` external lowering), zero-scripting syntax **without pipelines (`\|`)**, read-only-first default, CAS-first live sync, and race-free `os.Root` path confinement. |
| **Operational 2** | [`docs/workspace.md`](docs/workspace.md) | Two-tree **`Workspace`** directory mapping (`mount_path` $\leftrightarrow$ `host_path`), exclusive workbench live-sync + startup drift reconciliation, `.gitignore` != permission, `AGENTS.md`/`CLAUDE.md`/`GEMINI.md`, `Boxfile` execution boundary, `QuarantineInbox` `curl`, and Surface 1 (`IDE / Read`) logical-line bridge. |
| **Operational 3** | [`docs/context.md`](docs/context.md) | First-class **Context Engineering projection** (6 core ops; all traceability owned by `execution_history`), **`context → session → agent` stack**, `Preset` edit lowering, plain-doc Skills, Pi/OpenCode model adapters, **`/compact` coupled with `Session` management (Session Epoch Rotation)**, vertical subagent delegation, and four session wait states. |
| **Operational 4** | [`docs/execution_history.md`](docs/execution_history.md) | **Generalized `Tape` substrate owning ALL traceability, reconstruction (`eh.reconstruct`), forward-compensating rollback (`eh.rollback_to`), independent copy branching (`eh.fork`), time/snapshot diffing (`eh.diff`), history search (`eh.query`), and replay (`eh.replay`)** via 3 CAS compensation primitives. |
| **Operational 5** | [`docs/workflow.md`](docs/workflow.md) | Single-player recorded multi-step work across sessions and irreversible boundaries: `series` chain, bounded `loop(counter)` oracle retries, and optional `fanout(concu \| race)` over zero-private-state span recovery (Phase 4). |
| **Operational 6** | [`docs/experiment.md`](docs/experiment.md) | Single-player before/after evaluation and approval-gated winner promotion: repeated A/B or small matrix, golden regression sentinel, task-level replay honesty, and unified diff export (Phase 4). |
| **Cross-Cutting 1** | [`docs/concurrency.md`](docs/concurrency.md) | Central 2-tuple HLC total order, fenced auto-expiring TTL leases, typed two-phase `(ReadSet ∪ WriteSet)` OCC validation on canonical OS paths, Scoped Branch Halt watermark + sibling cascade, and single-writer SQLite (WAL). |
| **Cross-Cutting 2** | [`docs/trace.md`](docs/trace.md) | Append-only local OTel `ES` correlation (`trace_span_*`), the **Three-Surface Workbench** (`1. IDE/Read` · `2. Agent/Session` · `3. Workflow/Experiment` + shared bottom time scrubber + secondary `/tree` Global Time Tree), streaming `Hold/Compare/Flag`, three-tier approvals, and **Wuselfaktor + Brilliant** UI craft (**Convenience > Usability > Inclusivity > Aesthetics + Habit Compatibility**, anti-Nord light default). |
| **Cross-Cutting 3** | [`docs/authority.md`](docs/authority.md) | Four-layer resource authority model (no inter-process/IPC address book): immutable `session_grants`, vertical spawn attenuation ($\mathcal{C}_{\text{child}} = \mathcal{C}_{\text{parent}} \sqcap \mathcal{C}_{\text{req}}$, only downward, never upward), single-use `exec_tickets`, Two-Room monotonic taint (`*-property`), OS-keychain Secret broker, and audited destructive-ops gate. |

---

## Delegated Engineering Specifications (`docs/engineering/`)

- [`ROADMAP.md`](ROADMAP.md) — Phased execution roadmap (Phase 0 $\to$ Phase 4), exit gates, and permanent non-goals.
- [`docs/README.md`](docs/README.md) — Full index of top-level `6 + 3` documents and delegated engineering specs.
- [`docs/engineering/schema_and_contracts.md`](docs/engineering/schema_and_contracts.md) — Physical SQLite (WAL) DDL (26 tables, 19 triggers, 10 indexes), `Authorizer` PDP invariants, JSON-RPC 2.0 envelope, and Provider Wire Matrix.
- [`docs/engineering/api_contract.md`](docs/engineering/api_contract.md) — Pinned Gateway RPC method signatures, keyset pagination, SSE notifications, and error codes.
- [`docs/engineering/backend.md`](docs/engineering/backend.md) & [`docs/engineering/frontend.md`](docs/engineering/frontend.md) & [`docs/engineering/ui_design.md`](docs/engineering/ui_design.md) — Backend build rules, frontend component/cache architecture, and pinned Wuselfaktor/Brilliant anti-Nord design tokens.
- [`docs/engineering/style.md`](docs/engineering/style.md) & [`docs/engineering/verification.md`](docs/engineering/verification.md) — Automated lint/fuzz/mutation/CRAP quality gates and TLC-verified protocol models.

---

<details>
<summary><strong>Personal Motivation, Naming & Developer Notes</strong> (click to expand)</summary>

### Naming
Because of recent work building production systems, experimenting with model architectures, and wiring workflows, the constant loop has been `enum -> parallel debug -> assay -> debug -> enum`. Since `assay` is already widely reused, this project is called **ReAssay**.

### Design Thesis
> Text is the boundary of human specification. Today's agent capability is **`Taste + Model + Scaffold`**, where `Scaffold` is the mandatory bridge converting `Context -> Execution`. As human `Taste` is progressively absorbed by alignment and joint model-harness co-training, future agents will increasingly bootstrap their own environments. ReAssay's goal is therefore **not** a rigid monolithic harness or a 1-click runtime plugin ecosystem, but a **minimal, reversible, universal subset of primitives** with stable capability API boundaries.

### Practical Observations From Existing Tools
- **Resource footprint**: Many existing desktop agent apps exceed 1 GB on disk and consume 600+ MB of RAM at startup, making concurrent local runs costly on modest machines.
- **DSH**: The core concerns are breaking changes and the security/extensibility tradeoffs of its plugin architecture. Making extension deliberately hard (via explicit declarative rules rather than 1-click plugins) is a feature, not a flaw—especially for meta-extensions, which carry double doubt around both concurrency complexity and real usefulness.
- **Pi**: Useful as a reference for selected interaction API semantics (`sdk`/`rpc`/`ai`), not as a mutable in-process plugin runtime to copy wholesale.
- **Codex**: Observed file-path flickering in practice (synthetic sandbox paths jumping back and forth—likely from two competing interface implementations—alongside occasional GUI generation glitches).
- **Claude Code**: Not reliably usable in practice due to cross-region account-access/ban risks.
- **Future domain-language plans (not current ReAssay direction)**: consider **clang + C**, **C#**, **Swift**, and other domain languages in future plans; not guidance for current ReAssay.

</details>
