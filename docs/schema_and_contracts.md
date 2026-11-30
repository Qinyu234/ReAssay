# Core Data Schema & Interface Contracts

> **Module Boundary**
> - **Owns**: Language-agnostic PostgreSQL DDL (`meta.*`, `file.*`, `tape.*`, `run.*`, `trace.*`), `RLS` & `BEFORE INSERT` security triggers (including disjoint `path_prefixes` for vertical subagents and monotonic `tainted_private`), Gateway JSON-RPC / HTTP wire envelopes with turn-scoped `principal_token`s, OpenTelemetry-aligned **`ES` (`Events & Spans`)** schema, and the **3-API Provider Wire Mapping Matrix** (covering OpenAI + Chinese OpenAI-compatible models, Anthropic, and Google Gemini).
> - **Design Principle**: Implementation language is uncoupled—**this schema and contract surface is the single source of truth**.

---

## 1. PostgreSQL Physical Schema (Single-Machine Phase 1)

### 1.1 `meta.*` (Managed Exclusively by `role_reassay_root`)
```sql
CREATE SCHEMA meta;

CREATE TABLE meta.workspaces (
  wp_id               UUID PRIMARY KEY,
  name                TEXT NOT NULL UNIQUE,
  is_private          BOOLEAN NOT NULL DEFAULT TRUE,
  boxfile_toml        TEXT NOT NULL,
  created_hlc_wall_ms BIGINT NOT NULL,
  created_hlc_counter INT NOT NULL
);

CREATE TABLE meta.presets (
  preset_id             UUID PRIMARY KEY,
  name                  TEXT NOT NULL UNIQUE,
  system_prompt         TEXT NOT NULL,
  tool_defs             JSONB NOT NULL, -- Canonical MCP tool-definition JSON array
  edit_lowering_adapter TEXT NOT NULL,  -- e.g. 'verbatim_replace' | 'apply_patch_v1' | 'line_guarded' | 'hashline' | vendor-specific
  created_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE meta.secrets (
  secret_ref    TEXT PRIMARY KEY,
  allowed_hosts TEXT[] NOT NULL,
  ciphertext    BYTEA NOT NULL, -- AES-256-GCM; REVOKE ALL FROM role_runner
  nonce         BYTEA NOT NULL
);

CREATE TABLE meta.endpoints (
  endpoint_id   TEXT PRIMARY KEY, -- e.g. 'deepseek-official', 'openrouter', 'opencode', 'volcengine', 'ollama-local'
  wire_protocol TEXT NOT NULL CHECK (wire_protocol IN ('openai','anthropic','gemini')),
  base_url      TEXT NOT NULL,    -- Supports custom host:port, e.g. 'http://127.0.0.1:11454/v1'
  secret_ref    TEXT REFERENCES meta.secrets(secret_ref),
  enabled       BOOLEAN NOT NULL DEFAULT TRUE
);
```

### 1.2 `file.*` (Bottom Pure `File` CAS Blobs + Upper `Workspace` `Filesystem` Namespace Tables)
```sql
CREATE SCHEMA file;

-- [Bottom File Layer] Write-once immutable zstd level 3 blobs (zero paths, zero read locks, never externally addressable by raw sha256)
CREATE TABLE file.blobs (
  blob_sha256         BYTEA PRIMARY KEY,
  raw_size            BIGINT NOT NULL CHECK (raw_size >= 0),
  payload_zstd        BYTEA NOT NULL,
  created_hlc_wall_ms BIGINT NOT NULL,
  created_hlc_counter INT NOT NULL
);

-- [Upper Workspace Filesystem Layer] Versioned Path -> File bindings (Phase-1 envelope: <= 10,000 tracked source files per workspace)
CREATE TABLE file.snap_trees (
  snap_id             UUID PRIMARY KEY,
  wp_id               UUID NOT NULL REFERENCES meta.workspaces(wp_id),
  parent_snap_id      UUID REFERENCES file.snap_trees(snap_id),
  -- File map: { "src/lib.rs": { "sha256": "<hex>", "exec": false } }; empty dirs tracked explicitly in dirs_json
  manifest_json       JSONB NOT NULL,
  dirs_json           JSONB NOT NULL DEFAULT '[]'::jsonb, -- Canonical explicit directory entries for fs.mkdir / fs.rmdir
  hidden_trash_json   JSONB NOT NULL DEFAULT '{}'::jsonb,
  hlc_wall_ms         BIGINT NOT NULL,
  hlc_counter         INT NOT NULL
);

CREATE TABLE file.branches (
  branch_id           UUID PRIMARY KEY,
  wp_id               UUID NOT NULL REFERENCES meta.workspaces(wp_id),
  parent_branch_id    UUID REFERENCES file.branches(branch_id),
  fork_snap_id        UUID NOT NULL REFERENCES file.snap_trees(snap_id),
  head_snap_id        UUID NOT NULL REFERENCES file.snap_trees(snap_id),
  version_seq         BIGINT NOT NULL DEFAULT 0
);

-- Append-only exact inverse ledger (internal forward/backward engine; exposed externally as Snapshots + OTel ES)
CREATE TABLE file.tx_log (
  tx_seq              BIGSERIAL PRIMARY KEY,
  branch_id           UUID NOT NULL REFERENCES file.branches(branch_id),
  base_snap_id        UUID NOT NULL REFERENCES file.snap_trees(snap_id),
  new_snap_id         UUID NOT NULL REFERENCES file.snap_trees(snap_id),
  writer_principal    UUID NOT NULL,
  write_set_paths     TEXT[] NOT NULL,
  ops_json            JSONB NOT NULL, -- Canonical splice/rm/rm_restore/mv/mkdir/rmdir + algebraic inverses
  hlc_wall_ms         BIGINT NOT NULL,
  hlc_counter         INT NOT NULL
);
```

### 1.3 `tape.*` (Pure Autoregressive Streams)
```sql
CREATE SCHEMA tape;

CREATE TABLE tape.tapes (
  tape_id          UUID PRIMARY KEY,
  preset_id        UUID NOT NULL REFERENCES meta.presets(preset_id),
  parent_tape_id   UUID REFERENCES tape.tapes(tape_id),
  archived         BOOLEAN NOT NULL DEFAULT FALSE,
  tainted_private  BOOLEAN NOT NULL DEFAULT FALSE, -- Monotonic: FALSE -> TRUE only
  active_lease     UUID,                           -- Current single-writer principal_id
  current_seq      INT NOT NULL DEFAULT 0
);

CREATE TABLE tape.events (
  tape_id                UUID NOT NULL REFERENCES tape.tapes(tape_id),
  seq                    INT NOT NULL CHECK (seq >= 1),
  writer_principal       UUID NOT NULL,
  role                   TEXT NOT NULL CHECK (role IN ('user','assistant','tool','system_summary')),
  origin_provider        TEXT CHECK (origin_provider IN ('openai','anthropic','gemini')),
  model_spec_json        JSONB, -- { provider, endpoint_id?, model, thinking_effort }
  canonical_blocks       JSONB NOT NULL,
  provider_opaque_blocks JSONB NOT NULL DEFAULT '[]'::jsonb,
  input_snap_id          UUID REFERENCES file.snap_trees(snap_id),
  output_snap_id         UUID REFERENCES file.snap_trees(snap_id),
  call_id                TEXT,
  idempotency_key        TEXT UNIQUE,
  hlc_wall_ms            BIGINT NOT NULL,
  hlc_counter            INT NOT NULL,
  PRIMARY KEY (tape_id, seq)
);
```

### 1.4 `run.*` (Authority Grants, Vertical Session Tree, Turn Tokens, Staged Reads)
```sql
CREATE SCHEMA run;

CREATE TABLE run.session_grants (
  grant_id        UUID PRIMARY KEY,
  parent_grant_id UUID REFERENCES run.session_grants(grant_id),
  allowed_ops     TEXT[] NOT NULL,
  exempt_exec     TEXT[] NOT NULL DEFAULT '{}',
  -- Scoped workspace access supporting Mode-A disjoint path_prefixes:
  -- { "<wp_id>": { "mode": "NONE" | "RO" | "RW", "path_prefixes": ["src/parser/"] } }
  wp_scopes       JSONB NOT NULL,
  net_domains     TEXT[] NOT NULL DEFAULT '{}',
  secret_refs     TEXT[] NOT NULL DEFAULT '{}',
  max_depth       INT NOT NULL CHECK (max_depth >= 0)
);

CREATE TABLE run.sessions (
  session_id          UUID PRIMARY KEY,
  parent_session_id   UUID REFERENCES run.sessions(session_id), -- Strict vertical tree
  vertical_mode       TEXT CHECK (vertical_mode IN ('root','isolated_partition','competition_candidate')),
  task_contract_json  JSONB, -- { task_spec, acceptance_criteria } required for subagents
  active_tape_id      UUID NOT NULL REFERENCES tape.tapes(tape_id),
  branch_id           UUID NOT NULL REFERENCES file.branches(branch_id),
  grant_id            UUID NOT NULL REFERENCES run.session_grants(grant_id),
  gate_state          TEXT NOT NULL CHECK (gate_state IN ('Ready','YieldedTool','BlockedHuman','Halted')),
  model_spec_json     JSONB NOT NULL
);

CREATE TABLE run.turn_tokens (
  token_sha256    BYTEA PRIMARY KEY,
  principal_id    UUID NOT NULL,
  session_id      UUID NOT NULL REFERENCES run.sessions(session_id),
  grant_id        UUID NOT NULL REFERENCES run.session_grants(grant_id),
  turn_id         UUID NOT NULL,
  expires_at      TIMESTAMPTZ NOT NULL,
  revoked         BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE run.staged_reads (
  tx_id           UUID PRIMARY KEY,
  branch_id       UUID NOT NULL REFERENCES file.branches(branch_id),
  base_snap_id    UUID NOT NULL REFERENCES file.snap_trees(snap_id),
  read_set_paths  TEXT[] NOT NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

### 1.5 `trace.*` (Unified Public OpenTelemetry-Aligned `ES` — Events & Spans)
```sql
CREATE SCHEMA trace;

-- Directly mirrors the OpenTelemetry Trace Data Model for zero-translation Langfuse export & UI traceback
CREATE TABLE trace.spans (
  trace_id        TEXT NOT NULL,     -- 32-hex OTel TraceId
  span_id         TEXT PRIMARY KEY,  -- 16-hex OTel SpanId
  parent_span_id  TEXT REFERENCES trace.spans(span_id),
  name            TEXT NOT NULL,     -- e.g. 'tape.send', 'file.splice', 'boxfile.probe', 'subagent.compete'
  kind            TEXT NOT NULL CHECK (kind IN ('INTERNAL','CLIENT','SERVER')),
  start_time_ns   BIGINT NOT NULL,
  end_time_ns     BIGINT,
  hlc_wall_ms     BIGINT NOT NULL,
  hlc_counter     INT NOT NULL,
  status_code     TEXT NOT NULL CHECK (status_code IN ('UNSET','OK','ERROR')),
  status_message  TEXT,
  attributes_json JSONB NOT NULL DEFAULT '{}'::jsonb -- reassay.input_snap_id, output_snap_id, tape_id, seq, model_spec, ...
);

CREATE TABLE trace.span_events (
  event_id        BIGSERIAL PRIMARY KEY,
  span_id         TEXT NOT NULL REFERENCES trace.spans(span_id),
  name            TEXT NOT NULL, -- e.g. 'conflict.scoped_halt', 'competition.winner_adopted', 'gate.blocked_human'
  time_ns         BIGINT NOT NULL,
  hlc_wall_ms     BIGINT NOT NULL,
  hlc_counter     INT NOT NULL,
  attributes_json JSONB NOT NULL DEFAULT '{}'::jsonb
);
```

---

## 2. Mandatory PostgreSQL Security & Integrity Triggers

1. **Append-Only Privilege Split & Local Auth Hardening**:
   - `REVOKE UPDATE, DELETE, TRUNCATE ON file.blobs, file.snap_trees, file.tx_log, tape.events, trace.spans, trace.span_events FROM role_runner;`
   - `REVOKE ALL ON meta.secrets FROM role_runner;`
   - Local PostgreSQL must enforce `scram-sha-256` with distinct passwords for `role_reassay_root` vs. `role_runner`; `Boxfile` child environments must **never** inherit `DATABASE_URL` or `PGPASSWORD`.
2. **`BEFORE INSERT` Grant Lattice & Static Two-Room Trigger (`run.session_grants`)**:
   - If `parent_grant_id IS NOT NULL`, rejects unless `allowed_ops <@ parent.allowed_ops`, `exempt_exec <@ parent.exempt_exec`, `net_domains <@ parent.net_domains`, `secret_refs <@ parent.secret_refs`, `max_depth <= parent.max_depth - 1`, and for every workspace `wp_scopes[w].mode <= parent.wp_scopes[w].mode` and every child `path_prefix` is contained within a parent `path_prefix`.
   - If `cardinality(net_domains) > 0`, rejects unless every private workspace in `meta.workspaces` has `wp_scopes[w].mode = 'NONE'`.
3. **Monotonic Taint Trigger (`tape.tapes` & `run.sessions`)**:
   - `BEFORE UPDATE ON tape.tapes`: forbids `OLD.tainted_private = TRUE AND NEW.tainted_private = FALSE`; forbids mutating archived tapes.
   - `BEFORE INSERT OR UPDATE ON run.sessions`: rejects (`ErrTaintedNetworkSwitch`) if `tape.tainted_private = TRUE AND cardinality(grant.net_domains) > 0`.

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
    "arguments": { "path": "src/main.ts", "start_line": 1, "end_line": 120 }
  }
}
```

- **PDP Ticket Issuance for External Side Effects**: Before any `Boxfile` command, `curl`, or `Tape.send`, the Gateway calls `run.issue_exec_ticket(token_sha256, op, args_sha256)` in PostgreSQL, verifying `revoked = FALSE`, `now() < expires_at`, `gate_state = 'Ready'`, grant authorization, path-prefix scope, and taint rules.

---

## 4. Three Wire Protocol Families & Provider Endpoint Mapping

- **Phase-1 MVP Baseline**: **DeepSeek Official API** (OpenAI-compatible wire).
- **Extended Presets (Configurable `base_url` + Custom Port)**: **OpenRouter**, **OpenCode**, **Volcengine (火山引擎 / Ark)**, OpenAI, Anthropic, Google Gemini, Kimi, GLM, Hunyuan, and local **Ollama** (user-configurable port, e.g. `http://127.0.0.1:11454`). *(Alibaba Cloud / DashScope excluded.)*

| Canonical `Tape` Concept | OpenAI API Family (`Chat` Compat / `Responses` — DeepSeek MVP, OpenRouter, OpenCode, Volcengine, Ollama, Kimi/GLM/HY) | Anthropic (`Messages API`) | Google Gemini (`generateContent`) |
|---|---|---|---|
| **`Preset.system_prompt`** | `instructions` (Responses) / `system` message (Chat) | Top-level `system` (+ `cache_control`) | `systemInstruction` |
| **`Preset.tool_defs[]`** | `tools[].{type:"function", name, description, parameters}` | `tools[].{name, description, input_schema}` (+ `cache_control`) | `tools[].functionDeclarations[].{name, description, parametersJsonSchema}` |
| **`Preset.edit_lowering_adapter`** | Model-matched (`apply_patch_v1` for Codex; vendor-native schema for DeepSeek/Kimi/GLM/HY) $\to$ `file.splice + fs.bind` | `verbatim_replace` (`str_replace`/`Edit`) $\to$ `file.splice + fs.bind` | Model-matched adapter $\to$ `file.splice + fs.bind` |
| **`model_spec.thinking_effort`** | `reasoning: { effort }` / vendor reasoning toggle | `output_config: { effort }` / `thinking: { type, budget_tokens }` | `generationConfig.thinkingConfig: { thinkingLevel / thinkingBudget }` |
| **`canonical_blocks: text`** | `output_text` / `input_text` | `{ type: "text", text }` | `{ text }` |
| **`canonical_blocks: tool_call`** | `function_call { call_id, name, arguments }` | `{ type: "tool_use", id, name, input }` | `{ functionCall: { id?, name, args } }` |
| **`canonical_blocks: tool_result`** | `function_call_output { call_id, output }` | `{ type: "tool_result", tool_use_id, content, is_error }` | `{ functionResponse: { id?, name, response } }` |
| **`provider_opaque_blocks`** *(same-provider replay only; stripped on cross-provider switch)* | `reasoning { id, encrypted_content, summary }` (or vendor `reasoning_content` within tool loop) | `{ type: "thinking", thinking, signature }` / `redacted_thinking` | `{ thought: true, text?, thoughtSignature }` |
| **Prompt Cache Strategy** | Automatic prefix caching (stable prefix `1..K`) | Explicit `cache_control: { type: "ephemeral" }` on `Preset` + tail breakpoint | Implicit prefix caching / explicit `cachedContent` |
