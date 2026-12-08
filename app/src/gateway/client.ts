import type {
  MetaAppConnectorRow,
  MetaAppConnectorUpsertArgs,
  MetaEndpointRow,
  MetaEndpointUpsertArgs,
  MetaPresetRow,
  MetaPresetUpsertArgs,
  MetaRootRow,
  MetaRootsAddArgs,
  MetaRootsRemoveArgs,
  MetaWorkspaceCreateArgs,
  MetaWorkspaceRow,
} from './metaTypes';
import type {
  BranchRow,
  ContextEvent,
  HistoryDiffObject,
  HistoryDiffResult,
  ForkResult,
  GrantRow,
  Hlc,
  Notification,
  NotificationFilter,
  ReconstructResult,
  RollbackObjectKind,
  RollbackResult,
  SessionRow,
  SnapRef,
  SpanEventRow,
  SpanRow,
  Ticket,
  TicketDecision,
  TicketTier,
  TxLogRow,
  WaitState,
  WorkspaceRoot,
} from './types';

export const MAX_PAGE_SIZE = 200;

export interface Page<T> {
  items: T[];
  next_cursor?: string;
  has_more: boolean;
}

export interface PageArgs {
  cursor?: string;
  limit?: number;
}

export type HistoryScope = 'branch' | 'node' | 'workspace';

export interface HistoryQueryArgs extends PageArgs {
  wp_id: string;
  branch_id?: string;
  time_range?: { from_hlc?: Hlc; to_hlc?: Hlc };
  scope?: HistoryScope;
  filter?: { is_reversible?: 0 | 1; writer_principal?: string };
}

export interface HistoryDiffArgs {
  object: HistoryDiffObject;
  a: SnapRef;
  b: SnapRef;
}

export interface HistoryReconstructArgs {
  snap_id: string;
  path?: string;
}

export interface HistoryForkArgs {
  snap_id: string;
  target_mount_path: string;
  principal_token: string;
}

export interface HistoryRollbackArgs {
  object: { kind: RollbackObjectKind; ref: string };
  target: { tx_seq?: number; hlc?: Hlc };
  principal_token: string;
}

export interface SessionListArgs extends PageArgs {
  wp_id?: string;
  wait_state?: WaitState;
}

export interface ContextReadArgs extends PageArgs {
  context_id: string;
  from_seq?: number;
  to_seq?: number;
}

export interface ContextReadResult extends Page<ContextEvent> {
  boundary_seq: number;
}

export interface ContextAppendArgs {
  context_id: string;
  role: 'user';
  text: string;
  principal_token: string;
}

export interface ContextSendArgs {
  context_id: string;
  idempotency_key: string;
  principal_token: string;
}

export interface ApprovalListArgs extends PageArgs {
  status?: 'pending' | 'decided';
}

export interface ApprovalDecideArgs {
  ticket_id: string;
  decision: 'allow_once' | 'allow_for_turn' | 'deny';
  typed_confirmation?: string;
}

export interface FsCatArgs {
  path: string;
  base_snap_id: string;
}

export interface FsSedRArgs {
  path: string;
  base_snap_id: string;
  start_line: number;
  end_line: number;
}

export interface TreeListArgs extends PageArgs {
  wp_id: string;
  base_snap_id: string;
  dir_path: string;
}

export interface TraceQueryArgs extends PageArgs {
  session_id?: string;
  branch_id?: string;
  time_range?: { from_hlc?: Hlc; to_hlc?: Hlc };
}

export interface TraceQueryResult extends Page<SpanRow> {
  events: SpanEventRow[];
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

export interface FsGrepArgs {
  wp_id: string;
  base_snap_id: string;
  pattern: string;
  path_prefix?: string;
}

export interface GatewayClient {
  'workspace.list_roots'(args: { wp_id: string }): Promise<{ roots: WorkspaceRoot[] }>;

  'history.query'(args: HistoryQueryArgs): Promise<Page<TxLogRow>>;
  'history.diff'(args: HistoryDiffArgs): Promise<HistoryDiffResult>;
  'history.reconstruct'(args: HistoryReconstructArgs): Promise<ReconstructResult>;
  'history.fork'(args: HistoryForkArgs): Promise<ForkResult>;
  'history.rollback_to'(args: HistoryRollbackArgs): Promise<RollbackResult>;
  'branch.list'(args: { wp_id: string }): Promise<{ branches: BranchRow[] }>;

  'session.list'(args: SessionListArgs): Promise<Page<SessionRow>>;
  'session.get'(args: { session_id: string }): Promise<SessionRow>;
  'context.read'(args: ContextReadArgs): Promise<ContextReadResult>;
  'context.grep'(args: { context_id: string; pattern: string }): Promise<{
    matches: { seq: number; block_index: number; start: number; end: number }[];
  }>;
  'context.append'(args: ContextAppendArgs): Promise<{ seq: number }>;
  'context.send'(args: ContextSendArgs): Promise<{
    reservation_id: string;
    status: 'IN_FLIGHT';
  }>;

  'approval.list'(args: ApprovalListArgs): Promise<Page<Ticket>>;
  'approval.decide'(args: ApprovalDecideArgs): Promise<TicketDecision>;
  'session.grant.get'(args: { session_id: string }): Promise<{ grants: GrantRow[] }>;

  fs_cat(args: FsCatArgs): Promise<{ content_base64: string; truncated: boolean }>;
  fs_sed_r(args: FsSedRArgs): Promise<{ lines: string[]; total_lines: number }>;

  'tree.list'(args: TreeListArgs): Promise<Page<TreeEntryItem>>;
  'trace.query'(args: TraceQueryArgs): Promise<TraceQueryResult>;
  'snapshot.get'(args: { snap_id: string }): Promise<SnapshotInfo>;
  'branch.head'(args: { branch_id: string }): Promise<BranchHead>;
  'fs.grep'(args: FsGrepArgs): Promise<{
    items: { path: string; line: number; text: string }[];
    next_cursor?: string;
    has_more: boolean;
  }>;

  subscribe(
    events: NotificationFilter[] | '*',
    listener: (n: Notification) => void,
    lastSeen?: { hlc?: Hlc; seq?: number },
  ): () => void;

  handshake(): Promise<HandshakeResult>;

  defaultContext(): Promise<{ wp_id: string; branch_id: string; snap_id: string; hlc: Hlc }>;

  'meta.workspaces.list'(): Promise<Page<MetaWorkspaceRow>>;
  'meta.workspaces.create'(args: MetaWorkspaceCreateArgs): Promise<MetaWorkspaceRow>;
  'meta.roots.list'(args: { wp_id: string }): Promise<Page<MetaRootRow>>;
  'meta.roots.add'(args: MetaRootsAddArgs): Promise<MetaRootRow>;
  'meta.roots.remove'(args: MetaRootsRemoveArgs): Promise<{ removed: true }>;
  'meta.presets.list'(): Promise<Page<MetaPresetRow>>;
  'meta.presets.create'(args: MetaPresetUpsertArgs): Promise<MetaPresetRow>;
  'meta.endpoints.list'(): Promise<Page<MetaEndpointRow>>;
  'meta.endpoints.upsert'(args: MetaEndpointUpsertArgs): Promise<MetaEndpointRow>;
  'meta.app_connectors.list'(): Promise<Page<MetaAppConnectorRow>>;
  'meta.app_connectors.upsert'(args: MetaAppConnectorUpsertArgs): Promise<MetaAppConnectorRow>;
}

export interface TreeEntryItem {
  path: string;
  name: string;
  kind: 'file' | 'dir';
  size?: number;
  exec?: boolean;
  blob_sha256?: string;
  tree_sha256?: string;
  copy_mount_path?: string;
}

export interface HandshakeResult {
  gateway_version: string;
  admin_token: string;
  boot_id: string;
  expires_at_ms: number;
  wp_ids: string[];
  mode: 'mock' | 'live';
}

export function tierClass(tier: TicketTier): 'read' | 'write' | 'destructive' {
  if (tier === 3) return 'destructive';
  if (tier === 0) return 'read';
  return 'write';
}
