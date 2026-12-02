# ReAssay Roadmap

> **Guiding Thesis & Engineering Discipline**
> 1. **Text Is the Human Boundary (`Taste + Model + Scaffold`)**: Under the current paradigm, `Scaffold` is the mandatory bridge translating `Context -> Execution`. Because human `Taste` is steadily absorbed by alignment and joint model-harness co-training, ReAssay's north star is **not** a rigid monolithic harness—it is a **minimal, reversible, universal subset of primitives** with stable capability APIs from which future self-bootstrapping models can assemble their own familiar environment.
> 2. **Verify Empirically & Measure Before Abstracting**: Every phase has a hard **Exit Gate** backed by executable negative security tests, deterministic replay tests, and real task benchmarks. **TLA+ / TLC is retired as a required engineering gate**: formal proof modeling carries substantial maintenance cost and cannot eliminate external/remote undefined behavior in complex execution (`spec/*.tla` files remain only as historical exploratory references). Open layers (`workflow` FSM signal extraction, `experiment` scorers, Cloud workers, destructive ops) wait for empirical Phase 1–3 evidence.
> 3. **Lean Local Footprint & Fast Compile Feedback First**: Contracts stay language-agnostic (Embedded Single-Writer SQLite WAL Schema + JSON-RPC + OTel `ES`), with **Go** as the reference backend implementation language (reusing battle-tested libraries such as `mvdan.cc/sh/v3/syntax` instead of hand-writing a shell parser) and **TypeScript** for the Web SPA frontend; Rust is reserved strictly for targeted hot-path rewrites if ever needed after contracts freeze.

---

## Established Context & Topology

- **API vs. Runtime Topology**: Capability APIs target **multiagent + multiuser** boundaries; current execution operates as **singleplayer + multiagent** on one local host.
- **Primary Local Storage Posture**: Embedded **single-writer SQLite (WAL)** + on-disk `zstd` level 3 CAS blobs + content-addressed Merkle `file_trees`. Occasional brief write serialization is acceptable for local agent turns and avoids multi-hundred-MB database daemon overhead (PostgreSQL remains an optional Phase-4 multiuser server backend).
- **Phase-1 Evaluation Templates**: Agent-oriented project templates already exist for **TypeScript, Rust, Go, Python 3, and Java**, each keeping its own native toolchain and upstream/downstream suites rather than forcing one uniform project layout. *([`clice`](https://github.com/clice-io/clice), a modern Clang-based C/C++ LSP, remains only an optional evaluation candidate, not a commitment—the C++ ecosystem is largely broken, though C ABI remains essential for high-performance paths.)*
- **Open Architectural Checks**: Finalize exact flag allowlists per utility (`rg`, `find`, `cp -r`, `rm -r`), evaluate how pipelines (`|`) as ephemeral intermediate values vs. interpreter pattern-matching + declarative templates should be bounded ([`docs/filesystem.md`](docs/filesystem.md), [`docs/reference/instruction_catalog.md`](docs/reference/instruction_catalog.md)), confirm external app connector schemas (`meta_app_connectors`), and align benchmark import/export adapters with common external suites ([`docs/experiment.md`](docs/experiment.md)).

---

## Phase 0 — Specification Closure & Contract Hardening *(Current)*

**Objective**: Lock the nine concept boundaries, declarative zero-scripting grammar/operator basis, single-writer SQLite schema, Host Gateway `Authorizer` security boundary, and wire contracts before writing production runtime code.

- **Deliverables**:
  - [x] Reconciled **9-concept architecture + 2 contracts/verification docs** combining strict **`File` vs. `Filesystem` (`Workspace`)** ISA separation, on-disk CAS + Merkle `file_trees`, single-writer SQLite (WAL), Context-Engineering-first **`context`**, generalized **`execution_history`** (renamed `Tape`) with 3-primitive CAS compensation, strictly append-only **`trace`** (OTel `ES`), zero-merge vertical subagents, permission-only agent locks + lock-free multi-agent concurrency, typed external exemptions (`allowed_endpoints` + `allowed_apps`), and no hand-written shell parser.
  - [x] Curated 7-vendor tool & capability research baseline + declarative grammar / reversible vs. irreversible operator classification ([`docs/reference/`](docs/reference/README.md)).
  - [x] Archive pre-code TLA+ exploratory specs ([`spec/README.md`](spec/README.md)) as historical reference only (**retired as a required verification gate**) and remove legacy Phase-0 prototype code stubs (`shim/`).
  - [ ] Materialize executable SQLite DDL + append-only triggers from [`docs/schema_and_contracts.md`](docs/schema_and_contracts.md) alongside Go Host Gateway `Authorizer` negative security tests.
  - [ ] Confirm Phase-1 runtime stack (current reference: **Go** backend + **TypeScript** Web SPA frontend, decoupled via SQLite schema and JSON-RPC contracts).
- **Hard Exit Gate**:
  - Executable security penetration and concurrency tests reject: `Run Plane` writes to `meta_*`, direct `blob_sha256` CAS oracle probes, tainted raw `net_domains` / `public_only` endpoint/app switches, No-Write-Down (`*-property`) violations, concurrent duplicate `context.send` billing, Lost Updates, and Write Skew.

---

## Phase 1 — Headless Vertical Kernel MVP *(CLI + Single-Writer SQLite + DeepSeek Official API)*

**Objective**: Prove the complete reversible `context -> compiled execution -> execution_history -> trace` loop on real repositories with **minimal local footprint and single-vendor provider scope** before expanding providers, external apps, or UI chrome.

- **Deliverables**:
  - **`File` + `Filesystem` (`Workspace`) Engine**:
    - Write-once immutable on-disk `zstd` level 3 CAS `file_blobs` + pure `File` ISA (`file.read`, `file.splice` + `file.line_replace`, `file.grep`, `file.diff`);
    - `Filesystem` Merkle tree ISA (`file_trees`, `fs.resolve`, `fs.ls`, `fs.tree_diff_refs`, `fs.bind`, `fs.rm`, `fs.mv`, `fs.mkdir`, `fs.rmdir`);
    - Declarative zero-scripting Linux Bash-like allowlist filter (via existing parser library, e.g., `mvdan.cc/sh/v3/syntax`) with **read-only-first default (mutations disabled by default)**, **per-operator internal pattern/template rewriting + local authority/feasibility checks** over step-by-step CoW snapshots, `.gitignore` discovery scope, `AGENTS.md`/`CLAUDE.md`/`GEMINI.md` instruction discovery, and `git` boundary import/export.
  - **`execution_history` (Generalized `Tape`) + Central 2-Tuple HLC**:
    - Explicit `forward_ops` and minimal 3-primitive CAS `compensation_ops` (`comp.rebind_path`, `comp.set_dir`, `comp.set_branch_head`) + `eh.fork` / `eh.adopt_winner` + `domain_compensations`;
    - Reversible-first concurrency mode with typed `ReadSet` predicates (`ContentRead`, `DirListing`, `GlobMatch`) and bounded timeout waits before irreversible operations; manual opt-in History-adjusting views isolated in `derived_views`.
  - **Universal `Authority` Gate (Host Gateway `Authorizer` PDP + PEP)**:
    - Compiled-effect authorization, turn-scoped `principal_token` + single-use `exec_tickets` issuance & immediate revocation;
    - Segment-safe `wp_scopes` (`path_prefixes`), Two-Room `tainted_private` + No-Write-Down (`*-property`), typed `allowed_endpoints` (`data_tier`), and OS-keychain/memory Use-Only `Secret` broker (never storing secrets in SQLite).
  - **`context` (6 Primitives) + Minimal MVP Provider**:
    - **Phase-1 Baseline**: **DeepSeek Official API** only (OpenAI-compatible wire registered in `meta_endpoints` with explicit `data_tier` and configurable `base_url` / port architecture);
    - `/compact`, pre-egress `context_send_reservations`, explicit `(provider * endpoint_id * model_id * thinking_effort)` record structure (`canonical_blocks` vs. `provider_opaque_blocks`), initial `Preset` edit lowering to `file.line_replace`/`file.splice + fs.bind`, and plain-document Skills.
  - **`trace` (Append-Only Local OpenTelemetry `ES` Linkage)**:
    - Persist `trace_span_starts`, `trace_span_ends`, and `trace_span_events` locally in SQLite linking stable IDs across `context`, `execution_history`, `workspace`, and `authority`. *(No external observability server required; Langfuse and n8n serve strictly as design references.)*
- **Hard Exit Gate**:
  - Execute 5+ real small-repo coding tasks end-to-end via CLI on DeepSeek Official API across the 5 language templates with `/compact`, exact Merkle snapshot reconstruction to any `(snap_id, context_seq)`, zero silent edit corruption, and complete local OTel span lineage.
- **Explicit Non-Goals**: No Web UI, no external observability server integration, no multi-provider preset matrix yet, no multi-agent orchestration, no `workflow` FSM engine, no `experiment` scorer.

---

## Phase 2 — Provider Expansion, Browser/App Exemptions, Local `Boxfile` & Zero-Merge Vertical Subagents

**Objective**: Make the headless kernel capable of autonomous multi-provider, real-project engineering locally—including modest-RAM Windows hosts without WSL2 or AppContainer overhead, plus authorized browser/web search and future app connectors.

- **Deliverables**:
  - **Extended Model Providers & `Preset` Edit Adapters**:
    - Complete the 3 wire protocol adapters (**OpenAI-family**, **Anthropic Messages**, **Google Gemini**) + configurable custom ports (e.g., local **Ollama** `127.0.0.1:11454/v1`, `data_tier = 'local_only'`);
    - Provider presets: **OpenRouter**, **OpenCode**, **Volcengine (Ark)**, OpenAI, Anthropic, Google Gemini, Kimi, GLM, Hunyuan *(Alibaba Cloud / DashScope explicitly excluded)*;
    - Model-native `Preset` edit adapters (Claude `verbatim_replace`, Codex `apply_patch_v1`, DSH `str_replace_editor`, `kimi_stale_guarded`, Qwen/Gemini/GLM/Hunyuan adapters) with lossless mid-session `(provider * endpoint_id * model_id * thinking_effort)` switching.
  - **External App Connectors (`allowed_apps` / `meta_app_connectors`)**:
    - First-class registration & taint-tiered authorization for **Browser / Web Search** (including clean untainted Room-1 subagent delegation for `public_only` search) and extensible **future external app connectors** (MCP, desktop/SaaS apps) with `data_tier` + `access_mode` enforcement.
  - **Local `Boxfile` (`reassay.box.toml`) Runtime**:
    - Per-slot exclusive leased staging mirrors + shared build caches (`CARGO_TARGET_DIR`, pnpm/uv stores) + monotonic `mtime` bump on modified/restored paths + strict `lstat` no-symlink-follow diffing;
    - **Windows**: zero-overhead **Job Objects** (`KILL_ON_JOB_CLOSE` + RAM ceiling, with honest non-sandboxed network posture); **Linux**: `bubblewrap` + `OverlayFS` (`metacopy=off,redirect_dir=off`, `--unshare-net`);
    - Non-blocking read-only probes (`cargo test`, `pytest`, `tsc --noEmit`, `go test`) with `YieldedTool` async detach and `stale_verification` tagging;
    - Local `pkg_registry` `GET`/`HEAD`-only proxy (`--ignore-scripts`, taint-gated against GET-path exfil), read-only `git` inspection + `BlockedHuman` boundary ops, and SSRF-hardened (IPv4+IPv6, ports 80/443) quarantined `curl` proxy (`QuarantineInbox`).
  - **Strictly Vertical Subagents (Zero-Merge, Two Modes Only)**:
    - Parent-configured attenuated grants (`path_prefixes`, `allowed_endpoints`, `allowed_apps`, `max_depth - 1`) + mandatory `task_contract_json` (task spec + verifiable acceptance criteria);
    - **Mode A (`Isolated Partition`)**: parallel `RO` exploration or statically disjoint `path_prefixes` write partitions with non-livelocking typed `DirListing` conflict predicates;
    - **Mode B (`Central-Acceptance Competition`)**: $N$ isolated `eh.fork` branches + atomic single-winner `eh.adopt_winner` (`ErrParentBranchMoved` $\to$ `BlockedHuman`).
- **Hard Exit Gate**:
  - Warm incremental `cargo check` / `tsc` / `pytest` runs complete without full rebuilds (and never produce stale-binary false passes after revert); zero zombie processes remain on Windows cancel/halt; mid-session switching across DeepSeek / OpenRouter / Volcengine / Anthropic / Gemini / local Ollama works cleanly; tainted sessions call approved endpoints/apps while blocking `public_only` connectors and raw `curl`; Mode A and Mode B subagents execute with zero cross-branch write collisions.

---

## Phase 3 — Human-Owned Nord Web SPA (Daily-Driver Workbench)

**Objective**: Deliver the calm, lightweight, reader-first, keyboard-driven three-page Web UI over the verified Gateway & `Snapshot + OTel ES` interface—without >1 GB disk bloat, >600 MB startup RAM, or Codex-style path-switch flashing.

> **UI Delivery Rule**: Do **not** delegate UI design, visual alignment, or interaction polish to downstream LLM coding models (alignment consistently degrades in practice even with complete specs). Layout, Nord visual calibration, and interaction ergonomics are **human-owned**; models only wire typed data/state hooks underneath locked MIT primitives.

- **Deliverables**:
  - **Shared Nord SPA Shell**: Nord Dark primary + Nord Light toggle, `dockview` panes, `cmdk` palette, `@radix-ui/primitives`, `@vscode/codicons` (no Tauri/GPUI lock-in).
  - **Page 1 (`Workspace`)**:
    - Left rail: multi-folder `@pierre/trees` (`Filesystem` ISA);
    - Center canvas: **CodeMirror 6** Reader-First (`Source <-> Rendered` logical/visual line bridge, CJK-safe edits $\to$ `file.line_replace`/`file.splice + fs.bind`) + `@pierre/diffs` snapshot diff view + collapsible Bash drawer;
    - Right inspector: logical-line Comments & References + `execution_history` snapshot scrubber (`eh.range_diff` + `eh.fork`).
  - **Page 2 (`Session` over `context`)**:
    - Outer Linear-style `BlockingGate` triage (`BlockedHuman -> Halted -> YieldedTool -> Ready`) + collapsible vertical subagent tree (`@tanstack/react-virtual`);
    - Inner Nord Dark chat stream with `/compact`, taint-guarded `Preset` switcher, `(provider * endpoint_id * model_id * thinking_effort)` selector, competition winner picker, and decoupled Time-Travel dialog.
  - **Page 3 (`Workflow / Trace`)**:
    - Read-only `@xyflow/react` + `d3-dag` (`sugiyama`, `nodesDraggable={false}`) span graph + `@tanstack/react-table` run table over local SQLite `trace_span_*` + pinned snapshot diffs (informed conceptually by n8n and Langfuse without coupling to external servers).
- **Hard Exit Gate**:
  - Self-hosting milestone: use ReAssay daily to read, edit, verify, inspect traces, and reconstruct snapshots on real projects without falling back to external harnesses.

---

## Phase 4 — Agent-Accommodating FSM, Empirical `experiment` & Audited Scaling *(Evidence-Driven)*

Every item below is gated on real Phase 1–3 empirical evidence and runtime auditing:

1. **`workflow` Control & Dynamic View ([`docs/workflow.md`](docs/workflow.md))**:
   - Design `workflow` only where declarative `filesystem` composition and `context` cycles leave a demonstrated gap;
   - Build the **Agent-Accommodating FSM** controller for passive "kick-to-move" trajectories, focusing on **`Signal / Index Extraction`** (condensing raw diagnostics into clean transition signals and `(root_tree_sha256, diag_hash)` cycle indices) with mandatory `authority` rechecks on delegation and resumption;
   - Explore a **Dynamic Entity + Communication View** on Page 3 (live entities + messages/receipts over `trace` OTel `ES`) rather than forcing FSMs into unreadable static flowcharts; evaluate ECS patterns for batch pipelines if needed.
2. **`experiment` Engine & Benchmark Ecosystem Adapters ([`docs/experiment.md`](docs/experiment.md))**:
   - Standard benchmark import/export boundary (JSONL / HuggingFace manifests for SWE-bench, Terminal-Bench, Aider, LiveCodeBench, etc. $\to$ pinned `base_snap_id` $\to$ unified `model_patch` diffs + prediction JSONL + portable trajectories for external containerized benchmark graders);
   - Paired multi-trial runner over pinned `base_snap_id` and `context` inputs reporting `pass@k`, `pass^k`, McNemar significance, token/latency/halt/conflict distributions, and deterministic backtest vs. live model re-runs;
   - Domain-agnostic read-only `Grader` isolation;
   - Controlled ablations benchmarking `Preset` edit adapters, declarative Bash grammar / pattern-template / pipeline profiles, and Reversible-first vs. History-adjusting concurrency modes.
3. **Gated Destructive Operations ([`docs/authority.md`](docs/authority.md))**:
   - Unlock explicit registration of irreversible actions (remote `git push`, mutating external apps/webhooks, physical purge) under mandatory `BlockedHuman` interlocks and bounded wait timeouts **only after** negative security tests + Phase 1–3 runtime auditing confirm zero authority/taint leaks.
4. **Targeted Infrastructure Scaling (Only When Bottlenecks Prove Necessary)**:
   - **Multiuser Deployment (Optional PostgreSQL Backend)**: Activate multiuser ownership/grant semantics and PostgreSQL `ROLE`/`RLS`/`SECURITY DEFINER` over the multiagent+multiuser API boundaries if multiuser server scaling is needed;
   - **Cloud Remote Execution (`Cloud-is-All-Exec`)**: Remote Linux `OverlayFS` workers hydrated via CAS deltas (re-introducing distributed time barriers `T_delivery_exp < T_commit_wait < T_watchdog_max` + `Hiccup Meter` if multi-node jitter arises);
   - **Targeted Rust Hot-Path Rewrite**: Only for frozen, profiled bottlenecks (CAS storage, diff, RE2, AST lowering) once contracts stop changing;
   - **Multi-Stage `zstd` Cold-Tier Archival**: Only if local on-disk CAS `file_blobs` footprint empirically warrants background tiering.

---

## Permanent Non-Goals (Scope Guardrails)

- **No Hand-Written Custom Shell Parser or Shell Scripting Engine**: Reuse an existing battle-tested parser strictly as an allowlist filter over a declarative zero-scripting subset.
- **No Unconstrained Runtime Plugin Systems**: Never introduce `dsh`/Cordis middleware chains or mutable in-process `pi`-style runtime extensions.
- **No Heavy Local Windows Virtualization**: Never require WSL2, Hyper-V VMs, or high-overhead AppContainer sandboxes on local Windows machines.
- **No Automated Multi-Branch Code Merging or Horizontal Peer Chat Meshes**: Stick to zero-merge Mode A (`Isolated Partition`) and Mode B (`Central-Acceptance Competition`).
- **No Model-Delegated UI Aesthetic Polish**: Keep visual layout and Nord interaction craft human-owned.
- **No Full VS Code / IDE Feature Clone**: Keep `workspace` deliberately lightweight and reader-first.
- **No External Observability Lock-In**: Use Langfuse and n8n strictly as design references for `workflow`/`experiment`/`trace`, keep local SQLite `trace_span_*` using standard OpenTelemetry `ES` vocabulary, and never force an external observability server onto ReAssay's local core.
- **No Fake AST-Rewrite Sandboxes or Complex Skill Runtimes**: Keep Skills as plain Markdown documents and enforce isolation through honest OS/Gateway boundaries.
