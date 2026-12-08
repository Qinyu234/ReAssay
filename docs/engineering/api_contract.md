# API Contract — Gateway RPC Port (Pinned)

> **Status**: This is the **port**. Tests are written against this document; code that disagrees with it is wrong. Any change here is an explicit spec revision with a changelog entry.
> **Envelope**: JSON-RPC 2.0 over `127.0.0.1` per [`schema_and_contracts.md`](schema_and_contracts.md) §3 (`Host`/`Origin` allowlist; human plane carries the per-boot admin token, agent plane carries `principal_token`). Types below are TypeScript for the UI; the Go backend maps them 1:1 from the DDL columns (same names, snake_case on the wire).
> **Pagination convention (pinned)**: every list/read RPC is **keyset-paginated, never offset**. Request carries `cursor?: string` (opaque, last row's key tuple, JCS-encoded); response carries `items[]`, `next_cursor?: string`, `has_more: boolean`. Sort keys are the DDL's natural order: `(hlc_wall_ms, hlc_counter, tx_seq)` for history, `seq` for context events, `(path)` for trees. Page size cap: **200 items** (server MUST reject larger).
> **Notification rule (pinned)**: notifications carry **ids + HLC only, never payloads**; clients re-query. Exception: `stream.delta` (§N2).

## 1. Methods

### 1.1 Workspace
```ts
workspace.list_roots({ wp_id: string }) ->
  { roots: Array<{ mount_path: string; host_path: string; is_private: 0|1; live: boolean;
                   copy_of_snap_id?: string }> }                       // meta_workspace_roots + workspace_copy_mounts
```
Errors: `ErrUnknownWorkspace`.

### 1.2 Execution history (`history.*` — the only history surface)
```ts
history.query({ wp_id: string; branch_id?: string;
           time_range?: { from_hlc?: Hlc; to_hlc?: Hlc };             // half-open [from, to)
           scope?: "branch"|"node"|"workspace";
           filter?: { is_reversible?: 0|1; writer_principal?: string };
           cursor?: string; limit?: number }) ->                       // ≤200
  { items: TxLogRow[]; next_cursor?: string; has_more: boolean }
  // TxLogRow = { tx_seq, branch_id, hlc_wall_ms, hlc_counter, base_snap_id, new_snap_id,
  //              writer_principal, is_reversible, changed_path_count, invocation_ids: string[] }

history.read_time({ wp_id: string; branch_id: string; at_hlc?: Hlc }) ->
  { branch_id: string; snap_id: string; tx_seq: number; hlc: Hlc } | null
  // Latest committed point at or before at_hlc (or latest recorded point when
  // at_hlc is omitted); null when no point exists. No new table; canonical scan
  // of append-only history.

history.diff({ object: { kind: "path"|"snapshot"|"workspace"; ref: string };
          a: SnapRef; b: SnapRef }) ->                                // SnapRef = { snap_id } | { hlc: Hlc }
  { changed_paths: Array<{ path: string; kind: "added"|"removed"|"modified";
                           hunks?: Hunk[] }> }                        // hunks lazy: omitted unless ≤50 changed paths
  // Hunk = { old_start, old_lines, new_start, new_lines, lines: string[] }  // git-shaped unified hunks

history.reconstruct({ snap_id: string; path?: string }) ->
  { snap_id: string; tree?: TreeEntries; file?: { content_base64: string; truncated: boolean } }
  // file reads are line-windowed via fs_sed_r for anything >2000 lines; history.reconstruct(file) caps at 2 MiB

history.fork({ snap_id: string; target_mount_path: string; principal_token: string }) ->
  { branch_id: string; copy_mount_id: string; new_snap_id: string }
  // Run-Plane copy only (workspace_copy_mounts). A fork records a new branch and
  // copy mount at the source snapshot; new_snap_id may equal snap_id because the
  // fork starts identical (copy-on-write). No snapshot is materialized until the
  // next commit.

history.rollback_to({ object: { kind: "workspace"|"both"; ref: string };
                 target: { tx_seq?: number; hlc?: Hlc }; principal_token: string }) ->
  { new_snap_id: string; crossed_irreversible: TxLogRow[] }           // forward compensating commit
  // conversation-only rollback is reserved and currently rejected; use
  // workspace|both. Do not describe it as implemented.

history.record_irreversible({ wp_id: string; branch_id: string; base_snap_id: string;
                  descriptor: string; invocation_ids?: string[] }) ->
  { new_snap_id: string; tx_seq: number; hlc: Hlc }
  // Append an is_reversible=0 marker for an external effect; records history,
  // creates no external undo. base_snap_id must equal current branch head.
  // new_snap_id equals base_snap_id; no snapshot is materialized or head
  // advanced.

branch.list({ wp_id: string }) ->
  { branches: Array<{ branch_id: string; parent_branch_id?: string; head_snap_id: string;
                      fork_snap_id?: string; version_seq: number }> }
```
Errors: `ErrUnknownSnapshot`, `ErrAmbiguousHlc`, `ErrMountPathCollision`, `ErrStaleBranch`, `ErrCrossesIrreversible` (confirmation-required signal, not a refusal).

### 1.3 Session & context
```ts
session.create({ wp_id: string; branch_id: string; preset_id: string; grant_id: string;
                 model_spec: unknown; parent_session_id?: string; task_contract_json?: unknown;
                 context_id?: string }) ->
  { session_id: string; active_context_id: string }
  // context_id reuses an existing real context; otherwise session.create creates a fresh context.
  // kind=active session_entries pointer is appended. Model/provider are not changed in place.

session.list({ wp_id?: string; wait_state?: WaitState; cursor?: string; limit?: number }) ->
  { items: SessionRow[]; next_cursor?: string; has_more: boolean }
session.get({ session_id: string }) ->
  { session_id: string; wp_id: string; branch_id: string; parent_session_id?: string;
    active_context_id: string; wait_state: WaitState; wait_reason_json?: unknown;
    tainted_private: 0|1; model_spec: ModelSpec }
  // WaitState = "Ready" | "WaitingTool" | "WaitingHuman" | "Stopped"

session.append({ session_id: string;
                 kind: "active"|"compacted"|"forked"|"referenced"|"archived";
                 context_id?: string; from_seq?: number; to_seq?: number; // inclusive context range
                 label?: string; provenance_json?: unknown }) ->
  { session_seq: number }
  // Append-only virtual pointer/state entry. session_seq starts at 1 per session.
  // context_id is required for kind!=archived; kind=archived does not require it.
  // from_seq/to_seq are optional positive integers; from_seq <= to_seq. No event payload.
  // kind=active updates only sessions.active_context_id as current cache.
session.read({ session_id: string; from?: number; cursor?: string; limit?: number }) ->
  { items: SessionEntry[]; next_cursor?: string; has_more: boolean }
session.grep({ session_id: string; pattern: string; cursor?: string; limit?: number }) ->
  { items: SessionEntry[]; next_cursor?: string; has_more: boolean }   // safe RE2 over pointer metadata + label
session.glob({ session_id: string; pattern: string; cursor?: string; limit?: number }) ->
  { items: SessionEntry[]; next_cursor?: string; has_more: boolean }   // safe RE2 over pointer label/name
session.archive({ session_id: string }) -> { session_seq: number }
  // Append kind=archived marker only; no canonical deletion/context archive/revocation/lease cleanup.
  // Append after kind=archived is rejected. No session.compact; no session.resume.

context.create({ preset_id: string }) -> { context_id: string }
  // New real append-only event stream. No session pointer is invented.
context.read({ context_id: string; from_seq?: number; to_seq?: number; cursor?: string; limit?: number }) ->
  { items: ContextEvent[]; next_cursor?: string; has_more: boolean; boundary_seq: number }
  // ContextEvent = { seq, role: "user"|"assistant"|"tool"|"system_summary",
  //                  blocks: Block[], input_snap_id?, output_snap_id?, turn_id }
  // Block = { kind: "text", text } | { kind: "tool_call", call_id, name, args_json }
  //       | { kind: "tool_result", call_id, output_ref, truncated }
  //       | { kind: "opaque", opaque_origin_tag, byte_len }          // content only if origin tag matches
context.grep({ context_id: string; pattern: string; cursor?: string; limit?: number }) ->
  { matches: Array<{ seq: number; block_index: number; start: number; end: number }>;
    next_cursor?: string; has_more: boolean }                         // safe RE2; full seq range, text blocks only
  // Keyset match order: (seq, block_index, start, end); output pages are keyset-paginated.
  // C1 searches canonical text blocks across the whole stream; non-text blocks are outside this contracted grep surface.

context.append({ context_id: string; role: "user"; text: string; principal_token: string }) ->
  { seq: number }
  // C3 attribution gap: principal_token is not mapped to an authenticated principal id here;
  // context event writer_principal remains the existing placeholder "agent". principal_token is never
  // persisted as writer_principal. No permission enforcement is added in C1; attribution/revocation are C3.
context.send({ context_id: string; idempotency_key: string; principal_token: string }) ->
  { reservation_id: string; status: "IN_FLIGHT" }                     // replay: same key → stored outcome
context.archive({ context_id: string }) -> { seq: number }
  // Atomically append one seal marker at current_seq+1 and set archived=1; events remain inspectable.
  // Seal shape (no canonical archive_marker block kind exists):
  //   seq = old_current_seq + 1; role = "system_summary";
  //   blocks = [{ kind: "text", text: "archive_marker" }];   // canonical text block, no payload
  //   project_instr_refs_json = []; provider_opaque_blocks_json = []; input_snap_id/output_snap_id = null;
  //   call_id/idempotency_key/opaque_origin_tag/model_spec_json = null; hlc_counter = 0;
  //   hlc_wall_ms = server wall-clock ms. writer_principal remains the C3 attribution gap below.
  // No session_entries change; no canonical event deletion; session.archive/context.archive are orthogonal.
  // No events on already archived/missing. Append/send reject archived; read/grep work on archived streams.
```

```ts
// SessionEntry = { session_id: string; session_seq: number; context_id?: string;
//                  from_seq?: number; to_seq?: number;
//                  kind: "active"|"compacted"|"forked"|"referenced"|"archived";
//                  label?: string; created_at_ms: number; provenance_json: unknown }
```
Errors: `ErrContextNotFound`, `ErrArchivedContext`, `ErrSessionArchived`, `ErrUnknownSession`, `ErrInvalidParams`, `ErrSeqBlocked` (wrong expected_seq, active reservation, incl. `UNKNOWN_INTERRUPTED`, append-after-archive conflicts as pinned per method), `ErrIdempotencyPayloadMismatch`, `ErrTaintedEgress`.
### 1.4 Approvals (human plane, admin token)
```ts
approval.list({ status?: "pending"|"decided"; cursor?: string; limit?: number }) ->
  { items: Ticket[]; next_cursor?: string; has_more: boolean }
  // Ticket = { ticket_id, session_id, op, args_human: string, args_sha256, tier: 0|1|2|3,
  //            is_reversible: 0|1, tainted_private: 0|1, wp_scopes: string[],
  //            expires_at_ms: number, intent?: string }
approval.decide({ ticket_id: string; decision: "allow_once"|"allow_for_turn"|"deny";
                  typed_confirmation?: string }) ->                   // required iff tier=3 or egress widening
  { ticket_id: string; status: "approved"|"denied" }
session.grant.get({ session_id: string }) ->
  { grants: Array<{ grant_id: string; class: 0|1|2|3; wp_scopes: string[]; net_domains: string[];
                    allowed_endpoints: string[]; allowed_apps: string[] }> }   // append-only, newest wins
```
Errors: `ErrTicketExpired` (expiry resolves to deny), `ErrTicketConsumed`, `ErrConfirmationMismatch`.

### 1.5 Filesystem reads (UI-facing subset)
```ts
fs_cat({ path: string; base_snap_id: string }) -> { content_base64: string; truncated: boolean }
fs_sed_r({ path: string; base_snap_id: string; start_line: number; end_line: number }) ->
  { lines: string[]; total_lines: number }                            // window ≤2000 lines
```
Errors: `ErrPathRejected` (securepath hazard), `ErrUnauthorizedScope`, `ErrStaleBaseSnap`.

### 1.6 Meta (admin token; minimal forms over `meta_*`)
`meta.workspaces.list/create`, `meta.roots.add/remove`, `meta.presets.list/upsert`, `meta.endpoints.list/upsert`, `meta.app_connectors.list/upsert` — CRUD over the DDL columns of the same names; upsert on `meta_presets` mints a new immutable row (append-only), never mutates.

### 1.7 UI extensions (human plane — formerly SPA-only EXTENSIONs)
```ts
branch.head({ branch_id: string }) ->
  { branch_id: string; head_snap_id: string; version_seq: number;
    hlc: { wall_ms: number; counter: number } }          // HLC of head snapshot

snapshot.get({ snap_id: string }) ->
  { snap_id: string; wp_id: string; parent_snap_id?: string;
    root_tree_sha256: string;                             // lowercase hex
    hlc: { wall_ms: number; counter: number } }

tree.list({ wp_id: string; base_snap_id: string; dir_path: string;
            cursor?: string; limit?: number }) ->
  { items: Array<{ path: string; name: string; kind: "file"|"dir";
                   size?: number; exec?: boolean;
                   blob_sha256?: string; tree_sha256?: string }>;
    next_cursor?: string; has_more: boolean }

trace.query({ session_id?: string; branch_id?: string;
              time_range?: { from_hlc?: Hlc; to_hlc?: Hlc };
              cursor?: string; limit?: number }) ->
  { items: SpanRow[]; events: SpanEventRow[];
    next_cursor?: string; has_more: boolean }
  // SpanRow / SpanEventRow = DDL columns of trace_span_starts(+ends) / trace_span_events

fs.grep({ wp_id: string; base_snap_id: string; pattern: string; path_prefix?: string;
          cursor?: string; limit?: number }) ->
  { items: Array<{ path: string; line: number; text: string }>;
    next_cursor?: string; has_more: boolean }
```
Errors: `ErrUnknownSnapshot`, `ErrUnknownWorkspace`, `ErrPathRejected`, `ErrCursorInvalid` (reuse §1.2 / §1.5 codes).

## 2. Notifications (`/rpc/events`, SSE via `fetch`+`ReadableStream` — never native `EventSource`)

| Event | Payload (ids + HLC only) |
|---|---|
| `session.changed` | `{ session_id, wait_state?, active_context_id? }` |
| `wait_state.changed` | `{ session_id, wait_state, wait_reason_json? }` |
| `snapshot.committed` | `{ branch_id, new_snap_id, tx_seq, hlc }` |
| `context.event_appended` | `{ context_id, seq, turn_id }` |
| `span.opened` / `span.closed` | `{ span_id, session_id?, name, start_hlc, end_hlc? }` |
| `approval.requested` | `{ ticket_id, session_id, tier }` |
| `stream.delta` | `{ context_id, turn_id, call_id?, block_index, delta }` — the ONLY payload-bearing event |
| `drift.reconciled` | `{ wp_id, hlc }` — external host edits reconciled at restart |

Reconnect rule: client re-sends `last_seen: { hlc?, seq? }` per stream; server replays missed notifications from that cursor. `stream.delta` is ephemeral and never replayed — gaps surface via `context.event_appended` refetch.

## 3. Error Envelope (pinned)

```json
{ "jsonrpc": "2.0", "id": 42, "error": { "code": -32000, "message": "ErrSeqBlocked",
  "data": { "err": "ErrSeqBlocked", "detail": { "context_id": "...", "expected_seq": 17,
            "blocking_status": "UNKNOWN_INTERRUPTED" } } } }
```
`code` is always `-32000` (server error band); the machine-readable contract is `data.err` ∈ the per-method error sets above. Unknown `err` values must be treated as fatal client bugs.

## Changelog
- 2026-12-02: Initial pin (derived from `frontend.md` §2–§3 + `schema_and_contracts.md` DDL; closes the tools/list spec gap).
- 2026-12-02: §1.7 UI extensions — promote `branch.head` / `snapshot.get` / `tree.list` / `trace.query` / `fs.grep` from SPA EXTENSION deviations into the pinned port.
- 2026-12-08: C1 minimal slice — append-only `session_entries`; `session.create(context_id?)`; `session.append/read/grep/glob/archive`; `context.create`; `context.archive`; full paginated `context.grep`; read/grep on archived contexts; `ErrContextNotFound`. Pinned context seal: `system_summary` + `[{kind:"text",text:"archive_marker"}]`. C3 authenticated `writer_principal` attribution remains a gap; no permission enforcement. No `context.glob`, `session.compact`, `session.resume`, retry, or child spawn added.
