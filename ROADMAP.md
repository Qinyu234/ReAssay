# ReAssay Roadmap

- **Thesis**: Minimal, reversible, Bash-native primitives with stable language-agnostic contracts (Single-Writer SQLite WAL + JSON-RPC 2.0 + local OTel `ES`), **Go** reference backend (`mvdan.cc/sh/v3/syntax` zero-scripting AST filter without pipelines; `os.Root` `securepath`) + **TypeScript** Web SPA frontend (**极简** Wuselfaktor + Brilliant craft, anti-Nord high-contrast light default).
- **Documentation Split**: Top-level `docs/` holds only the **`6 + 3` constitutional concept documents** (boundaries, vocabulary, core interfaces, invariants); all concrete engineering designs live in `docs/engineering/`.
- **Verification**: Empirical exit gates (negative security tests, replay/diff checks, `TEST → CODE → MUT` + fuzz + CRAP automation, real tasks); TLC-verified TLA+ models (`OccCommit`, `SendReservations`, `spec/ui/*`) retained for core protocol state machines.

---

## Phase 0 — Specification & Contracts *(Current)*
- [x] Reconciled `6 + 3` top-level concept specs + delegated `docs/engineering/` specs (`schema_and_contracts.md`, `api_contract.md`, `backend.md`, `frontend.md`, `ui_design.md`, `style.md`, `verification.md`, `wheel_inventory.md`) + curated 7-vendor research.
- [x] Pinned four-layer `Authorizer` PDP model (excluding inter-process IPC/address book), removed shell pipelines (`|`), coupled `/compact` with `Session` management (Session Epoch Rotation), and pinned anti-Nord Wuselfaktor/Brilliant UI design.
- **Exit Gate**: Negative tests block `Run Plane` writes to `meta_*`, CAS-oracle probes, tainted `net_domains`/`public_only` egress, `*-property` violations, concurrent double-billing, Lost Update, and Write Skew.

---

## Phase 1 — Headless Vertical Kernel MVP *(CLI + SQLite + DeepSeek Official API)*
- **`Filesystem` & `Workspace`**: Native `fs_*` Tier-1/2 operators (`fs_grep`, `fs_sed_r`, `fs_sed`, `fs_cat`, `fs_ls`, ...; external `Read`/`Edit`/`StringReplace` lowering), read-only-first default, zero-scripting command subset (no pipelines `|`), exclusive workbench `live` vs. `copy` mounts (`project_name/fs_1`) with startup drift reconciliation, `.gitignore` + `AGENTS.md`/`CLAUDE.md`/`GEMINI.md` discovery, `git` import/export, on-disk CAS blobs.
- **`execution_history` & `concurrency`**: Auto-hooked post-exec batched `forward`/`backward` commits, 2-tuple HLC, Git-compatible Merkle `file_trees`, `eh.reconstruct`/`eh.rollback_to`/`eh.fork`/`eh.diff`/`eh.query`, typed `ReadSet` validation, Scoped Branch Halt watermark + sibling cascade, bounded waits before irreversible ops, and fenced TTL leases.
- **`authority`**: Host Gateway `Authorizer` PDP, `principal_token` + single-use `exec_tickets`, vertical spawn attenuation ($\mathcal{C}_{\text{child}} = \mathcal{C}_{\text{parent}} \sqcap \mathcal{C}_{\text{req}}$), Two-Room taint + `*-property`, `allowed_endpoints` (`data_tier`), OS-keychain Secret broker.
- **`context` & `trace`**: 6 core ops, **DeepSeek Official API** baseline, **`/compact` Session Epoch Rotation** (atomic rollover with Kernel-Asserted Substrate Header + Fenced Model Summary Body), `context_send_reservations`, `Preset` edit lowering, plain-doc Skills, local SQLite OTel `ES` (`trace_span_*` via custom `SpanProcessor`).
- **Exit Gate**: 5+ real small-repo tasks across the 5 language templates (TS/Rust/Go/Py/Java) with `/compact` epoch rotation, exact `eh.diff`/`eh.rollback_to`, zero silent edit corruption, and complete local trace lineage.

---

## Phase 2 — Model Adapters (Pi / OpenCode Style), Local `Boxfile` & Vertical Subagents
- **Model Adapter Layer & Providers**: Adapt provider & multi-paradigm model handling from **Pi (`packages/ai`) / OpenCode** with **per-model adapted `thinking_effort`** (`reasoning_config`) across OpenAI, Anthropic, Google Gemini, OpenRouter, OpenCode, Volcengine (Ark), Kimi, GLM, Hunyuan, and custom-port local Ollama *(Alibaba Cloud/DashScope excluded)*; vendor `Preset` edit adapters with lossless mid-session switching (`opaque_origin_tag`).
- **External Apps (`allowed_apps`)**: Extensible typed app connectors (`mcp`, `desktop_app`, `saas_api`) and design-pinned reservations for tiered reversible computer use (`browser` / `vm`).
- **Local `Boxfile` & Dev Tools**: Default hardened `git` + everyday dev toolchains; per-slot leased mirrors, `(taint_tier, wp_id)` partitioned build caches, monotonic `mtime` bump, strict `lstat` diff; Windows Job Objects & Linux `bwrap --unshare-net` + `OverlayFS` + `cgroup v2` (`go-landlock` fallback); `WaitingTool` probes (`stale_verification`); taint-gated `pkg_registry` proxy; SSRF-hardened `curl` (`QuarantineInbox` via `code.dny.dev/ssrf`).
- **Vertical Subagents (Zero Merge, No IPC Mesh)**: Strictly vertical parent-to-child process tree (`parent_session_id`) with attenuated grants on `RO`, disjoint OS `path_prefixes`, or manual `eh.fork` independent copies promoted via `fs_rm_r`/`fs_rmdir` + `fs_mv`.
- **Exit Gate**: Warm incremental builds with zero stale-binary false passes after revert; zero zombie processes on Windows/Linux; mid-session provider switching; taint-safe endpoint/app isolation; collision-free delegated runs.

---

## Phase 3 — Three-Surface Web SPA Workbench (`trace` Views)
- **Craft & Priority**: **便捷 > 易用 > 包容 > 美观 + 兼容 (habit compatibility)**; **极简** Wuselfaktor + Brilliant feedback loops; anti-Nord high-contrast light default (`#F5F6F8`) + Motorways night-asphalt dark (`#121212`); anti-flash boot invariants.
- **Surfaces**: **Surface 1 (`IDE / Read`)** (`LogicalLineSpan <-> VisualDOMBlock` source/rendered toggle & diffs) · **Surface 2 (`Agent / Session`)** (first-person transcript, mandatory tool duration, streaming `Hold/Compare/Flag`, three-tier approvals, `/compact` divider) · **Shared Bottom Time Scrubber** + secondary `/tree` **Global Time Tree** (`<= 2–3k` visible nodes).
- **Exit Gate**: Self-hosting daily coding & snapshot inspection at 60 fps without falling back to external harnesses.

---

## Phase 4 — Single-Player `workflow`, `experiment` & Optional Scaling
- **`workflow` & `experiment` (Surface 3)**: Build single-player `workflow` (`series`, bounded `loop(counter)`, optional `fanout(concu | race)`) and `experiment` (A/B config compare, golden regression sentinel, approval-gated promote) over `eh.*` and `trace_span_*`.
- **Audited Destructive Ops & Optional Scaling**: Gated destructive ops (`git push`, mutating external apps, mark-and-sweep purge); optional reversible computer-use (`browser` tier first); optional PostgreSQL multiuser backend and `zstd` blob compression only if measured bottlenecks justify them.

---

## Permanent Non-Goals
- No hand-written shell parser or scripting engine · No shell pipelines (`|`) · No inter-agent IPC chat mesh or address book · No 1-click runtime plugin ecosystems (`dsh`/Cordis/`pi`) · No WSL2/AppContainer overhead on local Windows · No multi-branch auto-merging · No low-contrast Nord themes · No external observability server lock-in.
