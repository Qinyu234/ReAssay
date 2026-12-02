# ReAssay

**ReAssay** is a local-first, reversible state-machine substrate for daily autonomous coding, strictly vertical subagent engineering, and reproducible agent evaluation. It explores the smallest useful set of primitives bridging model `context` (projection) to controlled execution—with explicit `forward`/`backward` snapshot history (`execution_history`), structured `trace` views, and stable language-agnostic contracts.

> **Current Status (Phase 0 — Architecture & Contracts)**: This repository currently holds the reconciled specification (9 concept documents + SQLite DDL & wire contracts + curated research references). Production runtime code has not started yet.

---

## Compatibility, Ecosystem & Usage Posture

| Dimension | Current Specification & Planned Compatibility |
|---|---|
| **Topology & Platforms** | API boundaries target **multiagent + multiuser**; runtime operates **singleplayer + multiagent** locally on **Windows** (zero-overhead Job Objects—no WSL2/AppContainer tax; honest non-sandboxed network posture) and **Linux** (`bubblewrap` + `OverlayFS` `--unshare-net`). Dockerized environments remain **uncertain / open**. |
| **Model Providers & Adapters** | Model/provider adapter layer borrowed from **Pi (`packages/ai`) / OpenCode** with **per-model adapted `thinking_effort`**. **Phase-1 MVP**: **DeepSeek Official API**. **Phase 2**: OpenAI (`Chat`/`Responses`), Anthropic (`Messages`), Google Gemini (`generateContent`), OpenRouter, OpenCode, Volcengine (Ark), Kimi, GLM, Hunyuan, and custom-port local **Ollama** (e.g., `http://127.0.0.1:11454/v1`). *Alibaba Cloud / DashScope excluded.* |
| **Project & Instruction Compatibility** | Multi-folder IDE-style workspace roots (`meta_workspace_roots`) with `.gitignore` discovery (distinct from permission) and hierarchical read of **`AGENTS.md`**, **`AGENTS.override.md`**, **`CLAUDE.md`**, and **`GEMINI.md`** without translating formats or importing private user-level memory. |
| **Git & Benchmark Interop** | Zero lock-in to a custom repo format: import via `import_from_git(repo, commit_ish) -> snap_0` and export cleanly via `export_to_git(snap_k, branch_name)` or standard unified diffs (`model_patch`). |
| **Evaluation Language Templates** | Native toolchains preserved for **TypeScript, Rust, Go, Python 3, and Java**. |
| **External Tools & Future Apps** | Default `git` & everyday dev toolchains; Local `Boxfile`; Dockerized environments & browser integration remain **uncertain / open**; typed `allowed_apps` reserved for future MCP / desktop / SaaS connectors. |

---

## Architecture Map (9 Concept Documents + Contracts & Verification)

| Category | Document | Core Responsibility |
|---|---|---|
| **Concept 1** | [`docs/filesystem.md`](docs/filesystem.md) | Exposed OS **`Filesystem`** surface where **all Bash commands are replaced by registered `fs_*` implementations** (`fs_grep`, `fs_sed_r`, `fs_sed`, `fs_cat`, `fs_ls`, ...), declarative zero-scripting subset, per-operator rewriting + local authority/feasibility, read-only-first default, and open value-only pipeline (`\|`) tradeoff. |
| **Concept 2** | [`docs/workspace.md`](docs/workspace.md) | IDE-style lightweight multi-project **`Workspace`** directory tree mapped onto the **OS directory tree** (`fs_1`/`fs_2` may be same, different, or nested; openable multiple times; `live` sync default + manual fork tentative; external edits isolated & lightly diffed on restart), default `git` + dev tools (Docker/browser uncertain/open), `.gitignore` != permission, `AGENTS.md`/`CLAUDE.md`/`GEMINI.md`, Local `Boxfile`, and Page 1 UI. |
| **Concept 3** | [`docs/context.md`](docs/context.md) | First-class **Context Engineering projection** (`create`, `send`—auto-dedup TBD, `append`, `archive`, `read`, `grep`; all traceability/rewind owned by `execution_history`), `Preset` edit adaptation (`fs_sed`/`fs_tee`), plain-doc Skills, **Pi (`packages/ai`) / OpenCode borrowed model adapter layer** + **per-model adapted `thinking_effort`**, full-automation `/compact` goal, Page 2 `Session` (`mental_flow`) with plain wait states (`Ready`/`WaitingTool`/`WaitingHuman`/`Stopped`), and semantic subagent delegation. |
| **Concept 4** | [`docs/execution_history.md`](docs/execution_history.md) | **Generalized `Tape` substrate owning ALL traceability, rollback, fork, diff, and replay** (including `context` projections): CAS/SQLite-first batched `forward`/`backward` recording, snapshot management, independent copy `eh.fork`, direct `eh.rollback_to`, time-based `eh.diff`, `eh.query`, `eh.replay` (`state_scrub` vs. isolated `reexec`), and decoupled Time-Travel. |
| **Concept 5** | [`docs/workflow.md`](docs/workflow.md) | *(Placeholder — intentionally undesigned)* Needs real usage cases to feed back requirements; rough notes only (n8n/Langfuse as design references). |
| **Concept 6** | [`docs/experiment.md`](docs/experiment.md) | *(Placeholder — intentionally undesigned)* Needs real evaluation cases to feed back requirements; rough notes only (benchmark import/export, 5 native language templates, Langfuse/n8n as design references). |
| **Concept 7** | [`docs/concurrency.md`](docs/concurrency.md) | Central 2-tuple HLC actual order vs. dependency order, OS thread RW locks + permission boundaries & fenced auto-expiring TTL leases, typed two-phase `(ReadSet ∪ WriteSet)` validation on OS paths, Reversible-first vs. History-adjusting (opt-in UB tradeoff), zero-merge semantic delegation, probes, leases, and single-writer SQLite (WAL). |
| **Concept 8** | [`docs/trace.md`](docs/trace.md) | **UI view design** (`Workspace` file-change & rendered views, `Session`/`context` model first-person view, complex **Global Time Tree**) backed by strictly append-only local OTel `ES` tables (`trace_span_*`; Langfuse/n8n as design references). |
| **Concept 9** | [`docs/authority.md`](docs/authority.md) | *(Open / AI-drafted, under hands-on iteration)* Universal compiled-effect gate, Host Gateway `Authorizer`, Anti-CAS-Oracle rule, turn-scoped `principal_token` + `exec_tickets`, immutable vertical grant attenuation, Two-Room Taint + `*-property`, typed `allowed_endpoints` & `allowed_apps`, OS-keychain `Secret` broker, and audited destructive ops gate. |
| **Contracts** | [`docs/schema_and_contracts.md`](docs/schema_and_contracts.md) | Language-agnostic single-writer SQLite (WAL) DDL (26 tables, 19 triggers, 10 indexes), Host Gateway `Authorizer` invariants, loopback-hardened JSON-RPC 2.0 envelope, append-only OTel `ES` tables, and provider adapter wire matrix. |
| **Verification** | [`docs/verification.md`](docs/verification.md) | Empirical verification posture (TLA+ retired as a required gate; `spec/` retained as historical reference) and primary-source systems literature. |

---

## Repository Navigation

- [`ROADMAP.md`](ROADMAP.md) — Phased execution roadmap (Phase 0 $\to$ Phase 4), open design checks, hard exit gates, and permanent non-goals.
- [`docs/README.md`](docs/README.md) — Documentation navigation index (9 concepts + contracts + engineering working papers).
- [`docs/engineering/reference/README.md`](docs/engineering/reference/README.md) — Curated 7-vendor model-visible tool comparison, capability inventory, Bash/SQL instruction catalog, and Pi API references.
- [`spec/README.md`](spec/README.md) — Historical pre-code TLA+ exploratory sketches (**retired as a required verification gate**).

---

<details>
<summary><strong>Design & Architectural Highlights</strong> (click to expand)</summary>

1. **OS Directory Tree vs. IDE-Style `Workspace` Directory Tree, Replaced Bash `fs_*` Operators & Single-Writer SQLite (WAL)**:
   - **`Filesystem`** is the OS directory tree; **every Bash command in ReAssay's registered grammar is replaced by ReAssay's own Bash-native `fs_*` implementation** (`fs_cat`, `fs_ls`, `fs_stat`, `fs_grep`, `fs_sed_r`, `fs_sed`, `fs_tee`, `fs_mv`, `fs_rm`, `fs_mkdir`/`fs_rmdir`, ...), never shelling out to raw OS GNU binaries.
   - **`Workspace`** is an IDE-style lightweight directory-tree view mapping selected OS directories (`project_name/fs_1`, `project_name/fs_2`, `project_2/fs_1`, ...). Different `fs_*` mounts may point to the same, different, or nested OS directories, and workspaces can be opened multiple times just like an IDE. Modifications are live-synced by default (CAS/SQLite-first, then atomic host materialization); external edits are isolated during active runs and lightly compared against snapshots on restart; forking to an isolated copy (`eh.fork`) is an explicit manual choice *(tentative)*.
   - Behind the scenes, `execution_history` stores immutable on-disk CAS blobs (`file_blobs`, `zstd` deferred) and Merkle directory trees (`file_trees`) inside **embedded single-writer SQLite (WAL)** (PostgreSQL remains optional for Phase-4 multiuser).
2. **Declarative Zero-Scripting Subset, Per-Operator Rewriting & Read-Only-First Default**:
   - Reuses a battle-tested existing shell parser library (no hand-written parser) strictly as an allowlist AST filter over a declarative, zero-scripting subset.
   - **Pure read-only posture comes first (`WriteSet = ∅`); all mutating capabilities are disabled by default** until explicitly opted in.
   - Each operator performs its own internal pattern-matching/template rewriting and local authority + feasibility checks, keeping value-only read-only pipelines (`|`) as an open candidate.
3. **`context` as Projection, `execution_history` as Sole Traceability Substrate, and `trace` as UI Views**:
   - **`context`** is fundamentally a **projection** (model-facing view for inference: slicing, compaction, `Preset` edit adaptation lowering to `fs_sed`/`fs_tee`, plain-doc Skills, Pi/OpenCode-borrowed multi-paradigm model adapters, per-model `thinking_effort`, full-automation `/compact` target, and plain session `wait_state`). **All traceability, rollback, fork, and replay capabilities belong strictly to `execution_history` (`eh.*`)**.
   - **`execution_history`** hooks automatically into all registered instructions and guard zones—recording batched `forward`/`backward` transitions and providing snapshot reconstruction, independent copy `eh.fork`, direct `eh.rollback_to`, time-based `eh.diff`, `eh.query`, and `eh.replay`.
   - **`trace`** is the **UI view design** (`Workspace` file-change & rendered views, `Session`/`context` model first-person view, complex **Global Time Tree**) backed by append-only local OTel `ES` tables. Beyond safety, reversibility and `trace` are critical for serious experimentation (expensive runs, scarce test cases, rapid model rotation, scarce future open-weight models, unpredictable closed API shutdowns). *(Langfuse and n8n serve strictly as design references—not runtime dependencies; `workflow` and `experiment` remain intentionally undesigned placeholders pending real cases.)*
4. **Locking, Causal Adjustments (`Concurrency`) & Open/AI-Drafted `Authority`**:
   - **`concurrency`**: Central 2-tuple HLC `(hlc_wall_ms, hlc_counter)` orders actual committed events. OS/runtime thread RW locks protect short in-process sections; multi-agent layer forbids permanent unbounded blocking locks while allowing permission/scope boundaries plus short fenced auto-expiring TTL leases. Two user-selected modes: **Reversible-first (default)** and **History-adjusting (manual opt-in, explicit UB disclosure)**—plus zero-merge semantic subagent delegation (no Mode A/B taxonomy).
   - **`authority` *(Unsettled / Open Design Area)***: Permission modeling is an acknowledged knowledge gap of the author—currently **entirely AI-drafted** and iteratively revised through real usage (Host Gateway `Authorizer` PDP/PEP, turn-scoped `principal_token` + `exec_tickets`, immutable vertical grants, Two-Room taint + `*-property`, typed `allowed_endpoints` & `allowed_apps`, OS-keychain Secret broker).
5. **Lightweight Web SPA Workbench (Nord as One Chosen Theme; Human-Owned UI Discipline)**:
   - Pure Web SPA across three screens over locked MIT primitives (`CodeMirror 6`, `@pierre/diffs`, `@pierre/trees`, `dockview`, `@tanstack/react-virtual`, `@xyflow/react` + `d3-dag`, `cmdk`), currently using **Nord Dark / Light** as one concrete theme. Visual layout and craft remain human-owned.

</details>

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
- **Side personal interest (`clice`)**: [`clice`](https://github.com/clice-io/clice) (a modern Clang-based C/C++ LSP) is purely a recent personal interest—not an established ReAssay direction or guidance (the C++ ecosystem remains messy, though C ABI interop still matters for performance paths).

</details>
