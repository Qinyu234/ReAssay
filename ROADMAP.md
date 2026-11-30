# ReAssay Roadmap

> **Guiding Thesis & Engineering Discipline**
> 1. **Text Is the Human Boundary (`Taste + Model + Scaffold`)**: Under the current paradigm, `Scaffold` is the mandatory bridge translating `Context -> Execution`. Because human `Taste` is steadily absorbed by alignment and joint model-harness co-training, ReAssay's north star is **not** a rigid monolithic harness—it is a **minimal, reversible, universal subset of primitives** from which future self-bootstrapping models can assemble their own familiar environment.
> 2. **Prove Before Coding, Use Before Abstracting**: Every phase has a hard **Exit Gate**. Open layers (`Workflow` FSM signal extraction, `Experiment`, Cloud workers, destructive ops) wait for empirical Phase 1–3 trace evidence.
> 3. **Fast Compile Feedback First, Rewrite Later**: Contracts stay language-agnostic (PostgreSQL Schema + JSON-RPC + OTel `ES`), with **Go** as the reference backend implementation language (fast compile feedback and mature systems/networking ecosystem) and **TypeScript** for the Web SPA frontend; Rust is reserved strictly for targeted hot-path rewrites if ever needed after contracts freeze.

---

## Phase 0 — Specification Closure & Formal Verification *(Current)*

**Objective**: Lock the mathematical invariants, database security boundary, and wire contracts before writing production runtime code.

- **Deliverables**:
  - [x] Converged flat specification (`6 domain + 3 cross-cutting + schema_and_contracts + verification`) with strict **`File` vs. `Workspace` (`Filesystem`)** ISA separation, `Preset`-level edit adaptation, zero-merge vertical subagents, and unified **`Snapshot + OTel ES`** traceback.
  - [x] Pre-code TLA+ formal specifications ([`spec/Spec_Authority.tla`](spec/Spec_Authority.tla), [`spec/Spec_Storage.tla`](spec/Spec_Storage.tla), [`spec/Spec_Concurrency.tla`](spec/Spec_Concurrency.tla), [`spec/Spec_SingleWriterTape.tla`](spec/Spec_SingleWriterTape.tla)).
  - [ ] Run **TLC model checking** on all 4 `.cfg` specifications in a Java/TLC environment and archive verification logs.
  - [ ] Materialize executable PostgreSQL DDL + trigger migration scripts from [`docs/schema_and_contracts.md`](docs/schema_and_contracts.md) and run negative security tests against local PostgreSQL.
  - [ ] Confirm Phase-1 runtime stack (current reference: **Go** backend + **TypeScript** Web SPA frontend, decoupled via PostgreSQL DDL and JSON-RPC contracts).
- **Hard Exit Gate**:
  - TLC reports **0 invariant violations** across all 4 specs.
  - PostgreSQL penetration checks reject: privilege escalation under `role_runner`, direct `blob_sha256` CAS oracle probes, tainted `Preset` network switches, Lost Updates, and Write Skew.

---

## Phase 1 — Headless Vertical Kernel MVP *(CLI + PostgreSQL + DeepSeek Official API)*

**Objective**: Prove the complete reversible execution loop on real repositories with **minimal provider scope** before expanding providers or building UI chrome.

- **Deliverables**:
  - **`File` + `Workspace` (`Filesystem`) Engine**:
    - Write-once immutable `zstd` level 3 `file.blobs` + pure `File` ISA (`file.read`, `file.grep`, `file.diff`, `file.splice`);
    - `Workspace` `Filesystem` namespace ISA (`fs.resolve`, `fs.ls`, `fs.bind`, `fs.rm`/`fs.rm_restore`, `fs.mv`, `fs.mkdir`/`fs.rmdir`, `fs.checkout_copy`);
    - Effect-typed POSIX Bash lowering + `git` boundary import/export.
  - **Universal `Authority` Gate (PDP + PEP)**:
    - Turn-scoped `principal_token` issuance & immediate revocation;
    - PostgreSQL `RLS`, `wp_scopes` (`path_prefixes`), Two-Room `tainted_private` enforcement, and Use-Only `Secret` broker.
  - **Pure `Tape` (6 Primitives) + Minimal MVP Provider**:
    - **Phase-1 Baseline**: **DeepSeek Official API** only (OpenAI-compatible wire with configurable `base_url` / port architecture already in place);
    - `/compact`, explicit `(provider * model * thinking_effort)` record structure (`canonical_blocks` vs. `provider_opaque_blocks`), initial `Preset` edit lowering to `file.splice + fs.bind`, and plain-document Skills (`AGENTS.md` / `SKILL.md` / `skills/*.md`).
  - **Unified `Snapshot + OTel ES` Emission**:
    - Persist `trace.spans` and `trace.span_events` natively and export OTLP spans directly to **Langfuse**.
- **Hard Exit Gate**:
  - Execute 5+ real small-repo coding tasks end-to-end via CLI on DeepSeek Official API with `/compact`, exact rewind to any `(snap_id, tape_seq)`, zero silent edit corruption, and complete waterfalls in Langfuse.
- **Explicit Non-Goals**: No Web UI, no multi-provider preset matrix yet, no multi-agent orchestration, no `Workflow` FSM engine, no `Experiment` scorer.

---

## Phase 2 — Provider Expansion, Local `Boxfile` Toolchains & Zero-Merge Vertical Subagents

**Objective**: Make the headless kernel capable of autonomous multi-provider, real-project engineering locally—including modest-RAM Windows hosts without WSL2 or AppContainer overhead.

- **Deliverables**:
  - **Extended Model Providers & `Preset` Edit Adapters**:
    - Complete the 3 wire protocol adapters (**OpenAI-family**, **Anthropic Messages**, **Google Gemini**) + configurable custom ports (e.g., local **Ollama** `127.0.0.1:11454`);
    - Provider presets: **OpenRouter**, **OpenCode**, **Volcengine (火山引擎 / Ark)**, OpenAI, Anthropic, Google Gemini, Kimi, GLM, Hunyuan *(Alibaba Cloud / DashScope explicitly excluded)*;
    - Model-native `Preset` edit adapters (Claude `verbatim_replace`, Codex `apply_patch_v1`, domestic harness adapters) with lossless mid-session `(provider * model * thinking_effort)` switching.
  - **Local `Boxfile` (`reassay.box.toml`) Runtime**:
    - Incremental `mtime`-preserving local staging mirrors (`scratch_caches` excluded from snapshots);
    - **Windows**: zero-overhead **Job Objects** (`KILL_ON_JOB_CLOSE` + RAM ceiling); **Linux**: `bubblewrap` + `OverlayFS` (`metacopy=off,redirect_dir=off`, `--unshare-net`);
    - Non-blocking read-only probes (`cargo test`, `pytest`, `tsc --noEmit`, `go test`) with `YieldedTool` async detach and `stale_verification` tagging;
    - Local `pkg_registry` `GET`/`HEAD`-only proxy (`--ignore-scripts`), read-only `git` inspection + `HumanGate` boundary ops, and quarantined `curl` proxy (`QuarantineInbox`).
  - **Strictly Vertical Subagents (Zero-Merge, Two Modes Only)**:
    - Parent-configured attenuated grants (`path_prefixes`, `max_depth - 1`) + mandatory `task_contract_json` (task spec + verifiable acceptance criteria);
    - **Mode A (`Isolated Partition`)**: parallel `RO` exploration or statically disjoint `path_prefixes` write partitions;
    - **Mode B (`Central-Acceptance Competition`)**: $N$ isolated `checkout_copy` branches + atomic single-winner `fs.adopt_winner_snap`.
- **Hard Exit Gate**:
  - Warm incremental `cargo check` / `tsc` / `pytest` runs complete without full rebuilds; zero zombie processes remain on Windows cancel/halt; mid-session switching across DeepSeek / OpenRouter / Volcengine / Anthropic / Gemini / local Ollama works cleanly; Mode A and Mode B subagents execute with zero cross-branch write collisions.

---

## Phase 3 — Human-Owned Nord Web SPA (Daily-Driver Workbench)

**Objective**: Deliver the calm, keyboard-driven three-page Web UI over the verified Gateway & `Snapshot + OTel ES` interface.

> **UI Delivery Rule**: Do **not** delegate UI design, visual alignment, or interaction polish to downstream LLM coding models (alignment consistently degrades in practice even with complete specs). Layout, Nord visual calibration, and interaction ergonomics are **human-owned**; models only wire typed data/state hooks underneath locked MIT primitives.

- **Deliverables**:
  - **Shared Nord SPA Shell**: Nord Dark primary + Nord Light toggle, `dockview` panes, `cmdk` palette, `@radix-ui/primitives`, `@vscode/codicons` (no Tauri/GPUI lock-in).
  - **Page 1 (`Workspace`)**:
    - Left rail: `@pierre/trees` (`Filesystem` ISA);
    - Center canvas: **CodeMirror 6** Reader-First (`Source <-> Rendered` logical/visual line bridge, CJK-safe edits $\to$ `file.splice + fs.bind`) + `@pierre/diffs` snapshot diff view + collapsible Bash drawer;
    - Right inspector: logical-line Comments & References + Workspace snapshot scrubber.
  - **Page 2 (`Session`)**:
    - Outer Linear-style `BlockingGate` triage (`BlockedHuman -> Halted -> YieldedTool -> Ready`) + collapsible vertical subagent tree (`@tanstack/react-virtual`);
    - Inner Nord Dark chat stream with `/compact`, taint-guarded `Preset` switcher, `(provider * model * thinking_effort)` selector, competition winner picker, and decoupled Time-Travel dialog.
  - **Page 3 (`Workflow / Trace`)**:
    - Read-only `@xyflow/react` + `d3-dag` (`sugiyama`, `nodesDraggable={false}`) span graph + `@tanstack/react-table` run table + 1-click **Langfuse** deep links.
- **Hard Exit Gate**:
  - Self-hosting milestone: use ReAssay daily to read, edit, verify, inspect Langfuse traces, and backtrack branches on real projects without falling back to external harnesses.

---

## Phase 4 — Agent-Accommodating FSM, Empirical `Experiment` & Post-Proof Scaling *(Trace-Driven)*

Every item below is gated on real Phase 1–3 trace evidence and/or completed formal proofs:

1. **`Workflow` Control & Dynamic View ([`docs/workflow.md`](docs/workflow.md))**:
   - Build the **Agent-Accommodating FSM** controller for passive "kick-to-move" trajectories, focusing directly on the core bottleneck: **`Signal / Index Extraction`** (condensing raw diagnostics into clean transition signals and `(snap_hash, diag_hash)` cycle indices);
   - Explore a **Dynamic Entity + Communication View** on Page 3 (live entities + messages/receipts over OTel `ES`) rather than forcing FSMs into unreadable static flowcharts; evaluate ECS world patterns for batch pipelines if needed.
2. **`Experiment` Engine ([`docs/experiment.md`](docs/experiment.md))**:
   - Paired multi-trial runner over pinned `base_snap_id` inputs reporting `pass@k`, `pass^k`, McNemar significance, token/latency/halt distributions;
   - Domain-agnostic read-only `Grader` isolation;
   - Controlled ablations benchmarking `Preset` edit adapters across models and future self-bootstrapped environments.
3. **Gated Destructive Operations ([`docs/authority.md`](docs/authority.md))**:
   - Unlock explicit registration of irreversible actions (remote `git push`, deployment webhooks, permanent purge) under mandatory `BlockedHuman` interlocks **only after** TLC proofs + Phase 1–3 runtime auditing confirm zero authority/taint leaks.
4. **Targeted Infrastructure Scaling (Only When Bottlenecks Prove Necessary)**:
   - **Cloud Remote Execution (`Cloud-is-All-Exec`)**: Remote Linux `OverlayFS` workers hydrated via CAS deltas (re-introducing distributed time barriers `T_delivery_exp < T_commit_wait < T_watchdog_max` + `Hiccup Meter` if multi-node jitter arises);
   - **Targeted Rust Hot-Path Rewrite**: Only for frozen, profiled bottlenecks (CAS storage, diff, RE2, Bash lowering) once contracts stop changing;
   - **Multi-Stage `zstd` Cold-Tier Archival**: Only if local `file.blobs` footprint empirically warrants background tiering.

---

## Permanent Non-Goals (Scope Guardrails)

- **No Unconstrained Runtime Plugin Systems**: Never introduce `dsh`/Cordis middleware chains or mutable in-process `pi`-style runtime extensions.
- **No Heavy Local Windows Virtualization**: Never require WSL2, Hyper-V VMs, or high-overhead AppContainer sandboxes on local Windows machines.
- **No Automated Multi-Branch Code Merging or Horizontal Peer Chat Meshes**: Stick to zero-merge Mode A (`Isolated Partition`) and Mode B (`Central-Acceptance Competition`).
- **No Model-Delegated UI Aesthetic Polish**: Keep visual layout and Nord interaction craft human-owned.
- **No Observability Clone**: Never rebuild Langfuse's span waterfall inside ReAssay—emit standard OpenTelemetry `ES` and deep-link.
- **No Fake AST-Rewrite Sandboxes or Complex Skill Runtimes**: Keep Skills as plain Markdown documents and enforce isolation through honest OS/DB boundaries.
