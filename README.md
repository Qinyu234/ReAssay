# ReAssay

## naming
因为最近写生产系统，实验模型架构，搭建工作流。唯一的感受是我在不断enum enum with parallelled debug, 然后assay debug emum 
但是搜了一下assay被复用了n次，于是叫做reasssay。

**ReAssay** is a local-first reversible state-machine substrate for autonomous coding and hierarchical subagent engineering.

Instead of building an all-encompassing "AI OS" or adopting unconstrained runtime plugin architectures (such as `dsh`/Cordis middleware chains or `pi` in-process mutable TypeScript extensions, which lack behavioral promises and corrupt state isolation), ReAssay enforces determinism through clean modular separation:

1. **Models as Stateless Enumerators**: Models are memoryless next-step policies over linear prefixes. When read-set conflicts, tardy omissions, or toolchain faults occur, ReAssay executes **full-line halt + clean snapshot restore**.
2. **Curated Bash Base ISA + Declarative `Boxfile` Exemptions**: Direct model file operations use reversible Bash instructions (`cat`, `ls`, `grep`, `diff`, `sed`, `rm`, `mv`, `mkdir`, `rmdir`) exposed as MCP-compatible JSON tool definitions, while real-world compilers, test suites, package managers, and `git` run locally through a Dockerfile-style **`Boxfile`** exemption manifest.
3. **Three Orthogonal Cross-Cutting Systems (`Authority / Concurrency / Backtracking`)**: Universal instruction-level permission checks (`principal_token` $\to$ PostgreSQL `ROLE`/`RLS` attenuation lattice), two-phase `ReadSet/WriteSet` concurrency + three-tier time barriers, and Copy-on-Branch backtracking are decoupled cleanly from domain modules (`Filesystem` and `Tape`).
4. **Local-Only Phase-1 Execution & Eye-Friendly Nord UI**: Execution runs strictly on the local host without WSL2 or cloud worker complexity (accepting slower bounded concurrency), presented across three **Nord Dark** (optional **Nord Light**) screens with strict tree-structured **vertical subagents**.

---

## Modular Architecture Overview

| Layer | Module | Core Responsibility |
|---|---|---|
| **Backend** | `Filesystem` & `Boxfile` | Partitioned snapshot storage with 5-stage `zstd` (`hot -> day/week/month/year`) lifecycle; Bash base ISA + combinators; local 5-language `reassay_shim`; local `Boxfile` exemptions (`git`, compilers, registry-proxied pkg managers) & Two-Room quarantined `curl`. |
| **Backend** | `Tape` & `Preset` | Pure autoregressive `Message[]` stream bound to immutable `Preset` (`system + tool_defs`) via 6 minimal primitives (`create / append / send / archive / read / grep`). Zero permission logic mixed inside `Tape`. |
| **Frontend** | **Page 1 (`Workplace`)** | Nord Reader-First workbench (`Source <-> Rendered` over Logical vs. Visual lines), human cursor/delete/copy-paste lowered to `sed`/`rm`, comments/references, and snapshot scrubber. |
| **Frontend** | **Page 2 (`Session`)** | Linear-style blocking triage + strict **vertical subagent tree** $\to$ inner chat stream supporting **`/compact`**, **`Preset` switching**, and **`(provider * model * thinking_effort)` switching**. |
| **Frontend** | **Page 3 (`Workgraph / Trace`)** | Read-only n8n-style execution trace graph (`nodesDraggable={false}`) + **Langfuse** OTLP trace handoff (`Workflow` & `Experiment` analytics tracked as open design explorations). |
| **Cross-Cutting** | `Authority` | Universal instruction permission gate via deterministic `principal_token` $\to$ PostgreSQL `ROLE`/`RLS`/`SECURITY DEFINER` lattice, Default-Offline Two-Room taint guard, Use-Only `Secret` broker (destructive op registration gated until post-proof). |
| **Cross-Cutting** | `Concurrency` | Local bounded execution, two-phase short SQL transactions (`ReadSet/WriteSet` SSI check), HLC + $T_{\text{delivery\_exp}} < T_{\text{commit\_wait}} < T_{\text{watchdog\_max}}$ + Hiccup Meter, `FOR SHARE`/`SKIP LOCKED`, `YieldedTool` detach. |
| **Cross-Cutting** | `Backtracking` | Append-only Copy-on-Branch law: `Filesystem` `forward/backward` inverse ledger + snapshots, `Tape` lightweight `forward/backward` prefix transcription, and decoupled per-page rewind. |

---

## Repository Navigation

- [`docs/README.md`](docs/README.md) — Modular specification index (`backend/`, `frontend/`, `systems/`, `open/`).
- [`spec/README.md`](spec/README.md) — Pre-implementation TLA+ formal specifications (`Spec_Storage`, `Spec_TimeGate`, `Spec_SingleWriterTape`).
- [`shim/README.md`](shim/README.md) — Zero-dependency standard-library `reassay_shim` modules (`Rust`, `Python 3`, `Java`, `TypeScript`, `Go`).
