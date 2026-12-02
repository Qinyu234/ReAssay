/**
 * Wire types for the Gateway RPC port.
 *
 * Source of truth: `docs/api_contract.md` (pinned). Column names are the DDL
 * names from `schema_and_contracts.md` §1, snake_case on the wire.
 *
 * Sections marked `EXTENSION` are additive shapes the contract leaves
 * undefined (`TreeEntries`, span rows, tool-result paging, ticket egress
 * detail). They are documented in `app/README.md` under "Spec deviations".
 */

/** Central 2-tuple HLC — `(hlc_wall_ms, hlc_counter)` everywhere on the wire. */
export interface Hlc {
  wall_ms: number;
  counter: number;
}

/* ------------------------------------------------------------------ */
/* §1.2 execution history                                              */
/* ------------------------------------------------------------------ */

/**
 * `eh.query` item. Exactly the pinned projection of a `tx_log` row.
 * `changed_path_count` replaces any need to ship `write_set_json` to the UI.
 */
export interface TxLogRow {
  tx_seq: number;
  branch_id: string;
  hlc_wall_ms: number;
  hlc_counter: number;
  base_snap_id: string;
  new_snap_id: string;
  writer_principal: string;
  is_reversible: 0 | 1;
  changed_path_count: number;
  invocation_ids: string[];
  /** EXTENSION: only populated for `is_reversible = 0` rows (descriptor_json). */
  descriptor_json?: string | null;
  /** EXTENSION: one-line writer summary, for node tooltips and group headers. */
  summary?: string;
}

/** `SnapRef` — a snapshot is addressed by id *or* by HLC, never both. */
export type SnapRef = { snap_id: string } | { hlc: Hlc };

/** Git-shaped unified hunk: `lines[]` keep their leading `' '`, `'+'`, `'-'`. */
export interface Hunk {
  old_start: number;
  old_lines: number;
  new_start: number;
  new_lines: number;
  lines: string[];
}

export interface ChangedPath {
  path: string;
  kind: 'added' | 'removed' | 'modified';
  /** Omitted unless ≤50 changed paths in the whole diff. */
  hunks?: Hunk[];
}

export interface EhDiffResult {
  changed_paths: ChangedPath[];
}

export type EhDiffObject =
  | { kind: 'path'; ref: string }
  | { kind: 'snapshot'; ref: string }
  | { kind: 'workspace'; ref: string };

/** EXTENSION (undefined in contract): one level of a Merkle tree, keyset by path. */
export interface TreeEntry {
  name: string;
  path: string;
  kind: 'file' | 'dir';
  size?: number;
  exec?: boolean;
  blob_sha256?: string;
  tree_sha256?: string;
}

/** EXTENSION (undefined in contract): paginated directory level. */
export interface TreeEntries {
  snap_id: string;
  dir_path: string;
  items: TreeEntry[];
  next_cursor?: string;
  has_more: boolean;
}

export interface ReconstructResult {
  snap_id: string;
  tree?: TreeEntries;
  file?: { content_base64: string; truncated: boolean };
}

export interface ForkResult {
  branch_id: string;
  copy_mount_id: string;
  new_snap_id: string;
}

export type RollbackObjectKind = 'workspace' | 'conversation' | 'both';

export interface RollbackResult {
  new_snap_id: string;
  crossed_irreversible: TxLogRow[];
}

export interface SnapshotInfo {
  snap_id: string;
  wp_id: string;
  parent_snap_id?: string;
  root_tree_sha256: string;
  hlc: Hlc;
}

export interface BranchHead {
  branch_id: string;
  head_snap_id: string;
  hlc: Hlc;
  version_seq: number;
}

/** `branch.list` item — pinned to the DDL columns. */
export interface BranchRow {
  branch_id: string;
  parent_branch_id?: string;
  head_snap_id: string;
  fork_snap_id?: string;
  version_seq: number;
  /** EXTENSION: resolved head HLC so the status bar needs no second call. */
  head_hlc?: Hlc;
  /** EXTENSION: display label (`harbor/main`). */
  label?: string;
}

/** `workspace.list_roots` item — `meta_workspace_roots` ∪ `workspace_copy_mounts`. */
export interface WorkspaceRoot {
  mount_path: string;
  host_path: string;
  is_private: 0 | 1;
  live: boolean;
  copy_of_snap_id?: string;
}

/* ------------------------------------------------------------------ */
/* §1.3 Session & context                                              */
/* ------------------------------------------------------------------ */

export type WaitState = 'Ready' | 'WaitingTool' | 'WaitingHuman' | 'Stopped';

export interface ModelSpec {
  provider: string;
  endpoint_id: string;
  model_id: string;
  reasoning_config?: Record<string, unknown>;
}

export interface SessionRow {
  session_id: string;
  wp_id: string;
  branch_id: string;
  parent_session_id?: string;
  active_context_id: string;
  wait_state: WaitState;
  wait_reason_json?: unknown;
  tainted_private: 0 | 1;
  model_spec: ModelSpec;
  /** EXTENSION: derived from the first `trace_span_starts` row for the session list. */
  first_hlc?: Hlc;
  /** EXTENSION: `sessions.active_turn_id` — needed for the WaitingTool strip. */
  active_turn_id?: string;
}

export type Block =
  | { kind: 'text'; text: string }
  | { kind: 'tool_call'; call_id: string; name: string; args_json: string }
  | { kind: 'tool_result'; call_id: string; output_ref: string; truncated: boolean }
  | { kind: 'opaque'; opaque_origin_tag: string; byte_len: number };

export type ContextRole = 'user' | 'assistant' | 'tool' | 'system_summary';

export interface ContextEvent {
  seq: number;
  role: ContextRole;
  blocks: Block[];
  input_snap_id?: string;
  output_snap_id?: string;
  turn_id: string;
  /** EXTENSION: event HLC, for cross-surface time alignment. */
  hlc?: Hlc;
}

/* ------------------------------------------------------------------ */
/* §1.4 Approvals                                                      */
/* ------------------------------------------------------------------ */

/** Tier maps 1:1 to `session_grants` classes (§7.2 of frontend.md). */
export type TicketTier = 0 | 1 | 2 | 3;

export interface Ticket {
  ticket_id: string;
  session_id: string;
  op: string;
  /** The exact rewritten concrete args, rendered verbatim above the buttons. */
  args_human: string;
  args_sha256: string;
  tier: TicketTier;
  is_reversible: 0 | 1;
  tainted_private: 0 | 1;
  wp_scopes: string[];
  expires_at_ms: number;
  intent?: string;
  /** EXTENSION: payload class detail required by the typed-egress dialog (§7.3). */
  egress?: {
    invariant: string;
    payload_class: string;
    hosts: string[];
    access_mode: string;
    /** The literal the human must type (endpoint or app name). */
    typed_token: string;
  };
  /** EXTENSION: turn the approval belongs to, for `allow_for_turn`. */
  turn_id?: string;
  /** EXTENSION: affected path prefixes with file counts, for the card subtitle. */
  affected?: { prefix: string; files: number }[];
}

export type ApprovalDecision = 'allow_once' | 'allow_for_turn' | 'deny';

export interface TicketDecision {
  ticket_id: string;
  status: 'approved' | 'denied';
}

export interface GrantRow {
  grant_id: string;
  class: TicketTier;
  wp_scopes: string[];
  net_domains: string[];
  allowed_endpoints: string[];
  allowed_apps: string[];
}

/* ------------------------------------------------------------------ */
/* §1.5 Filesystem reads                                               */
/* ------------------------------------------------------------------ */

export interface FsCatResult {
  content_base64: string;
  truncated: boolean;
}

export interface FsSedRResult {
  lines: string[];
  total_lines: number;
}

/* ------------------------------------------------------------------ */
/* EXTENSION: trace reads (F3 needs spans; the contract has no method)  */
/* ------------------------------------------------------------------ */

export type SpanKind = 'INTERNAL' | 'CLIENT' | 'SERVER';
export type SpanStatusCode = 'UNSET' | 'OK' | 'ERROR';

export interface SpanRow {
  trace_id: string;
  span_id: string;
  parent_span_id?: string;
  name: string;
  kind: SpanKind;
  start_time_ns: number;
  hlc_wall_ms: number;
  hlc_counter: number;
  session_id?: string;
  branch_id?: string;
  context_id?: string;
  context_seq?: number;
  tx_seq?: number;
  input_snap_id?: string;
  tainted_private: 0 | 1;
  status_code: SpanStatusCode;
  /** Absent while the span is open — the card ticks from `start_time_ns`. */
  end_time_ns?: number;
  output_snap_id?: string;
  attributes?: Record<string, unknown>;
}

export interface SpanEventRow {
  event_id: number;
  span_id: string;
  name: string;
  time_ns: number;
  hlc_wall_ms: number;
  hlc_counter: number;
  attributes?: Record<string, unknown>;
}

/* ------------------------------------------------------------------ */
/* §2 Notifications — ids + HLC only, `stream.delta` the sole exception */
/* ------------------------------------------------------------------ */

export type Notification =
  | {
      event: 'session.changed';
      session_id: string;
      wait_state?: WaitState;
      active_context_id?: string;
      hlc: Hlc;
    }
  | {
      event: 'wait_state.changed';
      session_id: string;
      wait_state: WaitState;
      wait_reason_json?: unknown;
      hlc: Hlc;
    }
  | {
      event: 'snapshot.committed';
      branch_id: string;
      new_snap_id: string;
      tx_seq: number;
      hlc: Hlc;
    }
  | { event: 'context.event_appended'; context_id: string; seq: number; turn_id: string; hlc: Hlc }
  | {
      event: 'span.opened' | 'span.closed';
      span_id: string;
      session_id?: string;
      name: string;
      start_hlc: Hlc;
      end_hlc?: Hlc;
    }
  | { event: 'approval.requested'; ticket_id: string; session_id: string; tier: TicketTier }
  | {
      event: 'stream.delta';
      context_id: string;
      turn_id: string;
      call_id?: string;
      block_index: number;
      delta: string;
    }
  | { event: 'drift.reconciled'; wp_id: string; hlc: Hlc };

export type NotificationEvent = Notification['event'];

/** Wildcard accepted by subscribe — every event, including future ones. */
export type NotificationFilter = NotificationEvent | '*';

/* ------------------------------------------------------------------ */
/* §3 Error envelope                                                   */
/* ------------------------------------------------------------------ */

/** Pinned machine codes from `api_contract.md` §1 + documented EXTENSIONS. */
export type GatewayErrorCode =
  // §1.1
  | 'ErrUnknownWorkspace'
  // §1.2
  | 'ErrUnknownSnapshot'
  | 'ErrAmbiguousHlc'
  | 'ErrMountPathCollision'
  | 'ErrStaleBranch'
  | 'ErrCrossesIrreversible'
  // §1.3
  | 'ErrArchivedContext'
  | 'ErrIdempotencyPayloadMismatch'
  | 'ErrSeqBlocked'
  | 'ErrTaintedEgress'
  // §1.4
  | 'ErrTicketExpired'
  | 'ErrTicketConsumed'
  | 'ErrConfirmationMismatch'
  // §1.5
  | 'ErrPathRejected'
  | 'ErrUnauthorizedScope'
  | 'ErrStaleBaseSnap'
  // EXTENSION: pagination + generic validation
  | 'ErrCursorInvalid'
  | 'ErrLimitExceeded'
  | 'ErrNotFound'
  | 'ErrTransport';
