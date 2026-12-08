# Backend — Build Direction, Constraints & Copy Sources

> **Purpose**: This is the *only* document a backend implementer needs besides [`schema_and_contracts.md`](schema_and_contracts.md) (the law). It states **what to copy**, **what is forbidden**, and **what not to build yet**. It is intentionally a direction doc, not a design doc — all design decisions already live in `6+3+2`.

## 0. Sufficient Surface for Phase-0/1 (MVP with Basic Dev Functionality)

The current spec closes the full basic-dev loop for the MVP. Build exactly this and nothing more:

| Capability | Owned by | Notes |
|---|---|---|
| File read / edit / write / search | `fs_cat`, `fs_ls`, `fs_grep` (Tier-1 atomic), `fs_sed_r`, `fs_sed`, `fs_tee`, `fs_mv`, `fs_rm` | **Replaces all Bash commands** — never shell out; external Preset verbs (`Read`/`Edit`/`StringReplace`) lower here |
| Model turn loop | `context.append` / `context.send` / `context.read` | Projection only; idempotent via `context_send_reservations` |
| Session lifecycle | `sessions` wait states: `Ready` / `WaitingTool` / `WaitingHuman` / `Stopped` | Plain states, no blocking taxonomy |
| Workspace mounts | `meta_workspace_roots` + `mount_path` mapping | Two-tree model; exclusive workbench assumption + startup drift diff |
| Traceability / rollback / fork / diff / replay | `history.*` only | `context` never exposes history |
| Default tools | `git` (hardened flag allowlist) | Docker / browser: **out of scope for Phase 1** |
| Full-auto `/compact` | `session.compact` (Session Epoch Rotation) | Atomic rollover (`ctx_k` archived $\to$ `ctx_{k+1}` created with Kernel-Asserted Substrate Header + Fenced Model Summary Body; zero files written into user git workspace) |

**First implementation task** (the one true spec gap): enumerate the MVP's **`tools/list` manifest** — one JSON Schema per exposed tool (`fs_*`, `context.*`, `history.*`, `workspace.*`, `session.*`). Derive each schema mechanically from [`schema_and_contracts.md`](schema_and_contracts.md) table columns; do not invent new parameters.

## 1. Copy Sources (copy direction)

Copy these verbatim in spirit, adapting names to our canonical model:

1. **Model adapter layer** — copy **Pi `packages/ai`** and **OpenCode** multi-provider adapter patterns:
   - Canonical `context` block IR (`text` / `tool_call` / `tool_result` / `provider_opaque_blocks`) → per-wire-protocol lowering per the **Provider Adapter Wire Matrix** (§4 of schema doc).
   - **Per-model adapted `thinking_effort`** — each model gets its own reasoning-config mapping (DeepSeek MVP first: `openai_chat` wire).
   - `provider_opaque_blocks` replayed **only** when `opaque_origin_tag` matches `(endpoint_id, wire_protocol, model_id)`.
2. **Edit lowering** — model-matched edit adapters (`apply_patch_v1`, `str_replace_editor`, `kimi_stale_guarded`, vendor schemas) all lower to **`fs_sed` / `fs_tee`** internally. The model never touches a path directly.
3. **Shell-subset parsing (No Pipelines)** — for the declarative zero-scripting grammar (`SimpleCmd (';' SimpleCmd)*`, **pipelines `|` and redirections `<`, `>`, `>>` rejected at parse time**), reuse `mvdan.cc/sh/v3/syntax` AST with a closed allowlist; every grammar command maps to a native `fs_*` implementation.
4. **OTel Events & Spans** — `trace_span_*` tables are append-only local OTel ES; copy standard span semantics, nothing custom.

## 1.5 Pinned Dependency Verdicts (from `engineering/research/*.md`, full rationale in `engineering/wheel_inventory.md`)

| Component | Verdict | Pin |
|---|---|---|
| Git object codec (CAS interop) | WRAP `go-git` `EncodedObjectStorer` over our SQLite tables | v5.19.4 (storage); v6 `gitignore` matcher vendored (`ParsePattern`/`NewScope`/`Match` only) |
| Diff/hunk math | WRAP Myers core only, behind git-shaped hunk IR | `go-udiff` v0.4.2 |
| Shell-subset parse | COPY parse layer; allowlist filter bespoke (it IS the security boundary) | `mvdan.cc/sh/v3/syntax` v3.15.0 |
| JCS canonicalization | COPY | `github.com/gowebpki/jcs` v1.0.2 |
| MCP agent plane | WRAP SDK, one dispatch table via `AddReceivingCustomMethod`; UI plane stays bespoke (SDK can't serve non-MCP browsers) | `modelcontextprotocol/go-sdk` latest |
| SSRF dialer | WRAP as `Dialer.Control` (NOT `doyensec/safeurl` — 2026 missing-IPv6 advisory) | `code.dny.dev/ssrf` v0.3.0 |
| OTel integration | WRAP SDK via custom **`SpanProcessor`** (an exporter only sees ended spans and would erase in-flight `WaitingTool` evidence); store bespoke; `gen_ai.*` keys = pinned constant table (semconv unstable at v0.1.0) | `go.opentelemetry.io/otel/sdk` v1.47.0 |
| Model adapters | WRAP Pi + OpenCode as **executable fixtures** (TS→Go boundary rules out COPY); Pi already implements the `opaque_origin_tag` *policy* — our only additions are the storage split + send-reservation guard | `pi-ai` `e00d10b5`, `@opencode/ai` `d4cdd456` |
| Frontend query/SSE | COPY; cursor bespoke (SQLite row-value keyset); SSE via `fetch`+`ReadableStream`, **never native `EventSource`** (no auth header → no replay) | `@tanstack/react-query` 5.108.4, `eventsource-parser` 4.1.3 |
| Process supervision & sandbox | KEEP BESPOKE: Windows `x/sys/windows` Job Objects (skip dead `go-winjob`); Linux `bwrap --unshare-net` + `OverlayFS` + `cgroup v2` `cgroup.kill` + subreaper, with `go-landlock` as unprivileged fallback / defense-in-depth | `golang.org/x/sys/windows` v0.50.0, `bwrap`, `go-landlock` v0.11.2 |
| HLC / OCC / safe-path / cp/mv / grep / drift-diff / compact / capability tokens | KEEP BESPOKE (rationale per item in `engineering/research/*.md`) | stdlib `os.Root` (Go 1.24+) is the path boundary |

## 2. Hard Constraints (Forbidden Moves)

1. **Single-writer embedded SQLite (WAL)**. All state lives in the DDL of [`schema_and_contracts.md`](schema_and_contracts.md) — 26 tables, 19 triggers, 10 indexes, already verified executable in `:memory:`. No ORM schema drift: DDL is generated/checked against that doc.
2. **No shell-out, ever.** No `cmd`, `powershell`, `bash`, GNU coreutils, or `git` binary invocation for registered commands — `git` is the only external binary allowed and only through the hardened flag allowlist with `--` terminators.
3. **CAS-first writes**: all computed bytes land in `<data_dir>/blobs/` **before** the Phase-2 OCC commit; host materialization is atomic temp-file rename **after** commit, advancing `last_synced_snap_id`. Never write the OS tree inside the DB transaction.
4. **External host edits are isolated** during active turns; on restart run the lightweight snapshot diff (compare `last_synced_snap_id` projection vs OS tree) and reconcile. No live inotify watching in v1.
5. **Gateway**: JSON-RPC 2.0 over `127.0.0.1` (ephemeral port or OS IPC socket), strict `Host`/`Origin` allowlists, per-boot random admin token for human/`meta_*`/`WaitingHuman` RPCs. MCP transport: stdio for agent clients, loopback HTTP for the UI.
6. **Authority gate is synchronous**: single-use `exec_tickets` (JCS-hashed rewritten args) consumed atomically in one SQLite `UPDATE`; pre-read taint (`tainted_private := 1`) committed **before** returning any private byte. No deferred batching for security-relevant state.
7. **Anti-double-billing**: `context_send_reservations` keyed by `reservation_id`, partial unique index on `(context_id, expected_seq) WHERE status IN ('IN_FLIGHT','COMMITTED')`. A `FAILED` send must never wedge the stream.
8. **Immutability triggers are load-bearing**: `tx_log`, `context_events`, `session_grants`, `meta_presets`, `trace_span_*` reject UPDATE/DELETE at the DB layer, not by convention.

## 3. Explicitly NOT Built Yet

- Dockerized workspace environments, browser tool/panel (open questions).
- `workflow`, `experiment` (placeholders awaiting real cases).
- `context.send` auto-dedup beyond the reservation mechanism (TBD by owner).
- History-adjusting (causal-adjustment) concurrency mode — Reversible-first only.
- Multi-user / networked gateway, any non-loopback bind.

## 4. Suggested Build Order

1. SQLite DDL + triggers + indexes verbatim from schema doc; property test: immutable tables reject mutation.
2. `fs_*` native implementations over the two-tree mount resolution (`mount_path` → `host_path`, canonicalization + privacy non-overlap).
3. OCC two-phase commit + CAS blobs + atomic host materialization; restart snapshot diff.
4. Gateway envelope + per-boot token + `exec_tickets` + pre-read taint.
5. `context.*` + session wait-state machine + DeepSeek (`openai_chat`) adapter with per-model `thinking_effort`.
6. `history.fork` / `history.rollback_to` / `history.diff` (+ `history.replay` split into `state_scrub` / isolated `reexec`).
7. `tools/list` manifest generation from the schema doc; MCP stdio transport for agent clients.
8. Append-only `trace_span_*` writers feeding the frontend's three views.
