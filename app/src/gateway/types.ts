export interface Hlc {
  wall_ms: number;
  counter: number;
}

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
  descriptor_json?: string | null;
  summary?: string;
}

export type SnapRef = { snap_id: string } | { hlc: Hlc };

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
  hunks?: Hunk[];
}

export interface HistoryDiffResult {
  changed_paths: ChangedPath[];
}

export type HistoryDiffObject =
  | { kind: 'path'; ref: string }
  | { kind: 'snapshot'; ref: string }
  | { kind: 'workspace'; ref: string };

export interface TreeEntry {
  name: string;
  path: string;
  kind: 'file' | 'dir';
  size?: number;
  exec?: boolean;
  blob_sha256?: string;
  tree_sha256?: string;
}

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

export interface BranchRow {
  branch_id: string;
  parent_branch_id?: string;
  head_snap_id: string;
  fork_snap_id?: string;
  version_seq: number;
  head_hlc?: Hlc;
  label?: string;
}

export interface WorkspaceRoot {
  mount_path: string;
  host_path: string;
  is_private: 0 | 1;
  live: boolean;
  copy_of_snap_id?: string;
}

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
  first_hlc?: Hlc;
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
  hlc?: Hlc;
}

export type TicketTier = 0 | 1 | 2 | 3;

export interface Ticket {
  ticket_id: string;
  session_id: string;
  op: string;
  args_human: string;
  args_json?: string | null;
  args_sha256: string;
  tier: TicketTier;
  is_reversible: 0 | 1;
  tainted_private: 0 | 1;
  wp_scopes: string[];
  expires_at_ms: number;
  intent?: string;
  egress?: {
    invariant: string;
    payload_class: string;
    hosts: string[];
    access_mode: string;
    typed_token: string;
  };
  turn_id?: string;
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

export interface FsCatResult {
  content_base64: string;
  truncated: boolean;
}

export interface FsSedRResult {
  lines: string[];
  total_lines: number;
}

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

export type NotificationFilter = NotificationEvent | '*';

export type GatewayErrorCode =
  | 'ErrUnknownWorkspace'
  | 'ErrUnknownSnapshot'
  | 'ErrAmbiguousHlc'
  | 'ErrMountPathCollision'
  | 'ErrStaleBranch'
  | 'ErrCrossesIrreversible'
  | 'ErrArchivedContext'
  | 'ErrIdempotencyPayloadMismatch'
  | 'ErrSeqBlocked'
  | 'ErrTaintedEgress'
  | 'ErrTicketExpired'
  | 'ErrTicketConsumed'
  | 'ErrConfirmationMismatch'
  | 'ErrPathRejected'
  | 'ErrUnauthorizedScope'
  | 'ErrStaleBaseSnap'
  | 'ErrCursorInvalid'
  | 'ErrLimitExceeded'
  | 'ErrNotFound'
  | 'ErrTransport';
