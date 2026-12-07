# API Contract — Gateway RPC & MCP Port (Pinned)

> **Status**: **The single wire port.** Tests are written against this document; code that disagrees with it is wrong.
> **Mythical Man-Month Discipline**:
> - **Conceptual Integrity**: Two planes, one dispatch table. The **Human / UI Plane** (`127.0.0.1` HTTP JSON-RPC 2.0 + SSE `/rpc/events`, authenticated by per-boot random `Bearer <admin_token>`, guarded by `http.CrossOriginProtection`) and the **Agent Plane** (MCP stdio / loopback JSON-RPC, authenticated by turn-scoped `principal_token`) never share ambient credentials and never invent overlapping verbs.
> - **Granularity Rule**: Zero chatty N+1 RPCs, zero unbounded payloads. Every list RPC is **keyset-paginated** (`cursor?: string`, `limit <= 200`). File reads are **line-windowed** (`<= 2000` lines) or size-capped (`<= 2 MiB`).
> - **Notification Rule**: SSE notifications carry **IDs + HLC only, never payloads** (except `stream.delta`). Clients re-query immutable snapshot-pinned views.

---

## 0. Canonical Shared Wire Types (`snake_case` on the wire)

```ts
type Hlc       = { wall_ms: number; counter: number };
type SnapRef   = { snap_id: string } | { hlc: Hlc };
type WaitState = "Ready" | "WaitingTool" | "WaitingHuman" | "Stopped";
type DataTier  = "local_only" | "private_approved" | "public_only";
type OpTier    = 0 | 1 | 2 | 3; // 0=Read, 1=Write, 2=Boxfile(exempt_exec), 3=Destructive/Irreversible

type ModelSpec = {
  provider: string;            // e.g. "deepseek", "openai", "anthropic", "gemini", "ollama"
  endpoint_id: string;         // references meta_endpoints.endpoint_id
  model_id: string;            // e.g. "deepseek-reasoner", "deepseek-chat"
  reasoning_config?: Record<string, unknown>; // per-model adapted thinking_effort
};

type Page<T> = { items: T[]; next_cursor?: string; has_more: boolean };
```

---

## 1. Human / UI Plane RPCs (Admin Token Required for Mutations & `meta_*`)

### 1.1 Workspace & Tree Inspection (`workspace.*`, `tree.*`, `fs.*`)
```ts
workspace.list_roots({ wp_id: string }) -> {
  roots: Array<{
    mount_path: string;        // e.g. "project_name/fs_1"
    host_path: string;         // canonical OS path
    is_private: 0 | 1;
    mount_mode: "live" | "copy";
    last_synced_snap_id?: string;
    copy_of_snap_id?: string;  // present when mount_mode === "copy" (workspace_copy_mounts)
    branch_id?: string;
  }>;
}

tree.list({ wp_id: string; base_snap_id: string; dir_path: string;
            cursor?: string; limit?: number }) -> Page<{
  path: string; name: string; kind: "file" | "dir";
  size?: number; exec?: boolean; blob_sha256?: string; tree_sha256?: string;
}>

fs_cat({ wp_id: string; path: string; base_snap_id: string }) -> {
  content_base64: string; truncated: boolean; total_bytes: number;
} // Capped at 2 MiB; prefer fs_sed_r for text reader surfaces

fs_sed_r({ wp_id: string; path: string; base_snap_id: string;
           start_line: number; end_line: number }) -> {
  lines: string[];             // LogicalLineSpan [start_line..end_line], 1-based inclusive, <= 2000 lines
  total_lines: number;
  eof_newline: boolean;
}

fs.grep({ wp_id: string; base_snap_id: string; pattern: string;
          path_prefix?: string; cursor?: string; limit?: number }) -> Page<{
  path: string; line: number; text: string;
}>
```
Errors: `ErrUnknownWorkspace`, `ErrUnknownSnapshot`, `ErrPathRejected`, `ErrUnauthorizedScope`, `ErrStaleBaseSnap`, `ErrCursorInvalid`.

### 1.2 Execution History & Branches (`eh.*`, `branch.*`, `snapshot.*`)
```ts
branch.list({ wp_id: string }) -> {
  branches: Array<{
    branch_id: string; parent_branch_id?: string;
    fork_snap_id: string; head_snap_id: string; version_seq: number;
    halted_at_version_seq?: number; // present when Scoped Branch Halt watermark is active
  }>;
}

branch.head({ branch_id: string }) -> {
  branch_id: string; head_snap_id: string; version_seq: number; hlc: Hlc;
}

snapshot.get({ snap_id: string }) -> {
  snap_id: string; wp_id: string; parent_snap_id?: string;
  root_tree_sha256: string; hlc: Hlc;
}

eh.query({ wp_id: string; branch_id?: string;
           time_range?: { from_hlc?: Hlc; to_hlc?: Hlc }; // half-open [from, to)
           scope?: "branch" | "node" | "workspace";
           filter?: { is_reversible?: 0 | 1; writer_principal?: string };
           cursor?: string; limit?: number }) -> Page<TxLogRow>

type TxLogRow = {
  tx_seq: number; wp_id: string; branch_id: string;
  base_snap_id: string; new_snap_id: string;
  writer_principal: string; is_reversible: 0 | 1;
  changed_path_count: number; invocation_ids: string[];
  descriptor_json?: unknown;   // populated when is_reversible === 0
  hlc_wall_ms: number; hlc_counter: number;
};

eh.diff({ object: { kind: "path" | "snapshot" | "workspace"; ref: string };
          a: SnapRef; b: SnapRef }) -> {
  changed_paths: Array<{
    path: string; kind: "added" | "removed" | "modified";
    additions: number; deletions: number;
    hunks?: Array<{ old_start: number; old_lines: number;
                    new_start: number; new_lines: number; lines: string[] }>;
  }>; // hunks omitted when changed_paths.length > 50; fetch per-path with kind="path"
}

eh.reconstruct({ snap_id: string; path?: string }) -> {
  snap_id: string;
  tree?: Array<{ name: string; kind: "file" | "dir"; sha256: string; exec?: boolean }>;
  file?: { content_base64: string; truncated: boolean };
}

eh.replay({ scope: { kind: "path" | "snapshot" | "workspace"; ref: string };
            t_a: SnapRef; t_b: SnapRef; mode: "state_scrub" }) -> ReplayResult

eh.fork({ snap_id: string; target_mount_path: string; principal_token?: string }) -> {
  branch_id: string; copy_mount_id: string; new_snap_id: string; hlc: Hlc;
} // Writes Run-Plane workspace_copy_mounts only

eh.rollback_to({ object: { kind: "workspace" | "conversation" | "both"; ref: string };
                 target: { tx_seq?: number; hlc?: Hlc };
                 typed_confirmation?: string; principal_token?: string }) -> {
  new_snap_id: string; active_context_id?: string;
  crossed_irreversible: TxLogRow[];
} // Appends forward compensating commit; requires typed_confirmation if crossed_irreversible is non-empty
```
Errors: `ErrUnknownSnapshot`, `ErrAmbiguousHlc`, `ErrMountPathCollision`, `ErrStaleBranch`, `ErrCrossesIrreversible`, `ErrConfirmationMismatch`.

### 1.3 Sessions & Context Engineering (`session.*`, `context.*`)
```ts
session.create({ wp_id: string; branch_id: string; preset_id: string;
                 grant_id: string; model_spec: ModelSpec;
                 parent_session_id?: string; task_contract_json?: unknown }) -> {
  session_id: string; active_context_id: string;
}

session.list({ wp_id?: string; wait_state?: WaitState;
               cursor?: string; limit?: number }) -> Page<SessionRow>

session.get({ session_id: string }) -> SessionRow

type SessionRow = {
  session_id: string; wp_id: string; branch_id: string;
  parent_session_id?: string; grant_id: string;
  active_context_id: string;
  context_chain: Array<{ context_id: string; parent_context_id?: string;
                         parent_prefix_seq?: number; archived: 0 | 1 }>;
  wait_state: WaitState; active_turn_id?: string; wait_reason_json?: unknown;
  tainted_private: 0 | 1; model_spec: ModelSpec; task_contract_json?: unknown;
};

session.resume({ session_id: string }) -> { session_id: string; wait_state: "Ready" }
// Explicit human recovery from WaitState === "Stopped"

session.compact({ session_id: string; idempotency_key: string }) -> {
  old_context_id: string; new_context_id: string; handoff_seq: 1; hlc: Hlc;
} // Session Epoch Rotation: allowed ONLY when wait_state === "Ready" and zero active reservations

context.read({ context_id: string; from_seq?: number; to_seq?: number;
               cursor?: string; limit?: number }) -> Page<ContextEvent> & { boundary_seq: number }

type ContextEvent = {
  context_id: string; seq: number;
  role: "user" | "assistant" | "tool" | "system_summary";
  writer_principal: string;
  blocks: Array<
    | { kind: "text"; text: string }
    | { kind: "tool_call"; call_id: string; name: string; args_json: unknown }
    | { kind: "tool_result"; call_id: string; output_preview: string;
        total_lines: number; truncated: boolean }
    | { kind: "system_handoff";
        substrate_header: { wp_id: string; branch_id: string; head_snap_id: string;
                            changed_paths_summary: string[]; tainted_private: 0 | 1;
                            task_contract_json?: unknown };
        fenced_model_summary: string } // <prior_context_summary>
    | { kind: "opaque"; opaque_origin_tag: string; byte_len: number;
        revealed_text?: string } // revealed_text present ONLY if origin tag matches active endpoint
  >;
  input_snap_id?: string; output_snap_id?: string;
  hlc_wall_ms: number; hlc_counter: number;
};

context.grep({ context_id: string; pattern: string }) -> {
  matches: Array<{ seq: number; block_index: number; start: number; end: number; snippet: string }>;
}

context.append({ context_id: string; expected_seq: number;
                 role: "user"; text: string; principal_token?: string }) -> {
  seq: number; hlc: Hlc;
}

context.send({ context_id: string; expected_seq: number;
               idempotency_key: string; model_spec?: ModelSpec;
               principal_token?: string }) -> {
  reservation_id: string; status: "IN_FLIGHT" | "COMMITTED";
} // Same idempotency_key + matching payload_jcs_sha256 replays stored outcome
```
Errors: `ErrArchivedContext`, `ErrIdempotencyPayloadMismatch`, `ErrSeqBlocked`, `ErrTaintedEgress`, `ErrCompactNotReady`.

### 1.4 Approvals & Grants (`approval.*`, `session.grant.*` — Admin Token Only)
```ts
approval.list({ session_id?: string; status?: "pending" | "decided";
                cursor?: string; limit?: number }) -> Page<Ticket>

type Ticket = {
  ticket_id: string; session_id: string; turn_id: string;
  op: string;                  // canonical Sigma_all operator
  args_human: string;          // full rewritten concrete command (never model prose)
  args_sha256: string;
  tier: OpTier;                // 1=Write, 2=Boxfile, 3=Destructive/TaintedEgress
  is_reversible: 0 | 1;
  tainted_private: 0 | 1;
  wp_scopes: string[];
  invariant_header?: string;   // populated on tier 3 / taint boundary, e.g. "Tainted session may not egress to public_only endpoint"
  required_confirm_token?: string; // exact string user must type when tier === 3
  expires_at_ms: number;
  intent?: string;
};

approval.decide({ ticket_id: string;
                  decision: "allow_once" | "allow_for_turn" | "deny";
                  typed_confirmation?: string }) -> {
  ticket_id: string; status: "approved" | "denied"; hlc: Hlc;
} // allow_for_turn rejected for tier >= 2; typed_confirmation required when tier === 3

session.grant.get({ session_id: string }) -> {
  grants: Array<{
    grant_id: string; parent_grant_id?: string;
    allowed_ops: string[]; exempt_exec: string[];
    wp_scopes: Record<string, { mode: "NONE" | "RO" | "RW"; path_prefixes: string[] }>;
    net_domains: string[]; allowed_endpoints: string[];
    allowed_apps: Array<{ app_id: string; access_mode: "read_only" | "mutating" }>;
    max_depth: number;
  }>;
}
```
Errors: `ErrTicketExpired`, `ErrTicketConsumed`, `ErrConfirmationMismatch`, `ErrGrantAttenuationViolation`.

### 1.5 Trace & Meta (`trace.*`, `meta.*`)
```ts
trace.query({ session_id?: string; branch_id?: string;
              time_range?: { from_hlc?: Hlc; to_hlc?: Hlc };
              cursor?: string; limit?: number }) -> Page<SpanRow> & { events: SpanEventRow[] }

// Admin meta CRUD (Admin Token required; meta_presets upsert always mints a new immutable preset_id):
meta.workspaces.list / meta.workspaces.create
meta.roots.add / meta.roots.remove
meta.presets.list / meta.presets.create
meta.endpoints.list / meta.endpoints.upsert
meta.app_connectors.list / meta.app_connectors.upsert
```

---

## 2. Agent Plane — Model-Visible `Preset` Tool Contract (Habit-Compatible Verbs)

Per [`filesystem.md`](../filesystem.md) §1 and [`session.md`](../session.md) §2, models never receive raw `sed` scripts or unconstrained shell access. The default `Preset` exposes **6 minimal, orthogonal, habit-compatible tools** over MCP `tools/list` that lower deterministically inside the Host Gateway:

| Model-Visible Tool | Parameters (JSON Schema) | Internal Gateway Lowering & Class |
|---|---|---|
| **`Read`** | `{ path: string, start_line?: number, end_line?: number }` | `fs_sed_r` (default window `1..500`, max `2000` lines) — **Class 0** (`ContentRead` + pre-read taint). |
| **`Edit`** *(or `StringReplace`)* | `{ path: string, old_string: string, new_string: string, expected_replacements?: number }` | Resolves exact unique line anchor (`ErrEditAnchorMismatch` if stale/ambiguous, zero fuzzy guessing) $\to$ `fs_sed` / `fs_tee` — **Class 1** (`WriteSet`). |
| **`Write`** | `{ path: string, content: string }` | `fs_tee` (create/overwrite) — **Class 1** (`WriteSet`). |
| **`Grep`** | `{ pattern: string, path_prefix?: string, literal?: boolean }` | `fs_grep` (honors `.gitignore`) — **Class 0** (`ContentRead` / `GlobMatch`). |
| **`Glob`** *(or `Ls`)* | `{ dir_path: string, pattern?: string, max_depth?: number }` | `fs_ls` / `fs_find` — **Class 0** (`DirListing` / `GlobMatch`). |
| **`Command`** *(Declarative Subset & `Boxfile`)* | `{ command: string }` | Parsed by `mvdan.cc/sh/v3/syntax` zero-scripting allowlist (**no `\|`, no `>`/`<`, no `$VAR`, no subshells**):<br>• `fs_*` utilities (`mv`, `rm`, `cp`, `mkdir`, `diff`, ...) $\to$ native `fs_*` (**Class 0/1**).<br>• Registered `Boxfile` toolchains (`git`, `cargo`, `go`, `pytest`, `tsc`, ...) $\to$ `boxfile.run_probe` (**Class 2**, requires `exempt_exec` ticket). |

---

## 3. SSE Notifications (`/rpc/events` via `fetch` + `ReadableStream`)

Never use browser-native `EventSource` (cannot attach `Authorization: Bearer <admin_token>` header). Client passes `last_seen_hlc` on reconnect.

| Event | Payload (IDs + HLC Only) |
|---|---|
| `session.changed` | `{ session_id, wait_state, active_context_id, tainted_private, hlc }` |
| `wait_state.changed` | `{ session_id, wait_state, wait_reason_json?, hlc }` |
| `snapshot.committed` | `{ wp_id, branch_id, new_snap_id, tx_seq, is_reversible, hlc }` |
| `context.event_appended` | `{ context_id, seq, role, hlc }` |
| `span.opened` / `span.closed` | `{ span_id, parent_span_id?, session_id?, branch_id?, name, status_code?, start_time_ns, end_time_ns?, hlc }` |
| `approval.requested` / `approval.decided` | `{ ticket_id, session_id, tier, status, hlc }` |
| `stream.delta` | `{ context_id, turn_id, call_id?, block_index, delta }` *(sole payload-bearing event; ephemeral)* |
| `drift.reconciled` | `{ wp_id, branch_id, new_snap_id, changed_path_count, hlc }` |

---

## 4. Error Envelope (Pinned)

```json
{
  "jsonrpc": "2.0",
  "id": 42,
  "error": {
    "code": -32000,
    "message": "ErrSeqBlocked",
    "data": {
      "err": "ErrSeqBlocked",
      "detail": { "context_id": "ctx_01...", "expected_seq": 17, "blocking_status": "UNKNOWN_INTERRUPTED" }
    }
  }
}
```
