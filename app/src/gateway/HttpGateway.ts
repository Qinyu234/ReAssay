/**
 * Live Host Gateway client — JSON-RPC when `VITE_REASSAY_RPC` is set (`frontend.md` §2).
 */

import type {
  ApprovalDecideArgs,
  ApprovalListArgs,
  ContextAppendArgs,
  ContextReadArgs,
  ContextReadResult,
  ContextSendArgs,
  EhDiffArgs,
  EhForkArgs,
  EhQueryArgs,
  EhReconstructArgs,
  EhRollbackArgs,
  FsCatArgs,
  FsGrepArgs,
  FsSedRArgs,
  GatewayClient,
  HandshakeResult,
  Page,
  SessionListArgs,
  TraceQueryArgs,
  TraceQueryResult,
  TreeListArgs,
  TreeEntryItem,
} from './client';
import type {
  BranchRow,
  EhDiffResult,
  ForkResult,
  GrantRow,
  Hlc,
  Notification,
  NotificationFilter,
  ReconstructResult,
  RollbackResult,
  SessionRow,
  SnapshotInfo,
  Ticket,
  TicketDecision,
  TxLogRow,
} from './types';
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
import { jsonRpcCall, rememberAdminTokenFromHandshake } from './rpcTransport';
import { subscribeSse } from './sseSubscribe';
import type { BranchHead } from './client';

export class HttpGateway implements GatewayClient {
  constructor(private readonly baseUrl: string) {}

  private invoke<T>(method: string, params?: unknown): Promise<T> {
    return jsonRpcCall<T>(this.baseUrl, method, params ?? {});
  }

  'workspace.list_roots'(args: { wp_id: string }) {
    return this.invoke<{ roots: import('./types').WorkspaceRoot[] }>('workspace.list_roots', args);
  }

  'eh.query'(args: EhQueryArgs): Promise<Page<TxLogRow>> {
    return this.invoke('eh.query', args);
  }

  'eh.diff'(args: EhDiffArgs): Promise<EhDiffResult> {
    return this.invoke('eh.diff', args);
  }

  'eh.reconstruct'(args: EhReconstructArgs): Promise<ReconstructResult> {
    return this.invoke('eh.reconstruct', args);
  }

  'eh.fork'(args: EhForkArgs): Promise<ForkResult> {
    return this.invoke('eh.fork', args);
  }

  'eh.rollback_to'(args: EhRollbackArgs): Promise<RollbackResult> {
    return this.invoke('eh.rollback_to', args);
  }

  'branch.list'(args: { wp_id: string }): Promise<{ branches: BranchRow[] }> {
    return this.invoke('branch.list', args);
  }

  'session.list'(args: SessionListArgs): Promise<Page<SessionRow>> {
    return this.invoke('session.list', args);
  }

  'session.get'(args: { session_id: string }): Promise<SessionRow> {
    return this.invoke('session.get', args);
  }

  'context.read'(args: ContextReadArgs): Promise<ContextReadResult> {
    return this.invoke('context.read', args);
  }

  'context.grep'(args: { context_id: string; pattern: string }) {
    return this.invoke<{
      matches: { seq: number; block_index: number; start: number; end: number }[];
    }>('context.grep', args);
  }

  'context.append'(args: ContextAppendArgs) {
    return this.invoke<{ seq: number }>('context.append', args);
  }

  'context.send'(args: ContextSendArgs) {
    return this.invoke<{ reservation_id: string; status: 'IN_FLIGHT' }>('context.send', args);
  }

  'approval.list'(args: ApprovalListArgs): Promise<Page<Ticket>> {
    return this.invoke('approval.list', args);
  }

  'approval.decide'(args: ApprovalDecideArgs): Promise<TicketDecision> {
    return this.invoke('approval.decide', args);
  }

  'session.grant.get'(args: { session_id: string }): Promise<{ grants: GrantRow[] }> {
    return this.invoke('session.grant.get', args);
  }

  fs_cat(args: FsCatArgs) {
    return this.invoke<{ content_base64: string; truncated: boolean }>('fs_cat', args);
  }

  fs_sed_r(args: FsSedRArgs) {
    return this.invoke<{ lines: string[]; total_lines: number }>('fs_sed_r', args);
  }

  'tree.list'(args: TreeListArgs): Promise<Page<TreeEntryItem>> {
    return this.invoke('tree.list', args);
  }

  'trace.query'(args: TraceQueryArgs): Promise<TraceQueryResult> {
    return this.invoke('trace.query', args);
  }

  'snapshot.get'(args: { snap_id: string }): Promise<SnapshotInfo> {
    return this.invoke('snapshot.get', args);
  }

  'branch.head'(args: { branch_id: string }): Promise<BranchHead> {
    return this.invoke('branch.head', args);
  }

  'fs.grep'(args: FsGrepArgs) {
    return this.invoke<{
      items: { path: string; line: number; text: string }[];
      next_cursor?: string;
      has_more: boolean;
    }>('fs.grep', args);
  }

  subscribe(
    events: NotificationFilter[] | '*',
    listener: (n: Notification) => void,
    lastSeen?: { hlc?: Hlc; seq?: number },
  ): () => void {
    return subscribeSse(this.baseUrl, events, listener, lastSeen);
  }

  async handshake(): Promise<HandshakeResult> {
    const result = await jsonRpcCall<HandshakeResult>(
      this.baseUrl,
      'handshake',
      {},
      {
        skipAdminToken: true,
      },
    );
    rememberAdminTokenFromHandshake(result);
    return result;
  }

  defaultContext() {
    return this.invoke<{ wp_id: string; branch_id: string; snap_id: string; hlc: Hlc }>(
      'defaultContext',
      {},
    );
  }

  'meta.workspaces.list'(): Promise<Page<MetaWorkspaceRow>> {
    return this.invoke('meta.workspaces.list', {});
  }

  'meta.workspaces.create'(args: MetaWorkspaceCreateArgs): Promise<MetaWorkspaceRow> {
    return this.invoke('meta.workspaces.create', args);
  }

  'meta.roots.list'(args: { wp_id: string }): Promise<Page<MetaRootRow>> {
    return this.invoke('meta.roots.list', args);
  }

  'meta.roots.add'(args: MetaRootsAddArgs): Promise<MetaRootRow> {
    return this.invoke('meta.roots.add', args);
  }

  'meta.roots.remove'(args: MetaRootsRemoveArgs): Promise<{ removed: true }> {
    return this.invoke('meta.roots.remove', args);
  }

  'meta.presets.list'(): Promise<Page<MetaPresetRow>> {
    return this.invoke('meta.presets.list', {});
  }

  'meta.presets.upsert'(args: MetaPresetUpsertArgs): Promise<MetaPresetRow> {
    return this.invoke('meta.presets.upsert', args);
  }

  'meta.endpoints.list'(): Promise<Page<MetaEndpointRow>> {
    return this.invoke('meta.endpoints.list', {});
  }

  'meta.endpoints.upsert'(args: MetaEndpointUpsertArgs): Promise<MetaEndpointRow> {
    return this.invoke('meta.endpoints.upsert', args);
  }

  'meta.app_connectors.list'(): Promise<Page<MetaAppConnectorRow>> {
    return this.invoke('meta.app_connectors.list', {});
  }

  'meta.app_connectors.upsert'(args: MetaAppConnectorUpsertArgs): Promise<MetaAppConnectorRow> {
    return this.invoke('meta.app_connectors.upsert', args);
  }
}
