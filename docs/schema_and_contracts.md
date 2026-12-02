# Core Data Schema & Interface Contracts

> **Module Boundary**
> - **Owns**: Language-agnostic **single-writer embedded SQLite (WAL)** physical DDL (`meta_*`, `file_*`, `snapshots`, `branches`, `ast_programs`, `source_invocations`, `tx_log`, `domain_compensations`, `derived_views`, `context_*`, `session_grants`, `sessions`, `turn_tokens`, `exec_tickets`, `staged_reads`, `trace_*`), Host Gateway **`Authorizer` PDP invariants** (monotonically attenuated grants, segment-safe `path_prefixes`, Two-Room taint + No-Write-Down `*-property`, `allowed_endpoints`, `allowed_apps`), Gateway JSON-RPC 2.0 wire envelopes with turn-scoped `principal_token`s, append-only OpenTelemetry **`trace` (`Events & Spans`)** tables, and the **3-API Provider Wire Mapping Matrix**.
> - **Design Principle**: Implementation language is uncoupled—**this schema and contract surface is the single source of truth** across the nine concepts ([`docs/README.md`](README.md)).
> - **Single-Writer SQLite (Phase 1–3) vs. Optional PostgreSQL (Phase 4)**: Embedded SQLite in WAL mode is the primary Phase 1–3 local store (brief write serialization is negligible for local agent turns while keeping footprint lean and daemon-free; SQLite WAL is engine crash recovery only, never application `execution_history`). Secrets are **never** stored in SQLite—they reside strictly in the OS keychain / Gateway process memory. Optional Phase-4 multiuser deployments map these exact tables onto PostgreSQL schemas (`meta.*`, `file.*`, `exec_history.*`, `context.*`, `run.*`, `trace.*`) with `ROLE`/`RLS`/`SECURITY DEFINER`.

---

## 1. SQLite (WAL) Primary Physical Schema

```sql
PRAGMA foreign_keys = ON;
PRAGMA journal_mode = WAL;
PRAGMA synchronous = NORMAL;
PRAGMA busy_timeout = 5000;
```

### 1.1 `meta_*` (Admin / Human Meta Plane Only — Unreachable from Agent Tools)
```sql
CREATE TABLE meta_workspaces (
  wp_id               TEXT PRIMARY KEY, -- UUIDv7 / canonical UUID text
  name                TEXT NOT NULL UNIQUE,
  is_private          INTEGER NOT NULL DEFAULT 1 CHECK (is_private IN (0, 1)),
  boxfile_toml        TEXT NOT NULL,
  created_hlc_wall_ms INTEGER NOT NULL,
  created_hlc_counter INTEGER NOT NULL
);

-- Multi-folder roots bound to unambiguous canonical prefixes: <root_alias>/<rel_path>
CREATE TABLE meta_workspace_roots (
  wp_id      TEXT NOT NULL REFERENCES meta_workspaces(wp_id),
  root_alias TEXT NOT NULL, -- e.g. 'repo', 'shared-lib'
  host_path  TEXT NOT NULL,
  PRIMARY KEY (wp_id, root_alias),
  UNIQUE (wp_id, host_path)
);

CREATE TABLE meta_presets (
  preset_id             TEXT PRIMARY KEY,
  name                  TEXT NOT NULL UNIQUE,
  system_prompt         TEXT NOT NULL,
  tool_defs_json        TEXT NOT NULL, -- Canonical MCP-compatible JSON array
  edit_lowering_adapter TEXT NOT NULL, -- e.g. 'verbatim_replace' | 'apply_patch_v1' | 'str_replace_editor' | 'kimi_stale_guarded'
  created_at_ms         INTEGER NOT NULL
);

-- Registered LLM inference endpoints (separate from raw curl net_domains)
-- Secrets live strictly in OS keychain / process memory, referenced only by opaque secret_ref name.
CREATE TABLE meta_endpoints (
  endpoint_id   TEXT PRIMARY KEY, -- e.g. 'deepseek-official', 'openrouter', 'opencode', 'volcengine', 'ollama-local'
  wire_protocol TEXT NOT NULL CHECK (wire_protocol IN ('openai','anthropic','gemini')),
  base_url      TEXT NOT NULL,    -- Supports custom host:port, e.g. 'http://127.0.0.1:11454/v1'
  data_tier     TEXT NOT NULL CHECK (data_tier IN ('local_only','private_approved','public_only')),
  secret_ref    TEXT,             -- Opaque OS keychain / env key identifier (NEVER raw secret material)
  enabled       INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1))
);

-- Registered external apps & software surfaces (Browser/Web Search, future MCP & desktop/SaaS apps)
CREATE TABLE meta_app_connectors (
  app_id          TEXT PRIMARY KEY, -- e.g. 'browser-search', 'local-docs', 'future-mcp-linear'
  app_kind        TEXT NOT NULL CHECK (app_kind IN ('browser_search','mcp','desktop_app','saas_api')),
  data_tier       TEXT NOT NULL CHECK (data_tier IN ('local_only','private_approved','public_only')),
  access_mode     TEXT NOT NULL CHECK (access_mode IN ('read_only','mutating')),
  config_json     TEXT NOT NULL DEFAULT '{}',
  secret_ref      TEXT,             -- Opaque OS keychain / env key identifier
  enabled         INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1))
);
```

### 1.2 `file_*`, Merkle `snapshots`, `branches` & `execution_history` (Generalized `Tape`)
```sql
-- [Bottom File Layer] Metadata index for write-once on-disk zstd level 3 CAS blobs (<data_dir>/blobs/aa/bb/<sha>.zst).
-- Zero paths, zero read locks, never externally addressable by raw blob_sha256 (Anti-CAS-Oracle rule).
CREATE TABLE file_blobs (
  blob_sha256         BLOB PRIMARY KEY, -- 32-byte raw SHA-256 of uncompressed content
  raw_size            INTEGER NOT NULL CHECK (raw_size >= 0),
  zstd_size           INTEGER NOT NULL CHECK (zstd_size >= 0),
  created_hlc_wall_ms INTEGER NOT NULL,
  created_hlc_counter INTEGER NOT NULL
);

-- [Upper Workspace Filesystem Layer] Content-addressed Merkle directory trees (~2 KB/edit; O(1) structural sharing).
-- entries_json maps single path segment -> { "type":"file","sha256":"<hex>","exec":bool } | { "type":"dir","tree_sha256":"<hex>" }
CREATE TABLE file_trees (
  tree_sha256 BLOB PRIMARY KEY, -- 32-byte SHA-256 of canonical JCS entries_json
  entries_json TEXT NOT NULL
);

CREATE TABLE snapshots (
  snap_id          TEXT PRIMARY KEY,
  wp_id            TEXT NOT NULL REFERENCES meta_workspaces(wp_id),
  parent_snap_id   TEXT,
  root_tree_sha256 BLOB NOT NULL REFERENCES file_trees(tree_sha256),
  hlc_wall_ms      INTEGER NOT NULL,
  hlc_counter      INTEGER NOT NULL,
  UNIQUE (wp_id, snap_id),
  FOREIGN KEY (wp_id, parent_snap_id) REFERENCES snapshots(wp_id, snap_id)
);

CREATE TABLE branches (
  branch_id        TEXT PRIMARY KEY,
  wp_id            TEXT NOT NULL REFERENCES meta_workspaces(wp_id),
  parent_branch_id TEXT REFERENCES branches(branch_id),
  fork_snap_id     TEXT NOT NULL,
  head_snap_id     TEXT NOT NULL,
  version_seq      INTEGER NOT NULL DEFAULT 0,
  FOREIGN KEY (wp_id, fork_snap_id) REFERENCES snapshots(wp_id, snap_id),
  FOREIGN KEY (wp_id, head_snap_id) REFERENCES snapshots(wp_id, snap_id)
);

-- [Lean 2-Table AST Storage] Deduplicated canonical AST + exact raw invocation ledger.
-- Populated via existing parser library allowlist filter (no hand-written parser; no 4x node/lowering table bloat).
CREATE TABLE ast_programs (
  ast_sha256         BLOB PRIMARY KEY, -- 32-byte SHA-256 of (grammar_version, compiler_version, canonical_ast_json)
  grammar_version    TEXT NOT NULL,    -- e.g. 'reassay-sh-v1'
  compiler_version   TEXT NOT NULL,
  canonical_ast_json TEXT NOT NULL,    -- Deterministic RFC 8785 JCS AST snapshot
  max_op_class       INTEGER NOT NULL CHECK (max_op_class BETWEEN 0 AND 4),
  is_reversible      INTEGER NOT NULL CHECK (is_reversible IN (0, 1))
);

CREATE TABLE source_invocations (
  invocation_id      TEXT PRIMARY KEY,
  ast_sha256         BLOB REFERENCES ast_programs(ast_sha256), -- NULL only when compile_status != 'OK'
  raw_source_text    TEXT NOT NULL,
  cwd                TEXT NOT NULL,
  scope_hash         BLOB NOT NULL, -- Hash of active workspace roots + .gitignore discovery scope
  compile_status     TEXT NOT NULL CHECK (compile_status IN ('OK','SYNTAX_ERR','FORBIDDEN_CONSTRUCT','TYPE_ERR')),
  compile_error_json TEXT,
  hlc_wall_ms        INTEGER NOT NULL,
  hlc_counter        INTEGER NOT NULL
);

-- [execution_history — Generalized Tape] Append-only forward + 3-primitive CAS compensation ledger.
-- Central 2-tuple HLC establishes strict canonical actual committed order across the system.
CREATE TABLE tx_log (
  tx_seq                INTEGER PRIMARY KEY AUTOINCREMENT,
  branch_id             TEXT NOT NULL REFERENCES branches(branch_id),
  base_snap_id          TEXT NOT NULL REFERENCES snapshots(snap_id),
  new_snap_id           TEXT NOT NULL REFERENCES snapshots(snap_id),
  writer_principal      TEXT NOT NULL,
  invocation_id         TEXT REFERENCES source_invocations(invocation_id),
  read_set_json         TEXT NOT NULL DEFAULT '[]', -- Typed predicates: ContentRead / DirListing / GlobMatch
  write_set_json        TEXT NOT NULL DEFAULT '[]', -- Canonical written paths + op kind
  forward_ops_json      TEXT NOT NULL DEFAULT '[]', -- Compiled Tier-1 forward steps
  compensation_ops_json TEXT NOT NULL DEFAULT '[]', -- Minimal CAS compensation: comp.rebind_path / comp.set_dir / comp.set_branch_head
  descriptor_json       TEXT,                       -- Required when is_reversible = 0 (eh.record_irreversible)
  is_reversible         INTEGER NOT NULL DEFAULT 1 CHECK (is_reversible IN (0, 1)),
  hlc_wall_ms           INTEGER NOT NULL,
  hlc_counter           INTEGER NOT NULL,
  UNIQUE (hlc_wall_ms, hlc_counter),
  CHECK ((is_reversible = 1 AND descriptor_json IS NULL) OR (is_reversible = 0 AND compensation_ops_json = '[]' AND descriptor_json IS NOT NULL))
);

-- Minimal compensation ledger for workspace / context / workflow / experiment metadata changes
CREATE TABLE domain_compensations (
  comp_seq          INTEGER PRIMARY KEY AUTOINCREMENT,
  domain            TEXT NOT NULL CHECK (domain IN ('workspace','context','workflow','experiment')),
  entity_id         TEXT NOT NULL,
  writer_principal  TEXT NOT NULL,
  comp_op           TEXT NOT NULL, -- comp.restore_workspace_scope | comp.select_context_prefix | comp.restore_workflow_state | comp.supersede_record
  prior_state_json  TEXT NOT NULL,
  hlc_wall_ms       INTEGER NOT NULL,
  hlc_counter       INTEGER NOT NULL
);

-- Separate derived logical history views for manual opt-in History-adjusting mode (never mutates tx_log)
CREATE TABLE derived_views (
  view_id           TEXT PRIMARY KEY,
  base_branch_id    TEXT NOT NULL REFERENCES branches(branch_id),
  derived_snap_id   TEXT NOT NULL REFERENCES snapshots(snap_id),
  plan_json         TEXT NOT NULL,
  status            TEXT NOT NULL CHECK (status IN ('ACTIVE','DISCARDED','ADOPTED')),
  hlc_wall_ms       INTEGER NOT NULL,
  hlc_counter       INTEGER NOT NULL
);
```

### 1.3 `context_*` (Ordered Model Input & Response History + Anti-Double-Billing Reservations)
```sql
CREATE TABLE context_streams (
  context_id        TEXT PRIMARY KEY,
  preset_id         TEXT NOT NULL REFERENCES meta_presets(preset_id),
  parent_context_id TEXT REFERENCES context_streams(context_id),
  parent_prefix_seq INTEGER,
  archived          INTEGER NOT NULL DEFAULT 0 CHECK (archived IN (0, 1)),
  tainted_private   INTEGER NOT NULL DEFAULT 0 CHECK (tainted_private IN (0, 1)), -- Monotonic: 0 -> 1 only
  active_lease      TEXT, -- Current single-writer principal_id
  current_seq       INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE context_events (
  context_id                  TEXT NOT NULL REFERENCES context_streams(context_id),
  seq                         INTEGER NOT NULL CHECK (seq >= 1),
  writer_principal            TEXT NOT NULL,
  role                        TEXT NOT NULL CHECK (role IN ('user','assistant','tool','system_summary')),
  origin_provider             TEXT CHECK (origin_provider IN ('openai','anthropic','gemini')),
  model_spec_json             TEXT, -- { provider, endpoint_id, model_id, thinking_effort }
  project_instr_refs_json     TEXT NOT NULL DEFAULT '[]', -- Discovered AGENTS.md/CLAUDE.md/GEMINI.md path+scope refs
  canonical_blocks_json       TEXT NOT NULL,
  provider_opaque_blocks_json TEXT NOT NULL DEFAULT '[]',
  input_snap_id               TEXT REFERENCES snapshots(snap_id),
  output_snap_id              TEXT REFERENCES snapshots(snap_id),
  call_id                     TEXT,
  idempotency_key             TEXT,
  hlc_wall_ms                 INTEGER NOT NULL,
  hlc_counter                 INTEGER NOT NULL,
  PRIMARY KEY (context_id, seq),
  UNIQUE (context_id, idempotency_key)
);

-- Pre-egress reservation preventing concurrent duplicate LLM billing before context.send response arrives
CREATE TABLE context_send_reservations (
  context_id       TEXT NOT NULL REFERENCES context_streams(context_id),
  expected_seq     INTEGER NOT NULL,
  idempotency_key  TEXT NOT NULL,
  principal_id     TEXT NOT NULL,
  endpoint_id      TEXT NOT NULL REFERENCES meta_endpoints(endpoint_id),
  status           TEXT NOT NULL CHECK (status IN ('IN_FLIGHT','COMMITTED','FAILED')),
  created_at_ms    INTEGER NOT NULL,
  PRIMARY KEY (context_id, expected_seq),
  UNIQUE (context_id, idempotency_key)
);
```

### 1.4 `run` State (Authority Grants, Vertical Session Tree, Turn Tokens, Exec Tickets, Typed Staged Reads)
```sql
CREATE TABLE session_grants (
  grant_id               TEXT PRIMARY KEY,
  parent_grant_id        TEXT REFERENCES session_grants(grant_id),
  allowed_ops_json       TEXT NOT NULL,          -- JSON string array subset of Sigma_all
  exempt_exec_json       TEXT NOT NULL DEFAULT '[]',
  -- { "<wp_id>": { "mode": "NONE" | "RO" | "RW", "path_prefixes": ["repo/src/parser/"] } }
  wp_scopes_json         TEXT NOT NULL,
  net_domains_json       TEXT NOT NULL DEFAULT '[]', -- Raw curl domains only (must be [] if private RO/RW or tainted)
  allowed_endpoints_json TEXT NOT NULL DEFAULT '[]', -- Approved meta_endpoints.endpoint_id list
  allowed_apps_json      TEXT NOT NULL DEFAULT '[]', -- Approved { "app_id", "access_mode" } list
  secret_refs_json       TEXT NOT NULL DEFAULT '[]',
  max_depth              INTEGER NOT NULL CHECK (max_depth >= 0)
);

CREATE TABLE sessions (
  session_id         TEXT PRIMARY KEY,
  parent_session_id  TEXT REFERENCES sessions(session_id), -- Strict vertical tree
  vertical_mode      TEXT NOT NULL CHECK (vertical_mode IN ('root','isolated_partition','competition_candidate')),
  concurrency_mode   TEXT NOT NULL DEFAULT 'reversible_first'
                     CHECK (concurrency_mode IN ('reversible_first','history_adjusting')),
  task_contract_json TEXT, -- { task_spec, acceptance_criteria } required when vertical_mode != 'root'
  active_context_id  TEXT NOT NULL REFERENCES context_streams(context_id),
  branch_id          TEXT NOT NULL REFERENCES branches(branch_id),
  grant_id           TEXT NOT NULL REFERENCES session_grants(grant_id),
  gate_state         TEXT NOT NULL CHECK (gate_state IN ('Ready','YieldedTool','BlockedHuman','Halted')),
  model_spec_json    TEXT NOT NULL
);

CREATE TABLE turn_tokens (
  token_sha256  BLOB PRIMARY KEY,
  principal_id  TEXT NOT NULL,
  session_id    TEXT NOT NULL REFERENCES sessions(session_id),
  grant_id      TEXT NOT NULL REFERENCES session_grants(grant_id),
  turn_id       TEXT NOT NULL,
  expires_at_ms INTEGER NOT NULL,
  revoked       INTEGER NOT NULL DEFAULT 0 CHECK (revoked IN (0, 1))
);

-- Single-use short-TTL execution tickets for Boxfile, context.send, pkg_registry, curl, and external apps
CREATE TABLE exec_tickets (
  ticket_id     TEXT PRIMARY KEY,
  token_sha256  BLOB NOT NULL REFERENCES turn_tokens(token_sha256),
  grant_id      TEXT NOT NULL REFERENCES session_grants(grant_id),
  turn_id       TEXT NOT NULL,
  op            TEXT NOT NULL,
  args_sha256   BLOB NOT NULL,
  expires_at_ms INTEGER NOT NULL,
  consumed      INTEGER NOT NULL DEFAULT 0 CHECK (consumed IN (0, 1))
);

-- Typed Phase-1 ReadSet predicates scoped to (principal_id, session_id, turn_id) with TTL
CREATE TABLE staged_reads (
  tx_id           TEXT PRIMARY KEY,
  principal_id    TEXT NOT NULL,
  session_id      TEXT NOT NULL REFERENCES sessions(session_id),
  turn_id         TEXT NOT NULL,
  branch_id       TEXT NOT NULL REFERENCES branches(branch_id),
  base_snap_id    TEXT NOT NULL REFERENCES snapshots(snap_id),
  predicates_json TEXT NOT NULL, -- [{ "kind":"ContentRead"|"DirListing"|"GlobMatch", "target":"..." }]
  expires_at_ms   INTEGER NOT NULL
);
```

### 1.5 `trace_*` (Strictly Append-Only OpenTelemetry `ES` Linkage — Never Replaces Canonical Stores)
```sql
-- Split into append-only span starts & ends so zero UPDATE statements are ever needed on trace tables.
CREATE TABLE trace_span_starts (
  trace_id        TEXT NOT NULL,     -- 32-hex OTel TraceId
  span_id         TEXT PRIMARY KEY,  -- 16-hex OTel SpanId
  parent_span_id  TEXT,
  name            TEXT NOT NULL,     -- e.g. 'context.send', 'file.splice', 'boxfile.probe', 'app.browser_search'
  kind            TEXT NOT NULL CHECK (kind IN ('INTERNAL','CLIENT','SERVER')),
  start_time_ns   INTEGER NOT NULL,
  hlc_wall_ms     INTEGER NOT NULL,
  hlc_counter     INTEGER NOT NULL,
  -- Typed nullable correlation references into canonical stores
  context_id      TEXT REFERENCES context_streams(context_id),
  context_seq     INTEGER,
  tx_seq          INTEGER REFERENCES tx_log(tx_seq),
  input_snap_id   TEXT REFERENCES snapshots(snap_id),
  tainted_private INTEGER NOT NULL DEFAULT 0 CHECK (tainted_private IN (0, 1)),
  attributes_json TEXT NOT NULL DEFAULT '{}',
  UNIQUE (trace_id, span_id),
  FOREIGN KEY (trace_id, parent_span_id) REFERENCES trace_span_starts(trace_id, span_id)
);

CREATE TABLE trace_span_ends (
  span_id         TEXT PRIMARY KEY REFERENCES trace_span_starts(span_id),
  end_time_ns     INTEGER NOT NULL,
  hlc_wall_ms     INTEGER NOT NULL,
  hlc_counter     INTEGER NOT NULL,
  output_snap_id  TEXT REFERENCES snapshots(snap_id),
  status_code     TEXT NOT NULL CHECK (status_code IN ('UNSET','OK','ERROR')),
  status_message  TEXT,
  attributes_json TEXT NOT NULL DEFAULT '{}'
);

CREATE TABLE trace_span_events (
  event_id        INTEGER PRIMARY KEY AUTOINCREMENT,
  span_id         TEXT NOT NULL REFERENCES trace_span_starts(span_id),
  name            TEXT NOT NULL, -- e.g. 'conflict.scoped_halt', 'competition.winner_adopted', 'gate.blocked_human', 'rewind.eh_fork'
  time_ns         INTEGER NOT NULL,
  hlc_wall_ms     INTEGER NOT NULL,
  hlc_counter     INTEGER NOT NULL,
  attributes_json TEXT NOT NULL DEFAULT '{}'
);
```

---

## 2. Mandatory PDP Security & Integrity Invariants

Enforced centrally inside the Go Host Gateway **`Authorizer` middleware** in Phase 1–3 single-writer SQLite (and mirrored into PostgreSQL `ROLE`/`RLS`/triggers in optional Phase-4 multiuser deployments):

1. **Append-Only History & Secret Isolation**:
   - The Gateway exposes zero `UPDATE`/`DELETE` paths over `file_blobs`, `file_trees`, `snapshots`, `ast_programs`, `source_invocations`, `tx_log`, `domain_compensations`, `context_events`, and `trace_span_*` (enforced additionally via SQLite `BEFORE UPDATE`/`BEFORE DELETE` abort triggers).
   - Secrets reside strictly in OS keychain / process memory (never stored inside SQLite; never passed into `Boxfile` subprocess environments).
2. **Grant Lattice, Segment-Safe Prefixes, Two-Room Isolation & No-Write-Down (`*-property`)**:
   - On every child grant creation (`parent_grant_id IS NOT NULL`), rejects unless `allowed_ops`, `exempt_exec`, `net_domains`, `allowed_endpoints`, `allowed_apps`, and `secret_refs` are subsets of the parent grant, `max_depth <= parent.max_depth - 1`, and for every workspace `wp_scopes[w].mode <= parent.wp_scopes[w].mode` with segment-boundary containment (`parent == "" || child == parent || strings.HasPrefix(child, strings.TrimRight(parent, "/") + "/")`).
   - **Static Two-Room Rule**: If `len(net_domains) > 0`, rejects unless every private workspace (`is_private = 1`) has `mode = 'NONE'`.
   - **No-Write-Down (`*-property`)**: If a grant holds `RO` or `RW` on any private workspace—or attaches to a context with `tainted_private = 1`—rejects any `RW` scope on non-private workspaces (`is_private = 0`).
3. **Monotonic Taint & Typed Egress Gate (`context_streams` & `sessions`)**:
   - SQLite trigger forbids flipping `context_streams.tainted_private` from `1` back to `0` and forbids mutating rows where `archived = 1`.
   - When `context.tainted_private = 1`: rejects (`ErrTaintedEgress` / `ErrTaintedNetworkSwitch`) any raw `net_domains != []`, any `context.send` targeting an endpoint with `data_tier = 'public_only'`, and any app connector invocation targeting an app with `data_tier = 'public_only'`.

---

## 3. Gateway Wire Envelope (JSON-RPC 2.0 Over Local HTTP / Loopback TCP)

```json
{
  "jsonrpc": "2.0",
  "id": 42,
  "method": "tools/call",
  "params": {
    "principal_token": "<opaque_turn_scoped_secret>",
    "op": "cat",
    "base_snap_id": "<uuid>",
    "arguments": { "path": "repo/src/main.ts", "start_line": 1, "end_line": 120 }
  }
}
```

- **Single-Use Execution Tickets**: Before any `Boxfile` command, `curl`, `context.send`, `pkg_registry` request, or external app connector call, the Gateway `Authorizer` validates `principal_token` (`revoked = 0`, `now < expires_at_ms`, `gate_state = 'Ready'`), checks compiled effects + taint + `allowed_endpoints`/`allowed_apps`, and inserts a single-use row in `exec_tickets` consumed atomically by the PEP handler.

---

## 4. Three Wire Protocol Families & Provider Endpoint Mapping

- **Phase-1 MVP Baseline**: **DeepSeek Official API** (OpenAI-compatible wire, registered in `meta_endpoints` with explicit `data_tier`).
- **Extended Presets (Configurable `base_url` + Custom Port)**: **OpenRouter**, **OpenCode**, **Volcengine (Ark)**, OpenAI, Anthropic, Google Gemini, Kimi, GLM, Hunyuan, and local **Ollama** (user-configurable port, e.g. `http://127.0.0.1:11454/v1`, `data_tier = 'local_only'`). *(Alibaba Cloud / DashScope excluded.)*

| Canonical `context` Concept | OpenAI API Family (`Chat` Compat / `Responses` — DeepSeek MVP, OpenRouter, OpenCode, Volcengine, Ollama, Kimi/GLM/HY) | Anthropic (`Messages API`) | Google Gemini (`generateContent`) |
|---|---|---|---|
| **`Preset.system_prompt`** | `instructions` (Responses) / `system` message (Chat) | Top-level `system` (+ `cache_control`) | `systemInstruction` |
| **`Preset.tool_defs[]`** | `tools[].{type:"function", name, description, parameters}` | `tools[].{name, description, input_schema}` (+ `cache_control`) | `tools[].functionDeclarations[].{name, description, parametersJsonSchema}` |
| **`Preset.edit_lowering_adapter`** | Model-matched (`apply_patch_v1` for Codex; `str_replace_editor` / `kimi_stale_guarded` / vendor schema for DeepSeek/Kimi/GLM/HY) $\to$ `file.line_replace`/`file.splice + fs.bind` | `verbatim_replace` (`str_replace`/`Edit`) $\to$ `file.line_replace`/`file.splice + fs.bind` | Model-matched literal `replace` adapter $\to$ `file.line_replace`/`file.splice + fs.bind` |
| **`model_spec.thinking_effort`** | `reasoning: { effort }` / vendor reasoning toggle | `output_config: { effort }` / `thinking: { type, budget_tokens }` | `generationConfig.thinkingConfig: { thinkingLevel / thinkingBudget }` |
| **`canonical_blocks: text`** | `output_text` / `input_text` | `{ type: "text", text }` | `{ text }` |
| **`canonical_blocks: tool_call`** | `function_call { call_id, name, arguments }` | `{ type: "tool_use", id, name, input }` | `{ functionCall: { id?, name, args } }` |
| **`canonical_blocks: tool_result`** | `function_call_output { call_id, output }` | `{ type: "tool_result", tool_use_id, content, is_error }` | `{ functionResponse: { id?, name, response } }` |
| **`provider_opaque_blocks`** *(same-provider replay only; stripped on cross-provider switch)* | `reasoning { id, encrypted_content, summary }` (or vendor `reasoning_content` within tool loop) | `{ type: "thinking", thinking, signature }` / `redacted_thinking` | `{ thought: true, text?, thoughtSignature }` |
| **Prompt Cache Strategy** | Automatic prefix caching (stable prefix `1..K`) | Explicit `cache_control: { type: "ephemeral" }` on `Preset` + tail breakpoint | Implicit prefix caching / explicit `cachedContent` |
