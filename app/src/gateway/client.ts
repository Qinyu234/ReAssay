/**
 * `GatewayClient` — the single typed seam between the SPA and the Host Gateway.
 *
 * Method names and shapes are the pinned port in `docs/api_contract.md` §1:
 * snake_case method ids, snake_case params, `{ items, next_cursor?, has_more }`
 * on every list, `limit` capped at 200. Anything not in that document is marked
 * `EXTENSION` in `types.ts` and listed in `app/README.md`.
 *
 * The SPA is a pure read/projection client (`frontend.md` Hard Boundary): no
 * SQLite handle, no blob access, no history computation.
 */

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
  EhDiffObject,
  EhDiffResult,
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

/** Pinned page-size cap (`api_contract.md` header). Server MUST reject larger. */
export const MAX_PAGE_SIZE = 200;

/** Every list response in the port. */
export interface Page<T> {
  items: T[];
  next_cursor?: string;
  has_more: boolean;
}

export interface PageArgs {
  /** Opaque keyset cursor (JCS of the last row's key tuple). */
  cursor?: string;
  limit?: number;
}

/** `eh.query` scope. `node` inspects one node; `branch` one lane; `workspace` all. */
export type EhScope = 'branch' | 'node' | 'workspace';

export interface EhQueryArgs extends PageArgs {
  wp_id: string;
  branch_id?: string;
  /** Half-open `[from_hlc, to_hlc)`. */
  time_range?: { from_hlc?: Hlc; to_hlc?: Hlc };
  scope?: EhScope;
  filter?: { is_reversible?: 0 | 1; writer_principal?: string };
}

export interface EhDiffArgs {
  object: EhDiffObject;
  a: SnapRef;
  b: SnapRef;
}

export interface EhReconstructArgs {
  snap_id: string;
  /** Present → the response carries `file` instead of `tree`. */
  path?: string;
}

export interface EhForkArgs {
  snap_id: string;
  target_mount_path: string;
  principal_token: string;
}

export interface EhRollbackArgs {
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
  /** `1..BoundarySeq` — the exact projected prefix of the last send. */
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
  /** Required iff `tier = 3` or the ticket widens egress. */
  typed_confirmation?: string;
}

export interface FsCatArgs {
  path: string;
  base_snap_id: string;
}

export interface FsSedRArgs {
  path: string;
  base_snap_id: string;
  /** 1-based inclusive; the window is capped at 2000 lines. */
  start_line: number;
  end_line: number;
}

/* ------------------------------------------------------------------ */
/* EXTENSION surfaces (no method in api_contract.md; see README)        */
/* ------------------------------------------------------------------ */

/** Lazy directory expansion — the payload rule from `frontend.md` §1. */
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
  /* §1.1 */
  'workspace.list_roots'(args: { wp_id: string }): Promise<{ roots: WorkspaceRoot[] }>;

  /* §1.2 */
  'eh.query'(args: EhQueryArgs): Promise<Page<TxLogRow>>;
  'eh.diff'(args: EhDiffArgs): Promise<EhDiffResult>;
  'eh.reconstruct'(args: EhReconstructArgs): Promise<ReconstructResult>;
  'eh.fork'(args: EhForkArgs): Promise<ForkResult>;
  'eh.rollback_to'(args: EhRollbackArgs): Promise<RollbackResult>;
  'branch.list'(args: { wp_id: string }): Promise<{ branches: BranchRow[] }>;

  /* §1.3 */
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

  /* §1.4 */
  'approval.list'(args: ApprovalListArgs): Promise<Page<Ticket>>;
  'approval.decide'(args: ApprovalDecideArgs): Promise<TicketDecision>;
  'session.grant.get'(args: { session_id: string }): Promise<{ grants: GrantRow[] }>;

  /* §1.5 */
  fs_cat(args: FsCatArgs): Promise<{ content_base64: string; truncated: boolean }>;
  fs_sed_r(args: FsSedRArgs): Promise<{ lines: string[]; total_lines: number }>;

  /* EXTENSION */
  'tree.list'(args: TreeListArgs): Promise<Page<TreeEntryItem>>;
  'trace.query'(args: TraceQueryArgs): Promise<TraceQueryResult>;
  'snapshot.get'(args: { snap_id: string }): Promise<SnapshotInfo>;
  'branch.head'(args: { branch_id: string }): Promise<BranchHead>;
  'fs.grep'(args: FsGrepArgs): Promise<{
    items: { path: string; line: number; text: string }[];
    next_cursor?: string;
    has_more: boolean;
  }>;

  /**
   * §2 notification pipe. Returns an unsubscribe function. The real
   * implementation is an SSE `fetch` + `ReadableStream` reader (never native
   * `EventSource`), reconnecting with `last_seen: { hlc?, seq? }`.
   */
  subscribe(
    events: NotificationFilter[] | '*',
    listener: (n: Notification) => void,
    lastSeen?: { hlc?: Hlc; seq?: number },
  ): () => void;

  /** Per-boot admin-token handshake (§2 of frontend.md). */
  handshake(): Promise<HandshakeResult>;

  /** Cold-start cursor defaults so a deep link with no `?at=` still renders. */
  defaultContext(): Promise<{ wp_id: string; branch_id: string; snap_id: string; hlc: Hlc }>;

  /* §1.6 meta (admin token) */
  'meta.workspaces.list'(): Promise<Page<MetaWorkspaceRow>>;
  'meta.workspaces.create'(args: MetaWorkspaceCreateArgs): Promise<MetaWorkspaceRow>;
  'meta.roots.list'(args: { wp_id: string }): Promise<Page<MetaRootRow>>;
  'meta.roots.add'(args: MetaRootsAddArgs): Promise<MetaRootRow>;
  'meta.roots.remove'(args: MetaRootsRemoveArgs): Promise<{ removed: true }>;
  'meta.presets.list'(): Promise<Page<MetaPresetRow>>;
  'meta.presets.upsert'(args: MetaPresetUpsertArgs): Promise<MetaPresetRow>;
  'meta.endpoints.list'(): Promise<Page<MetaEndpointRow>>;
  'meta.endpoints.upsert'(args: MetaEndpointUpsertArgs): Promise<MetaEndpointRow>;
  'meta.app_connectors.list'(): Promise<Page<MetaAppConnectorRow>>;
  'meta.app_connectors.upsert'(args: MetaAppConnectorUpsertArgs): Promise<MetaAppConnectorRow>;
}

/** One row of `tree.list` — `path` is mount-qualified so the tree is flat-keyed. */
export interface TreeEntryItem {
  path: string;
  name: string;
  kind: 'file' | 'dir';
  size?: number;
  exec?: boolean;
  blob_sha256?: string;
  tree_sha256?: string;
  /** Set when this subtree belongs to a copy mount (`workspace_copy_mounts`). */
  copy_mount_path?: string;
}

export interface HandshakeResult {
  gateway_version: string;
  /** Memory-only admin token for human-plane RPCs; re-fetched on reload. */
  admin_token: string;
  boot_id: string;
  expires_at_ms: number;
  wp_ids: string[];
  /** Visible in the UI: the mock must never disguise itself as a live gateway. */
  mode: 'mock' | 'live';
}

/** Tier → colour/shape class, used by both the approval card and the Time Tree. */
export function tierClass(tier: TicketTier): 'read' | 'write' | 'destructive' {
  if (tier === 3) return 'destructive';
  if (tier === 0) return 'read';
  return 'write';
}
