# Core Data Schema & Interface Contracts

> **Module Boundary**
> - **Owns**: Language-agnostic **single-writer embedded SQLite (WAL)** physical DDL (`meta_*`, `file_*`, `snapshots`, `branches`, `workspace_copy_mounts`, `ast_programs`, `source_invocations`, `tx_log`, `domain_compensations`, `derived_views`, `context_*`, `session_grants`, `sessions`, `session_entries`, `turn_tokens`, `exec_tickets`, `staged_reads`, `trace_*`) + executable append-only/taint triggers & indexes, Host Gateway **`Authorizer` PDP invariants**, Gateway JSON-RPC 2.0 wire envelopes (CSRF/Host-Origin hardened), append-only OpenTelemetry **`trace` (`Events & Spans`)** tables, and the **Provider Adapter Wire Matrix**.
> - **Design Principle**: Implementation language is uncoupled—**this schema and contract surface is the single source of truth** across the nine concepts ([`docs/README.md`](../README.md)).
> - **Single-Writer SQLite (Phase 1–3) vs. Optional PostgreSQL (Phase 4)**: Embedded SQLite in WAL mode is the primary Phase 1–3 local store (`PRAGMA synchronous = NORMAL` default; `FULL` optional for power-loss durability; SQLite WAL is engine crash recovery only, never application `execution_history`). Secrets are **never** stored in SQLite—they reside strictly in the OS keychain / Gateway process memory. Optional Phase-4 multiuser deployments map these exact tables onto PostgreSQL schemas with `ROLE`/`RLS`/`SECURITY DEFINER`.

---

## 1. SQLite (WAL) Primary Physical Schema

```sql
PRAGMA foreign_keys = ON;
PRAGMA journal_mode = WAL;
PRAGMA synchronous = NORMAL; -- Switch to FULL when power-loss durability is required
PRAGMA busy_timeout = 5000;
```

### 1.1 `meta_*` (Admin / Human Meta Plane Only — Unreachable from Agent Tools)
```sql
CREATE TABLE meta_workspaces (
  wp_id               TEXT PRIMARY KEY, -- UUIDv7 / canonical UUID text
  name                TEXT NOT NULL UNIQUE,
  workspace_kind      TEXT NOT NULL DEFAULT 'standard'
                      CHECK (workspace_kind IN ('standard','quarantine','skills')),
  is_private          INTEGER NOT NULL DEFAULT 1 CHECK (is_private IN (0, 1)),
  boxfile_toml        TEXT NOT NULL, -- Sole runtime Boxfile policy (repo reassay.box.toml is never auto-trusted)
  created_hlc_wall_ms INTEGER NOT NULL,
  created_hlc_counter INTEGER NOT NULL
);

-- IDE-style two-tree mapping: OS directory tree (host_path) <-> Workspace directory tree (mount_path).
-- Workspaces can be opened multiple times; fs_1 / fs_2 may point to the same, different, or nested OS directories.
-- Hard invariants enforced at registration:
--   (1) No host_path in an is_private=0 workspace may equal, contain, or be contained by any is_private=1 root.
--   (2) host_path is canonicalized via OS realpath (case-folded on Windows/macOS) and cannot resolve inside .git/.reassay.
CREATE TABLE meta_workspace_roots (
  wp_id               TEXT NOT NULL REFERENCES meta_workspaces(wp_id),
  mount_path          TEXT NOT NULL, -- Unique canonical relative mount path, e.g. 'project_name/fs_1'
  host_path           TEXT NOT NULL, -- Canonical OS directory path
  mount_mode          TEXT NOT NULL DEFAULT 'live' CHECK (mount_mode IN ('live', 'copy')),
  last_synced_snap_id TEXT,          -- Persisted watermark for crash-safe materialization & startup snapshot diff
  PRIMARY KEY (wp_id, mount_path)
);

-- Immutable versioned Presets (enforced append-only by trigger; never UPDATE in place)
CREATE TABLE meta_presets (
  preset_id             TEXT PRIMARY KEY,
  name                  TEXT NOT NULL UNIQUE,
  system_prompt         TEXT NOT NULL,
  tool_defs_json        TEXT NOT NULL, -- Canonical MCP-compatible JSON array
  edit_lowering_adapter TEXT NOT NULL, -- e.g. 'verbatim_replace' | 'apply_patch_v1' | 'str_replace_editor' | 'kimi_stale_guarded'
  created_at_ms         INTEGER NOT NULL
);

-- Registered LLM inference endpoints (separate from raw curl net_domains; modeled after Pi/OpenCode adapters)
-- Secrets live strictly in OS keychain / process memory, referenced only by opaque secret_ref name.
CREATE TABLE meta_endpoints (
  endpoint_id   TEXT PRIMARY KEY, -- e.g. 'deepseek-official', 'openrouter', 'opencode', 'volcengine', 'ollama-local'
  wire_protocol TEXT NOT NULL CHECK (wire_protocol IN (
                  'openai_chat','openai_responses','anthropic_messages','gemini_generate_content','custom_adapter'
                )),
  base_url      TEXT NOT NULL,    -- Supports custom host:port, e.g. 'http://127.0.0.1:11454/v1'
  data_tier     TEXT NOT NULL CHECK (data_tier IN ('local_only','private_approved','public_only')),
  secret_ref    TEXT,             -- Bound strictly to this endpoint_id; never caller-routable to curl
  enabled       INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1))
);

-- Registered external apps & software surfaces (MCP, future desktop/SaaS apps; browser remains uncertain/open)
CREATE TABLE meta_app_connectors (
  app_id          TEXT PRIMARY KEY, -- e.g. 'local-docs', 'future-mcp-linear'
  app_kind        TEXT NOT NULL CHECK (app_kind IN ('browser_search','mcp','desktop_app','saas_api')),
  data_tier       TEXT NOT NULL CHECK (data_tier IN ('local_only','private_approved','public_only')),
  access_mode     TEXT NOT NULL CHECK (access_mode IN ('read_only','mutating')),
  config_json     TEXT NOT NULL DEFAULT '{}',
  secret_ref      TEXT,             -- Bound strictly to this app_id
  enabled         INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0, 1))
);
```

### 1.2 `file_*`, Merkle `snapshots`, `branches`, `workspace_copy_mounts` & `execution_history`
```sql
-- [Snapshot Storage] Metadata index for write-once on-disk CAS blobs (<data_dir>/blobs/aa/bb/<sha>; zstd deferred).
-- Zero paths, zero read locks, never externally addressable by raw blob_sha256 (Anti-CAS-Oracle rule).
-- Physical purge uses mark-and-sweep reachability across all remaining file_trees (never breaks cross-workspace sharing).
CREATE TABLE file_blobs (
  blob_sha256         BLOB PRIMARY KEY CHECK (typeof(blob_sha256) = 'blob' AND length(blob_sha256) = 32),
  raw_size            INTEGER NOT NULL CHECK (raw_size >= 0),
  stored_size         INTEGER NOT NULL CHECK (stored_size >= 0),
  compression         TEXT NOT NULL DEFAULT 'none' CHECK (compression IN ('none','zstd')),
  created_hlc_wall_ms INTEGER NOT NULL,
  created_hlc_counter INTEGER NOT NULL,
  CHECK (compression != 'none' OR raw_size = stored_size)
);

-- Content-addressed Merkle directory trees (~2 KB/edit; O(1) structural sharing).
-- entries_json maps single path segment -> { "type":"file","sha256":"<hex>","exec":bool } | { "type":"dir","tree_sha256":"<hex>" }
-- CANONICAL SERIALIZATION (required for Git tree OID round-trip, research/storage_history.md item 1):
-- entries_json MUST be emitted with keys sorted by Git's tree-entry rule — directories sort AS IF the segment
-- had a trailing '/' (go-git treeEntrySortName) — and tree_sha256 is computed over exactly those bytes.
-- An unordered map would make tree_sha256 unable to ever equal a Git tree OID, breaking import/export_to_git.
CREATE TABLE file_trees (
  tree_sha256  BLOB PRIMARY KEY CHECK (typeof(tree_sha256) = 'blob' AND length(tree_sha256) = 32),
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
  parent_branch_id TEXT,
  fork_snap_id     TEXT NOT NULL,
  head_snap_id     TEXT NOT NULL,
  version_seq      INTEGER NOT NULL DEFAULT 0,
  UNIQUE (wp_id, branch_id),
  FOREIGN KEY (wp_id, parent_branch_id) REFERENCES branches(wp_id, branch_id),
  FOREIGN KEY (wp_id, fork_snap_id)     REFERENCES snapshots(wp_id, snap_id),
  FOREIGN KEY (wp_id, head_snap_id)     REFERENCES snapshots(wp_id, snap_id)
);

-- Run-Plane table for dynamic history.fork copy mounts (agents/sessions never mutate Admin meta_workspace_roots)
CREATE TABLE workspace_copy_mounts (
  copy_id               TEXT PRIMARY KEY,
  wp_id                 TEXT NOT NULL REFERENCES meta_workspaces(wp_id),
  mount_path            TEXT NOT NULL, -- Unique virtual mount path for isolated copy
  branch_id             TEXT NOT NULL,
  source_snap_id        TEXT NOT NULL,
  created_by_session_id TEXT,
  created_hlc_wall_ms   INTEGER NOT NULL,
  created_hlc_counter   INTEGER NOT NULL,
  UNIQUE (wp_id, mount_path),
  FOREIGN KEY (wp_id, branch_id)      REFERENCES branches(wp_id, branch_id),
  FOREIGN KEY (wp_id, source_snap_id) REFERENCES snapshots(wp_id, snap_id)
);

-- [Lean 2-Table AST Storage] Deduplicated canonical AST + exact raw invocation ledger.
CREATE TABLE ast_programs (
  ast_sha256         BLOB PRIMARY KEY CHECK (typeof(ast_sha256) = 'blob' AND length(ast_sha256) = 32),
  grammar_version    TEXT NOT NULL, -- e.g. 'reassay-sh-v1'
  compiler_version   TEXT NOT NULL,
  canonical_ast_json TEXT NOT NULL, -- Deterministic RFC 8785 JCS AST snapshot
  max_op_class       INTEGER NOT NULL CHECK (max_op_class BETWEEN 0 AND 4),
  is_reversible      INTEGER NOT NULL CHECK (is_reversible IN (0, 1))
);

CREATE TABLE source_invocations (
  invocation_id      TEXT PRIMARY KEY,
  wp_id              TEXT REFERENCES meta_workspaces(wp_id),
  session_id         TEXT, -- Attribution for rejected constructs & Class-0 reads
  principal_id       TEXT NOT NULL,
  ast_sha256         BLOB REFERENCES ast_programs(ast_sha256),
  raw_source_text    TEXT NOT NULL,
  cwd                TEXT NOT NULL,
  scope_hash         BLOB NOT NULL CHECK (typeof(scope_hash) = 'blob' AND length(scope_hash) = 32),
  compile_status     TEXT NOT NULL CHECK (compile_status IN ('OK','SYNTAX_ERR','FORBIDDEN_CONSTRUCT','TYPE_ERR')),
  compile_error_json TEXT,
  hlc_wall_ms        INTEGER NOT NULL,
  hlc_counter        INTEGER NOT NULL,
  CHECK (
    (compile_status = 'OK'  AND ast_sha256 IS NOT NULL AND compile_error_json IS NULL) OR
    (compile_status != 'OK' AND ast_sha256 IS NULL     AND compile_error_json IS NOT NULL)
  )
);

-- [execution_history — Generalized Tape] Append-only forward + 3-primitive CAS compensation ledger.
-- One tx_log row per committed batch (invocation_ids_json holds all batched invocation IDs).
-- Central 2-tuple HLC establishes strict canonical actual committed order across the system.
CREATE TABLE tx_log (
  tx_seq                INTEGER PRIMARY KEY AUTOINCREMENT,
  wp_id                 TEXT NOT NULL REFERENCES meta_workspaces(wp_id),
  branch_id             TEXT NOT NULL,
  base_snap_id          TEXT NOT NULL,
  new_snap_id           TEXT NOT NULL,
  writer_principal      TEXT NOT NULL, -- e.g. session principal or 'host_external' for IDE drift snapshots
  invocation_ids_json   TEXT NOT NULL DEFAULT '[]', -- JSON array of source_invocations.invocation_id
  read_set_json         TEXT NOT NULL DEFAULT '[]', -- Canonical OS-path typed predicates
  write_set_json        TEXT NOT NULL DEFAULT '[]', -- Canonical OS written paths + op kind
  forward_ops_json      TEXT NOT NULL DEFAULT '[]', -- Compiled Tier-1 fs_* forward steps
  compensation_ops_json TEXT NOT NULL DEFAULT '[]', -- comp.rebind_path (file/dir) / comp.set_dir / comp.set_branch_head
  descriptor_json       TEXT,                       -- Required when is_reversible = 0 (history.record_irreversible)
  is_reversible         INTEGER NOT NULL DEFAULT 1 CHECK (is_reversible IN (0, 1)),
  hlc_wall_ms           INTEGER NOT NULL,
  hlc_counter           INTEGER NOT NULL,
  UNIQUE (hlc_wall_ms, hlc_counter),
  FOREIGN KEY (wp_id, branch_id)    REFERENCES branches(wp_id, branch_id),
  FOREIGN KEY (wp_id, base_snap_id) REFERENCES snapshots(wp_id, snap_id),
  FOREIGN KEY (wp_id, new_snap_id)  REFERENCES snapshots(wp_id, snap_id),
  CHECK (
    (is_reversible = 1 AND descriptor_json IS NULL) OR
    (is_reversible = 0 AND new_snap_id = base_snap_id AND compensation_ops_json = '[]' AND descriptor_json IS NOT NULL)
  )
);

-- Prevent silent history divergence on reversible commits for the same branch
CREATE UNIQUE INDEX uq_tx_log_reversible_base
  ON tx_log(branch_id, base_snap_id)
  WHERE is_reversible = 1;

-- Minimal compensation ledger for workspace / context / workflow / experiment metadata changes
CREATE TABLE domain_compensations (
  comp_seq          INTEGER PRIMARY KEY AUTOINCREMENT,
  domain            TEXT NOT NULL CHECK (domain IN ('workspace','context','workflow','experiment')),
  entity_id         TEXT NOT NULL,
  linked_tx_seq     INTEGER REFERENCES tx_log(tx_seq),
  writer_principal  TEXT NOT NULL,
  comp_op           TEXT NOT NULL, -- comp.restore_workspace_scope | comp.select_context_prefix | comp.restore_workflow_state | comp.supersede_record
  prior_state_json  TEXT NOT NULL,
  hlc_wall_ms       INTEGER NOT NULL,
  hlc_counter       INTEGER NOT NULL,
  UNIQUE (hlc_wall_ms, hlc_counter)
);

-- DEFERRED OUT OF PHASE 1 (research/storage_history.md items 11+22): Jujutsu's op-log model supersedes
-- History-adjusting semantics with a real correctness story (no-op nodes, divergence, rewrite-as-new-operation
-- without UB). The replacement is a READ-TIME projection over tx_log — no table, no DDL freeze.
-- Kept below as historical reference only; do NOT implement in Phase 1. If ever revived: adopting a view MUST
-- assert branches.head_snap_id == derived_views.base_snap_id inside BEGIN IMMEDIATE.
CREATE TABLE derived_views (
  view_id           TEXT PRIMARY KEY,
  wp_id             TEXT NOT NULL REFERENCES meta_workspaces(wp_id),
  base_branch_id    TEXT NOT NULL,
  base_snap_id      TEXT NOT NULL,
  derived_snap_id   TEXT NOT NULL,
  plan_json         TEXT NOT NULL,
  status            TEXT NOT NULL CHECK (status IN ('ACTIVE','DISCARDED','ADOPTED')),
  hlc_wall_ms       INTEGER NOT NULL,
  hlc_counter       INTEGER NOT NULL,
  FOREIGN KEY (wp_id, base_branch_id)  REFERENCES branches(wp_id, branch_id),
  FOREIGN KEY (wp_id, base_snap_id)    REFERENCES snapshots(wp_id, snap_id),
  FOREIGN KEY (wp_id, derived_snap_id) REFERENCES snapshots(wp_id, snap_id)
);
```

### 1.3 `context_*` (Model-Facing Projection + Anti-Double-Billing Reservations; All Traceability Owned by `execution_history`)

-- Stack pin (docs/session.md): context accumulates; **reuse** = sync pointers to the same
-- context_id when not storing a separate copy; **session** is the storage of context
-- (sessions.active_context_id). At most one live append binder/lease per context_id.
```sql
CREATE TABLE context_streams (
  context_id          TEXT PRIMARY KEY,
  preset_id           TEXT NOT NULL REFERENCES meta_presets(preset_id),
  parent_context_id   TEXT REFERENCES context_streams(context_id),
  parent_prefix_seq   INTEGER,
  archived            INTEGER NOT NULL DEFAULT 0 CHECK (archived IN (0, 1)),
  tainted_private     INTEGER NOT NULL DEFAULT 0 CHECK (tainted_private IN (0, 1)), -- Monotonic: 0 -> 1 only
  active_lease        TEXT,    -- Current single-writer principal_id
  lease_epoch         INTEGER NOT NULL DEFAULT 0, -- Monotonic fencing epoch against zombie writers
  lease_expires_at_ms INTEGER, -- Bounded TTL ceiling (prevents unbounded deadlocks)
  current_seq         INTEGER NOT NULL DEFAULT 0,
  FOREIGN KEY (parent_context_id, parent_prefix_seq) REFERENCES context_events(context_id, seq)
);

CREATE TABLE context_events (
  context_id                  TEXT NOT NULL REFERENCES context_streams(context_id),
  seq                         INTEGER NOT NULL CHECK (seq >= 1),
  writer_principal            TEXT NOT NULL,
  role                        TEXT NOT NULL CHECK (role IN ('user','assistant','tool','system_summary')),
  -- Exact adapter+endpoint+model provenance tag (prevents corrupting opaque blocks across OpenAI-compat providers)
  opaque_origin_tag           TEXT, -- e.g. 'deepseek-official:openai_chat:deepseek-reasoner'
  model_spec_json             TEXT, -- { provider, endpoint_id, model_id, reasoning_config }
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
  UNIQUE (context_id, idempotency_key),
  CHECK (provider_opaque_blocks_json = '[]' OR opaque_origin_tag IS NOT NULL)
);

-- Pre-egress reservation preventing concurrent duplicate LLM billing before context.send response arrives.
-- Uses reservation_id PK + partial unique index so FAILED sends never brick (context_id, expected_seq).
-- Startup recovery moves orphaned IN_FLIGHT rows to UNKNOWN_INTERRUPTED + WaitingHuman (never silent auto-retry).
-- UNKNOWN_INTERRUPTED stays INSIDE the partial index: an in-doubt send must block (context_id, expected_seq)
-- until a human resolves it — letting it escape the predicate would permit a duplicate in-flight send (double-bill).
CREATE TABLE context_send_reservations (
  reservation_id   TEXT PRIMARY KEY,
  context_id       TEXT NOT NULL REFERENCES context_streams(context_id),
  expected_seq     INTEGER NOT NULL,
  idempotency_key  TEXT NOT NULL,
  payload_jcs_sha256 TEXT NOT NULL,  -- RFC 8785 JCS fingerprint of the exact outbound request body (model, blocks, params)
  principal_id     TEXT NOT NULL,
  endpoint_id      TEXT NOT NULL REFERENCES meta_endpoints(endpoint_id),
  status           TEXT NOT NULL CHECK (status IN ('IN_FLIGHT','COMMITTED','FAILED','UNKNOWN_INTERRUPTED')),
  created_at_ms    INTEGER NOT NULL,
  expires_at_ms    INTEGER NOT NULL,
  UNIQUE (context_id, idempotency_key)
);

CREATE UNIQUE INDEX uq_ctx_send_active
  ON context_send_reservations(context_id, expected_seq)
  WHERE status IN ('IN_FLIGHT', 'COMMITTED', 'UNKNOWN_INTERRUPTED');

-- Soundness note (TLA+ spec/SendReservations.tla, 26 configs TLC-verified): the anti-double-billing property is
-- SIMULTANEITY, not sequence — two egress-permitting claims on one seq never live AT ONCE; sequential claims are
-- legal (IN_FLIGHT -> FAILED frees the seq, a retry row then legitimately reaches IN_FLIGHT). Retry progress
-- additionally assumes a crashed sender is eventually restarted (FairSpec assumption, documented in spec/README.md).
-- Retry semantics (spec, enforced at the Gateway layer):
-- * Retry-with-same-idempotency_key = REPLAY of the stored outcome: the table-level UNIQUE(context_id, idempotency_key)
--   forbids re-insert; the Gateway looks up the existing row and returns its recorded result (or its still-pending status).
--   A retry whose payload_jcs_sha256 differs from the stored fingerprint is rejected (ErrIdempotencyPayloadMismatch).
-- * UNKNOWN_INTERRUPTED resolution is human-gated (WaitingHuman): mark FAILED (frees the seq) or confirm COMMITTED
--   after reconciling with the provider — never auto-retry an in-doubt egress.
-- * Lease discipline for long streams: the sender renews expires_at_ms while the response streams; a sweeper moves
--   expired IN_FLIGHT rows to UNKNOWN_INTERRUPTED (+ WaitingHuman) — same rule as startup recovery.
```

### 1.4 `run` State (Immutable Authority Grants, Vertical Session Tree, Turn Tokens, Exec Tickets, Typed Staged Reads)

-- Agent = process (docs/session.md §0, docs/agent_comm.md): equipped session_id is the agent id for v1
-- (grant + config + address book). parent_session_id = agent process tree (halt/revoke cascade).
-- session_grants / max_depth / parent_grant_id = **reserved substrate**; attenuation algebra pending
-- docs/authority.md survey (monotonic-downward-only named family until then).
-- RESERVED (unscheduled): agent_address_book(owner_session_id, peer_session_id, scope?, added_by, hlc, …)
--   — per-agent address book; send gate checks sender's book only. See docs/agent_comm.md.
```sql
-- Immutable grants (enforced append-only by trigger; always mint a new grant_id rather than mutating)
CREATE TABLE session_grants (
  grant_id               TEXT PRIMARY KEY,
  parent_grant_id        TEXT REFERENCES session_grants(grant_id), -- Reserved: process-tree grant parent; reinterpret after authority survey
  allowed_ops_json       TEXT NOT NULL,          -- JSON string array subset of canonical Sigma_all (fs_*, etc.)
  exempt_exec_json       TEXT NOT NULL DEFAULT '[]',
  -- { "<wp_id>": { "mode": "NONE" | "RO" | "RW", "path_prefixes": ["repo/src/parser/"] } }
  wp_scopes_json         TEXT NOT NULL,
  net_domains_json       TEXT NOT NULL DEFAULT '[]', -- Raw curl domains only (must be [] if private RO/RW or tainted)
  allowed_endpoints_json TEXT NOT NULL DEFAULT '[]', -- Approved meta_endpoints.endpoint_id list
  allowed_apps_json      TEXT NOT NULL DEFAULT '[]', -- Approved [{ "app_id", "access_mode": "read_only"|"mutating" }]
  -- RESERVED app_id class: 'computer' with tiers { browser, vm } (host permanently unallocated); scope { tier, display_id, window_allowlist }. See docs/computer_use.md §2. Unusable until scheduled.
  secret_refs_json       TEXT NOT NULL DEFAULT '[]',
  max_depth              INTEGER NOT NULL CHECK (max_depth >= 0) -- Reserved attenuation depth; PDP pick pending authority survey
);

CREATE TABLE sessions (
  session_id         TEXT PRIMARY KEY, -- v1 agent id when equipped (process); also context storage handle
  parent_session_id  TEXT REFERENCES sessions(session_id), -- Agent process tree (cascading halt/revocation); NOT history/Time Tree lineage
  concurrency_mode   TEXT NOT NULL DEFAULT 'reversible_first'
                     CHECK (concurrency_mode IN ('reversible_first','history_adjusting')),
  task_contract_json TEXT, -- Explicit semantic task instruction & acceptance contract for delegated work
  wp_id              TEXT NOT NULL REFERENCES meta_workspaces(wp_id),
  active_context_id  TEXT NOT NULL REFERENCES context_streams(context_id), -- Session stores context (rebind on /compact)
  branch_id          TEXT NOT NULL,
  grant_id           TEXT NOT NULL REFERENCES session_grants(grant_id),
  tainted_private    INTEGER NOT NULL DEFAULT 0 CHECK (tainted_private IN (0, 1)), -- Monotonic: 0 -> 1 only
  wait_state         TEXT NOT NULL CHECK (wait_state IN ('Ready','WaitingTool','WaitingHuman','Stopped')),
  active_turn_id     TEXT, -- Enforces single active turn per session & crash-recovery linkage for WaitingTool
  wait_reason_json   TEXT,
  model_spec_json    TEXT NOT NULL, -- { provider, endpoint_id, model_id, reasoning_config } (per-model adapted) — agent open config
  FOREIGN KEY (wp_id, branch_id) REFERENCES branches(wp_id, branch_id)
);

-- C1 virtual session: append-only pointer/state list. No event payload lives here.
-- kind=archived needs no context_id. No canonical context event is created or removed.
CREATE TABLE session_entries (
  session_id      TEXT NOT NULL REFERENCES sessions(session_id),
  session_seq     INTEGER NOT NULL CHECK (session_seq >= 1),
  context_id      TEXT REFERENCES context_streams(context_id),
  from_seq        INTEGER, -- inclusive lower bound within context_id when present
  to_seq          INTEGER, -- inclusive upper bound within context_id when present
  kind            TEXT NOT NULL CHECK (kind IN ('active','compacted','forked','referenced','archived')),
  label           TEXT,
  created_at_ms   INTEGER NOT NULL CHECK (created_at_ms >= 0),
  provenance_json TEXT NOT NULL DEFAULT '{}' CHECK (json_valid(provenance_json)),
  PRIMARY KEY (session_id, session_seq),
  CHECK (from_seq IS NULL OR from_seq >= 1),
  CHECK (to_seq IS NULL OR to_seq >= 1),
  CHECK (from_seq IS NULL OR to_seq IS NULL OR from_seq <= to_seq),
  CHECK (kind = 'archived' OR context_id IS NOT NULL),
  CHECK (context_id IS NOT NULL OR (from_seq IS NULL AND to_seq IS NULL))
);

CREATE TABLE turn_tokens (
  token_sha256  BLOB PRIMARY KEY CHECK (typeof(token_sha256) = 'blob' AND length(token_sha256) = 32),
  principal_id  TEXT NOT NULL,
  session_id    TEXT NOT NULL REFERENCES sessions(session_id),
  grant_id      TEXT NOT NULL REFERENCES session_grants(grant_id),
  turn_id       TEXT NOT NULL,
  expires_at_ms INTEGER NOT NULL,
  revoked       INTEGER NOT NULL DEFAULT 0 CHECK (revoked IN (0, 1)),
  UNIQUE (token_sha256, grant_id, turn_id)
);

-- Single-use short-TTL execution tickets for Boxfile, context.send, pkg_registry, curl, and external apps
CREATE TABLE exec_tickets (
  ticket_id     TEXT PRIMARY KEY,
  token_sha256  BLOB NOT NULL CHECK (typeof(token_sha256) = 'blob' AND length(token_sha256) = 32),
  grant_id      TEXT NOT NULL,
  turn_id       TEXT NOT NULL,
  op            TEXT NOT NULL, -- Canonical Sigma_all operator name (e.g. 'fs_cat', 'context.send', 'boxfile.run_probe')
  args_sha256   BLOB NOT NULL CHECK (typeof(args_sha256) = 'blob' AND length(args_sha256) = 32), -- JCS over rewritten concrete args
  expires_at_ms INTEGER NOT NULL,
  consumed      INTEGER NOT NULL DEFAULT 0 CHECK (consumed IN (0, 1)),
  FOREIGN KEY (token_sha256, grant_id, turn_id) REFERENCES turn_tokens(token_sha256, grant_id, turn_id)
);

-- Typed Phase-1 ReadSet predicates scoped to (principal_id, session_id, turn_id); bound to turn lifetime (fail closed if missing)
CREATE TABLE staged_reads (
  tx_id           TEXT PRIMARY KEY,
  wp_id           TEXT NOT NULL REFERENCES meta_workspaces(wp_id),
  principal_id    TEXT NOT NULL,
  session_id      TEXT NOT NULL REFERENCES sessions(session_id),
  turn_id         TEXT NOT NULL,
  branch_id       TEXT NOT NULL,
  base_snap_id    TEXT NOT NULL,
  predicates_json TEXT NOT NULL, -- [{ "kind":"ContentRead"|"DirListing"|"GlobMatch", "os_path":"..." }]
  expires_at_ms   INTEGER NOT NULL,
  FOREIGN KEY (wp_id, branch_id)    REFERENCES branches(wp_id, branch_id),
  FOREIGN KEY (wp_id, base_snap_id) REFERENCES snapshots(wp_id, snap_id)
);
```

### 1.5 `trace_*` (Strictly Append-Only OpenTelemetry `ES` Linkage — Never Replaces Canonical Stores)
```sql
-- Split into append-only span starts & ends so zero UPDATE statements are ever needed on trace tables.
CREATE TABLE trace_span_starts (
  trace_id        TEXT NOT NULL,     -- 32-hex OTel TraceId
  span_id         TEXT PRIMARY KEY,  -- 16-hex OTel SpanId
  parent_span_id  TEXT,
  name            TEXT NOT NULL,     -- e.g. 'context.send', 'fs_sed', 'boxfile.run_probe', 'app.mcp_call'
  kind            TEXT NOT NULL CHECK (kind IN ('INTERNAL','CLIENT','SERVER')),
  start_time_ns   INTEGER NOT NULL,
  hlc_wall_ms     INTEGER NOT NULL,
  hlc_counter     INTEGER NOT NULL,
  -- Typed nullable correlation references into canonical stores
  session_id      TEXT REFERENCES sessions(session_id),
  branch_id       TEXT REFERENCES branches(branch_id),
  invocation_id   TEXT REFERENCES source_invocations(invocation_id),
  context_id      TEXT REFERENCES context_streams(context_id),
  context_seq     INTEGER,
  tx_seq          INTEGER REFERENCES tx_log(tx_seq),
  input_snap_id   TEXT REFERENCES snapshots(snap_id),
  tainted_private INTEGER NOT NULL DEFAULT 0 CHECK (tainted_private IN (0, 1)),
  attributes_json TEXT NOT NULL DEFAULT '{}',
  UNIQUE (trace_id, span_id),
  FOREIGN KEY (trace_id, parent_span_id) REFERENCES trace_span_starts(trace_id, span_id),
  FOREIGN KEY (context_id, context_seq)  REFERENCES context_events(context_id, seq)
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
  name            TEXT NOT NULL, -- e.g. 'conflict.scoped_halt', 'state.waiting_human', 'gate.irreversible_wait_timeout', 'rewind.history_fork'
  -- RESERVED namespace: 'computer.*' (computer-use plane; see docs/computer_use.md — design-pinned, unscheduled). No producer may emit 'computer.*' spans until that spec is scheduled.
  -- RESERVED namespaces: 'workflow.*' (orchestrator/run/signal spans) and 'experiment.*' (run/oracle spans) — see docs/workflow.md and docs/experiment.md (designed 2026-12-02, Phase 4). No producer may emit these until scheduled.
  -- RESERVED: 'agent.delegate' / 'agent.return' / 'agent.address_book.*' (vertical handoff + address book gate; see docs/agent_comm.md). Unscheduled.
  time_ns         INTEGER NOT NULL,
  hlc_wall_ms     INTEGER NOT NULL,
  hlc_counter     INTEGER NOT NULL,
  attributes_json TEXT NOT NULL DEFAULT '{}'
);
```

### 1.6 Mandatory Integrity Triggers & Hot-Path Indexes
```sql
-- Append-only enforcement triggers (representative set; Phase-0 migration covers all immutable tables)
CREATE TRIGGER trg_no_upd_tx_log BEFORE UPDATE ON tx_log BEGIN SELECT RAISE(ABORT, 'tx_log is append-only'); END;
CREATE TRIGGER trg_no_del_tx_log BEFORE DELETE ON tx_log BEGIN SELECT RAISE(ABORT, 'tx_log is append-only'); END;
CREATE TRIGGER trg_no_upd_ctx_events BEFORE UPDATE ON context_events BEGIN SELECT RAISE(ABORT, 'context_events is append-only'); END;
CREATE TRIGGER trg_no_del_ctx_events BEFORE DELETE ON context_events BEGIN SELECT RAISE(ABORT, 'context_events is append-only'); END;
CREATE TRIGGER trg_no_upd_session_entries BEFORE UPDATE ON session_entries BEGIN SELECT RAISE(ABORT, 'session_entries is append-only'); END;
CREATE TRIGGER trg_no_del_session_entries BEFORE DELETE ON session_entries BEGIN SELECT RAISE(ABORT, 'session_entries is append-only'); END;
CREATE TRIGGER trg_no_upd_grants BEFORE UPDATE ON session_grants BEGIN SELECT RAISE(ABORT, 'session_grants is immutable'); END;
CREATE TRIGGER trg_no_del_grants BEFORE DELETE ON session_grants BEGIN SELECT RAISE(ABORT, 'session_grants is immutable'); END;
CREATE TRIGGER trg_no_upd_presets BEFORE UPDATE ON meta_presets BEGIN SELECT RAISE(ABORT, 'meta_presets is immutable'); END;
CREATE TRIGGER trg_no_del_presets BEFORE DELETE ON meta_presets BEGIN SELECT RAISE(ABORT, 'meta_presets is immutable'); END;
CREATE TRIGGER trg_no_upd_trace_starts BEFORE UPDATE ON trace_span_starts BEGIN SELECT RAISE(ABORT, 'trace is append-only'); END;
CREATE TRIGGER trg_no_del_trace_starts BEFORE DELETE ON trace_span_starts BEGIN SELECT RAISE(ABORT, 'trace is append-only'); END;
CREATE TRIGGER trg_no_upd_trace_ends BEFORE UPDATE ON trace_span_ends BEGIN SELECT RAISE(ABORT, 'trace is append-only'); END;
CREATE TRIGGER trg_no_del_trace_ends BEFORE DELETE ON trace_span_ends BEGIN SELECT RAISE(ABORT, 'trace is append-only'); END;
CREATE TRIGGER trg_no_upd_trace_events BEFORE UPDATE ON trace_span_events BEGIN SELECT RAISE(ABORT, 'trace is append-only'); END;
CREATE TRIGGER trg_no_del_trace_events BEFORE DELETE ON trace_span_events BEGIN SELECT RAISE(ABORT, 'trace is append-only'); END;

-- Monotonic taint & archived-context protection
CREATE TRIGGER trg_ctx_monotonic_taint BEFORE UPDATE ON context_streams
WHEN OLD.tainted_private = 1 AND NEW.tainted_private = 0
BEGIN SELECT RAISE(ABORT, 'tainted_private is monotonic'); END;

CREATE TRIGGER trg_session_monotonic_taint BEFORE UPDATE ON sessions
WHEN OLD.tainted_private = 1 AND NEW.tainted_private = 0
BEGIN SELECT RAISE(ABORT, 'session tainted_private is monotonic'); END;

CREATE TRIGGER trg_ctx_archived_no_upd BEFORE UPDATE ON context_streams
WHEN OLD.archived = 1
BEGIN SELECT RAISE(ABORT, 'archived context_stream is immutable'); END;

CREATE TRIGGER trg_ctx_archived_no_event BEFORE INSERT ON context_events
WHEN (SELECT archived FROM context_streams WHERE context_id = NEW.context_id) = 1
BEGIN SELECT RAISE(ABORT, 'cannot append to archived context_stream'); END;

CREATE TRIGGER trg_ctx_archived_no_send BEFORE INSERT ON context_send_reservations
WHEN (SELECT archived FROM context_streams WHERE context_id = NEW.context_id) = 1
BEGIN SELECT RAISE(ABORT, 'cannot send on archived context_stream'); END;

-- Hot-path query indexes
CREATE INDEX idx_tx_log_branch_seq       ON tx_log(branch_id, tx_seq);
CREATE INDEX idx_snapshots_wp_hlc        ON snapshots(wp_id, hlc_wall_ms, hlc_counter);
CREATE INDEX idx_turn_tokens_sess_active ON turn_tokens(session_id, revoked);
CREATE INDEX idx_staged_reads_turn       ON staged_reads(principal_id, session_id, turn_id);
CREATE INDEX idx_staged_reads_expiry     ON staged_reads(expires_at_ms);
CREATE INDEX idx_exec_tickets_token      ON exec_tickets(token_sha256, consumed);
CREATE INDEX idx_trace_starts_session    ON trace_span_starts(session_id, start_time_ns);
CREATE INDEX idx_trace_starts_branch     ON trace_span_starts(branch_id, start_time_ns);
```

### 1.7 Field and table status (C0 review)

Reserved substrate is kept, not deleted merely because no C1 caller uses it. Each row states what exists now and which slice owns the remaining behavior.

| Surface | Current status | Remaining owner |
|---|---|---|
| `session_entries` and its append-only triggers | Implemented ledger shape and store operations; `sessions.active_context_id` is the current cache. | C1 |
| `context_streams.active_lease`, `lease_epoch`, `lease_expires_at_ms` | Columns exist and `lease_epoch` is read/created; single-writer fencing, renewal, expiry, and zombie-writer rejection are not enforced. | C3 |
| `tx_log.forward_ops_json` | Column exists and is written as `'[]'`; no compiled forward-op producer or replayer. | C2 |
| `tx_log.compensation_ops_json`, `domain_compensations` | Storage and commit insertion exist; domain compensation primitives are not yet applied by a rewind/materializer. | C2/C3 |
| `file_blobs`, `file_trees`, `snapshots` | CAS storage, tree loading, snapshot loading, and commit paths exist. | C2 |
| `staged_reads` | Typed read predicates load, validate, expire fail-closed, and are cleared on commit. | C2/C3 |
| `turn_tokens`, `exec_tickets` | Schema, ticket listing/decisions, args hashing, and consumption exist; full PDP enforcement stays with authority. | C3 |
| `session_grants`, `parent_grant_id`, `max_depth` | Grant storage and chain reads exist; attenuation algebra and enforcement are not complete. | C3/F1 |
| `context_events.writer_principal` | Written with the existing placeholder `agent`; authenticated principal attribution is not implemented. | C3 |
| `trace_span_*` and reserved namespaces | Append-only tables, triggers, and trace reads exist; `workflow.*`, `experiment.*`, and `computer.*` have no producer until scheduled. | D3/E2 |

---

## 2. Mandatory PDP Security & Integrity Invariants

Enforced centrally inside the Go Host Gateway **`Authorizer` middleware** in Phase 1–3 single-writer SQLite (and mirrored into PostgreSQL `ROLE`/`RLS`/triggers in optional Phase-4 multiuser deployments):

1. **Append-Only History & Secret Isolation**:
   - Zero `UPDATE`/`DELETE` paths over `file_blobs`, `file_trees`, `snapshots`, `ast_programs`, `source_invocations`, `tx_log`, `domain_compensations`, `context_events`, `session_grants`, `meta_presets`, and `trace_span_*` (reinforced by SQLite triggers above).
   - Secrets reside strictly in OS keychain / process memory, looked up exclusively via `meta_endpoints.secret_ref` / `meta_app_connectors.secret_ref` (never caller-routable to `curl` and never passed into `Boxfile` subprocess environments).
2. **Grant Lattice, OS-Path Prefix Containment, Two-Room Isolation & No-Write-Down (`*-property`)**:
   - Canonical `Sigma_all` uses Bash-native `fs_*` operator names (`fs_stat`, `fs_cat`, `fs_sed_r`, `fs_ls`, `fs_grep`, `fs_sed`, `fs_tee`, `fs_rm`, `fs_mv`, `fs_mkdir`, `fs_rmdir`, `fs_chmod`, Tier-2 `fs_*`), `history.*`, `context.*`, `boxfile.*`, `curl.get`, and `app.*`.
   - On every child grant creation (`parent_grant_id IS NOT NULL`), rejects unless `allowed_ops`, `exempt_exec`, `net_domains`, `allowed_endpoints`, and `secret_refs` are subsets of the parent grant, `max_depth <= parent.max_depth - 1`, `allowed_apps` obeys the lattice `read_only <= mutating` (and `enabled = 1`, `grant.access_mode <= connector.access_mode`), and `wp_scopes` resolves to canonical OS paths with segment-boundary containment (`parent == "" || child == parent || strings.HasPrefix(child, strings.TrimRight(parent, "/") + "/")`).
   - **Static Two-Room Rule & Privacy-Tier Non-Overlap**: If `len(net_domains) > 0`, rejects unless every private workspace (`is_private = 1`) has `mode = 'NONE'`. Mounting a `host_path` inside `is_private = 0` that overlaps/nests with any `is_private = 1` root is rejected at registration.
   - **No-Write-Down (`*-property`)**: Grants holding `RO`/`RW` on any private workspace—or sessions/contexts with `tainted_private = 1`—cannot hold `RW` on non-private workspaces (`is_private = 0`).
   - **Platform Boundary Honesty (Windows `Boxfile`)**: Two-Room network/FS containment against `Boxfile` subprocesses holds under OS-sandboxed runtimes (Linux `bwrap --unshare-net` or future Docker); on unsandboxed local Windows Job Objects, running `Boxfile` under `tainted_private = 1` (or with `net_domains != []`) requires explicit `WaitingHuman` confirmation or an opt-in workspace trust flag.
3. **Synchronous Pre-Read Monotonic Taint & Typed Egress Gate**:
   - Reading any private workspace (`is_private = 1`) flips `sessions.tainted_private := 1` and `context_streams.tainted_private := 1` **synchronously in SQLite BEFORE returning any byte** (never deferred to post-exec batching) and propagates to all child sessions and `/compact` contexts.
   - When `tainted_private = 1`: rejects (`ErrTaintedEgress`) any raw `net_domains != []`, any disabled or `public_only` endpoint (`meta_endpoints.enabled = 1`), and any disabled or `public_only` app connector (`meta_app_connectors.enabled = 1`).
   - **Caller `base_snap_id` Verification**: Every RPC carrying `base_snap_id` must verify `snapshots.wp_id` is authorized by `grant.wp_scopes` and reachable on the session's `branch_id` (prevents cross-workspace/historical read oracles).

---

## 3. Gateway Wire Envelope (JSON-RPC 2.0 Over Local Loopback)

```json
{
  "jsonrpc": "2.0",
  "id": 42,
  "method": "tools/call",
  "params": {
    "principal_token": "<opaque_turn_scoped_secret>",
    "op": "fs_cat",
    "base_snap_id": "<uuid>",
    "arguments": { "path": "project_name/fs_1/src/main.ts", "start_line": 1, "end_line": 120 }
  }
}
```

- **Localhost CSRF & DNS-Rebinding Protection**: Gateway binds strictly to `127.0.0.1` (ephemeral port or OS IPC socket), validates strict `Host` and `Origin` allowlists, and requires a per-boot cryptographically random admin token for all human Web UI / `meta_*` / `WaitingHuman` approval RPCs.
- **Atomic Single-Use Execution Tickets**: Before any `Boxfile` command, `curl`, `context.send`, `pkg_registry` request, or external app connector call, `Authorizer` inserts a single-use `exec_tickets` row hashed (`args_sha256`, RFC 8785 JCS) over the **rewritten concrete arguments**. The PEP consumes it atomically inside one SQLite `UPDATE` verifying `consumed = 0`, `expires_at_ms > now`, `turn_tokens.revoked = 0`, `turn_tokens.expires_at_ms > now`, and `sessions.wait_state = 'Ready'` (closing revocation TOCTOU).

---

## 4. Provider Adapter Wire Matrix (Borrowed from Pi `packages/ai` / OpenCode)

- **Phase-1 MVP Baseline**: **DeepSeek Official API** (`wire_protocol = 'openai_chat'`, registered in `meta_endpoints` with explicit `data_tier`).
- **Extended Presets (Configurable `base_url` + Custom Port)**: **OpenRouter**, **OpenCode**, **Volcengine (Ark)**, OpenAI (`openai_chat` / `openai_responses`), Anthropic (`anthropic_messages`), Google Gemini (`gemini_generate_content`), Kimi, GLM, Hunyuan, and local **Ollama** (user-configurable port, e.g. `http://127.0.0.1:11454/v1`, `data_tier = 'local_only'`). *(Alibaba Cloud / DashScope excluded.)*

| Canonical `context` Concept | OpenAI Family (`openai_chat` / `openai_responses` — DeepSeek MVP, OpenRouter, OpenCode, Volcengine, Ollama, Kimi/GLM/HY) | Anthropic (`anthropic_messages`) | Google Gemini (`gemini_generate_content`) |
|---|---|---|---|
| **`Preset.system_prompt`** | `instructions` (`openai_responses`) / `system` message (`openai_chat`) | Top-level `system` (+ `cache_control`) | `systemInstruction` |
| **`Preset.tool_defs[]`** | `tools[].{type:"function", name, description, parameters}` | `tools[].{name, description, input_schema}` (+ `cache_control`) | `tools[].functionDeclarations[].{name, description, parametersJsonSchema}` |
| **`Preset.edit_lowering_adapter`** | Model-matched (`apply_patch_v1` for Codex; `str_replace_editor` / `kimi_stale_guarded` / vendor schema) $\to$ **`fs_sed` / `fs_tee`** | `verbatim_replace` (`str_replace`/`Edit`) $\to$ **`fs_sed` / `fs_tee`** | Model-matched literal `replace` adapter $\to$ **`fs_sed` / `fs_tee`** |
| **`model_spec.reasoning_config`** *(per-model adapted; borrow from Pi / OpenCode)* | Model-specific `reasoning` / effort / vendor toggle | Model-specific `output_config.effort` / `thinking.budget_tokens` | Model-specific `thinkingConfig` (`thinkingLevel` / `thinkingBudget`) |
| **`canonical_blocks: text`** | `output_text` / `input_text` | `{ type: "text", text }` | `{ text }` |
| **`canonical_blocks: tool_call`** | `function_call { call_id, name, arguments }` | `{ type: "tool_use", id, name, input }` | `{ functionCall: { id?, name, args } }` |
| **`canonical_blocks: tool_result`** | `function_call_output { call_id, output }` | `{ type: "tool_result", tool_use_id, content, is_error }` | `{ functionResponse: { id?, name, response } }` |
| **`provider_opaque_blocks`** *(replayed ONLY when `opaque_origin_tag` matches `(endpoint_id, wire_protocol, model_id)`)* | `reasoning { id, encrypted_content, summary }` (`openai_responses`) or vendor `reasoning_content` (`openai_chat`) | `{ type: "thinking", thinking, signature }` / `redacted_thinking` | `{ thought: true, text?, thoughtSignature }` |
| **Prompt Cache Strategy** | Automatic prefix caching (stable prefix `1..K`) | Explicit `cache_control: { type: "ephemeral" }` on `Preset` + tail breakpoint | Implicit prefix caching / explicit `cachedContent` |
