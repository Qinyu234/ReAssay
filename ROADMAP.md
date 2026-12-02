# ReAssay Roadmap

- **Thesis**: Minimal, reversible, Bash-native primitives with stable language-agnostic contracts (Single-Writer SQLite WAL + JSON-RPC + local OTel `ES`), **Go** reference backend (fast compile feedback; reuses existing shell parser like `mvdan.cc/sh/v3/syntax` instead of hand-writing one) + **TypeScript** Web SPA frontend (Rust only for profiled hot paths after contracts freeze).
- **Verification**: Empirical exit gates (negative security tests, replay/diff checks, real tasks); **TLA+ / TLC retired** as a required gate (`spec/*.tla` kept only as historical archive).

---

## Phase 0 — Specification & Contracts *(Current)*
- [x] Reconciled 9-concept specs + SQLite WAL DDL (26 tables, 19 triggers, 10 indexes + red-team negative checks validated) + curated 7-vendor research (`docs/reference/`) + legacy `shim/` removed + TLA+ archived.
- [ ] Materialize executable SQLite DDL + append-only triggers (`docs/schema_and_contracts.md`) and Host Gateway `Authorizer` negative tests.
- **Open Before Phase 1**: End-to-end turn/crash recovery flow, per-operator pattern/template descriptor + flag allowlists, minimal Gateway RPC + `allowed_apps` connector contract, and live-mount external host-edit drift sync.
- **Exit Gate**: Negative tests block `Run Plane` writes to `meta_*`, CAS-oracle probes, tainted `net_domains`/`public_only` egress, `*-property` violations, concurrent double-billing, Lost Update, and Write Skew.

---

## Phase 1 — Headless Vertical Kernel MVP *(CLI + SQLite + DeepSeek Official API)*
- **`Filesystem` & `Workspace`**: Bash-native `fs_*` Tier-1/2 operators (`fs_grep` Tier-1 atomic read, `fs_sed_r`, `fs_sed`, `fs_cat`, `fs_ls`, ...), read-only-first default (mutations off by default), per-operator internal pattern/template rewriting + local authority/feasibility, `live` vs. `copy` multi-project mounts (`project_name/fs_1`), `.gitignore` + `AGENTS.md`/`CLAUDE.md`/`GEMINI.md` discovery, `git` import/export, on-disk CAS blobs (`zstd` deferred).
- **`execution_history` & `concurrency`**: Auto-hooked post-exec batched `forward`/`backward` commits, 2-tuple HLC, Merkle `file_trees`, `eh.reconstruct`/`eh.rollback_to`/`eh.fork`/`eh.diff`/`eh.query`, typed `ReadSet` validation, bounded waits before irreversible ops, and optional TTL auto-expiring lease evaluation.
- **`authority` *(iterating AI-drafted baseline)***: Host Gateway `Authorizer`, `principal_token` + `exec_tickets`, Two-Room + `*-property`, `allowed_endpoints` (`data_tier`), OS-keychain Secret broker.
- **`context` & `trace`**: 6 core ops, **DeepSeek Official API** baseline, composed local-file `/compact`, `context_send_reservations`, `Preset` edit lowering to `fs_sed`/`fs_tee`, plain-doc Skills, local SQLite OTel `ES` (`trace_span_*`, no external observability server).
- **Exit Gate**: 5+ real small-repo tasks across the 5 language templates (TS/Rust/Go/Py/Java) with `/compact`, exact `eh.diff`/`eh.rollback_to`, zero silent edit corruption, and complete local trace lineage.

---

## Phase 2 — Model Adapters (Pi / OpenCode Style), Local `Boxfile` & Semantic Subagents
- **Model Adapter Layer & Providers**: Borrow/adapt provider & multi-paradigm model handling from **Pi (`packages/ai`) / OpenCode** with **per-model adapted `thinking_effort`** (`reasoning_config`) across OpenAI, Anthropic, Google Gemini, OpenRouter, OpenCode, Volcengine (Ark), Kimi, GLM, Hunyuan, and custom-port local Ollama *(Alibaba Cloud/DashScope excluded)*; vendor `Preset` edit adapters with lossless mid-session switching; design `context.send` automatic deduplication.
- **External Apps (`allowed_apps`)**: Extensible typed app connectors (`mcp`, `desktop_app`, `saas_api`); **browser integration & Dockerized environments remain open / uncertain** until real workflows prove need.
- **Local `Boxfile` & Dev Tools**: Default `git` + everyday dev toolchains (usable directly or via Bash); per-slot leased mirrors, shared build caches, monotonic `mtime` bump, strict `lstat` diff; Windows Job Objects & Linux `bwrap + OverlayFS --unshare-net`; `WaitingTool` probes (`stale_verification`); taint-gated `pkg_registry` proxy; SSRF-hardened `curl` (`QuarantineInbox`).
- **Vertical Subagents (Zero Merge, No Mode A/B)**: Governed by clean, explicitly semantic delegation instructions (`RO`, disjoint `path_prefixes`, or manual `eh.fork` independent copies promoted via standard `fs_rm_r`/`fs_rmdir` + `fs_mv`).
- **Exit Gate**: Warm incremental builds with zero stale-binary false passes after revert; zero Windows zombie processes; mid-session provider switching; taint-safe endpoint/app isolation; collision-free delegated runs.

---

## Phase 3 — Human-Owned Web SPA Workbench (`trace` Views)
- **Rule**: Visual design & alignment remain **human-owned**; models wire typed state/RPC plumbing beneath locked MIT primitives (`dockview`, `@pierre/trees`, `codemirror` 6, `@pierre/diffs`, `@tanstack/react-virtual`, `@xyflow/react` + `d3-dag`, `@tanstack/react-table`, `cmdk`, `@radix-ui/primitives`, `@vscode/codicons`) with Nord Dark/Light as one concrete theme.
- **Views**: `Workspace` (showing how files changed, including rendered views for non-code files) · `Session` / `context` (model first-person view of what it saw and did + `/compact` + decoupled rewind) · **Global Time Tree** *(complex / iterative)*.
- **Exit Gate**: Self-hosting daily coding & snapshot inspection without falling back to external harnesses.

---

## Phase 4 — Evidence-Driven `workflow`, `experiment` & Scaling *(Undesigned Until Real Cases)*
- **`workflow` & `experiment`**: **Designed 2026-12-02 (rev 2)** — single-player first; purpose → common-pattern whitelist only (workflow: chain / oracle loop / optional fan-out; experiment: A/B / golden sentinel / promote); essential complexity refused rather than hidden — see [`docs/workflow.md`](docs/workflow.md) and [`docs/experiment.md`](docs/experiment.md). Phase 4 builds them; Phase 1–3 ship read-only trace + passive recording.
- **Audited Destructive Ops & Optional Scaling**: Gated destructive ops (`git push`, mutating external apps, purge); optional PostgreSQL multiuser backend, Cloud `OverlayFS` workers, targeted Rust hot-path rewrites, and optional `zstd` blob compression only if measured bottlenecks justify them.

---

## Permanent Non-Goals
- No hand-written shell parser or scripting engine · No 1-click runtime plugin ecosystems (`dsh`/Cordis/`pi`) · No WSL2/AppContainer overhead on local Windows · No multi-branch auto-merging or peer meshes · No model-delegated UI aesthetics · No full VS Code clone · No external observability server lock-in.
