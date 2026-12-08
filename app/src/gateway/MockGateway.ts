import type {
  ApprovalDecideArgs,
  ApprovalListArgs,
  BranchHead,
  ContextAppendArgs,
  ContextReadArgs,
  ContextReadResult,
  ContextSendArgs,
  HistoryDiffArgs,
  HistoryForkArgs,
  HistoryQueryArgs,
  HistoryReconstructArgs,
  HistoryRollbackArgs,
  FsCatArgs,
  FsGrepArgs,
  FsSedRArgs,
  GatewayClient,
  HandshakeResult,
  Page,
  SessionListArgs,
  TraceQueryArgs,
  TraceQueryResult,
  TreeEntryItem,
  TreeListArgs,
} from './client';
import { GatewayError } from './errors';
import { paginate } from './pagination';
import type {
  BranchRow,
  ChangedPath,
  ContextEvent,
  HistoryDiffResult,
  ForkResult,
  GrantRow,
  Hlc,
  Notification,
  NotificationFilter,
  ReconstructResult,
  RollbackResult,
  SessionRow,
  SnapRef,
  SpanEventRow,
  SpanRow,
  Ticket,
  TicketDecision,
  TxLogRow,
  WorkspaceRoot,
} from './types';
import type {
  MetaAppConnectorUpsertArgs,
  MetaEndpointUpsertArgs,
  MetaPresetUpsertArgs,
  MetaRootsAddArgs,
  MetaRootsRemoveArgs,
  MetaWorkspaceCreateArgs,
} from './metaTypes';
import { buildWorld, MAIN_BRANCH, type MockWorld, type Snapshot } from './mockWorld';
import { buildSessions, buildSpans, type SessionData } from './mockSessions';
import { buildGrants, buildTickets, decideTicket } from './mockApprovals';
import {
  addRoot,
  buildMetaStore,
  createWorkspace,
  listAppConnectors,
  listEndpoints,
  listPresets,
  listRoots,
  listWorkspaces,
  removeRoot,
  upsertAppConnector,
  upsertEndpoint,
  upsertPreset,
  type MetaStore,
} from './mockMeta';

const ADMIN_TOKEN_TTL_MS = 12 * 60 * 1000;
const STREAM_STEP_MS = 45;
const STREAM_START_MS = 120;
const STREAM_SETTLE_MS = 200;

interface Listener {
  events: Set<NotificationFilter>;
  fn: (n: Notification) => void;
}

export class MockGateway implements GatewayClient {
  private readonly world: MockWorld;
  private readonly sessions: SessionData[];
  private readonly spans: SpanRow[];
  private readonly spanEvents: SpanEventRow[] = [];
  private readonly tickets: Ticket[];
  private readonly decided = new Map<string, TicketDecision['status']>();
  private readonly meta: MetaStore;
  private readonly listeners = new Set<Listener>();
  private readonly timers: Array<ReturnType<typeof setTimeout>> = [];
  private readonly nowMs: () => number;
  private readonly adminToken: string;
  private readonly bootId: string;
  private readonly branches: BranchRow[];
  private forkCount = 0;

  constructor(options: { now?: () => number } = {}) {
    this.nowMs = options.now ?? (() => Date.now());
    const now = this.nowMs();
    this.world = buildWorld(now);
    this.sessions = buildSessions(now);
    this.spans = buildSpans(this.sessions, now);
    this.tickets = buildTickets(now);
    this.meta = buildMetaStore(now);
    this.adminToken = `adm_${Math.random().toString(36).slice(2)}`;
    this.bootId = `boot_${Math.random().toString(36).slice(2)}`;
    this.branches = [
      {
        branch_id: MAIN_BRANCH,
        head_snap_id: this.world.head_snap_id,
        version_seq: this.world.tx.length,
      },
    ];
  }

  async 'workspace.list_roots'(args: { wp_id: string }): Promise<{ roots: WorkspaceRoot[] }> {
    this.assertWorkspace(args.wp_id);
    return { roots: this.world.roots.map((r) => ({ ...r })) };
  }

  async 'history.query'(args: HistoryQueryArgs): Promise<Page<TxLogRow>> {
    this.assertWorkspace(args.wp_id);
    const branch = args.branch_id ?? this.world.branch_id;
    const rows = this.world.tx
      .filter((r) => r.branch_id === branch)
      .filter((r) => !args.filter?.is_reversible || r.is_reversible === args.filter.is_reversible)
      .filter(
        (r) =>
          !args.filter?.writer_principal || r.writer_principal === args.filter.writer_principal,
      )
      .sort((a, b) => a.tx_seq - b.tx_seq);
    return paginate(rows, args.limit, args.cursor, (r) => ({ seq: r.tx_seq }));
  }

  async 'history.diff'(args: HistoryDiffArgs): Promise<HistoryDiffResult> {
    const a = this.resolveSnapRef(args.a);
    const b = this.resolveSnapRef(args.b);
    return { changed_paths: diffSnaps(a, b, args.object) };
  }

  async 'history.reconstruct'(args: HistoryReconstructArgs): Promise<ReconstructResult> {
    const snap = this.snapshotById(args.snap_id);
    if (args.path) {
      const content = snap.files[normalizePath(args.path)];
      if (content === undefined) throw new GatewayError('ErrPathRejected', { path: args.path });
      return {
        snap_id: snap.snap_id,
        file: { content_base64: encodeBase64(content), truncated: false },
      };
    }
    return { snap_id: snap.snap_id, tree: this.treeEntries(snap, '', undefined, 200) };
  }

  async 'history.fork'(args: HistoryForkArgs): Promise<ForkResult> {
    this.assertPrincipal(args.principal_token);
    const base = this.snapshotById(args.snap_id);
    this.forkCount += 1;
    const branch_id = `br_fork_${this.forkCount}`;
    const new_snap_id = `snap_fork_${this.forkCount}`;
    const hlc = this.nextHlc();
    this.world.snapshots.push({
      snap_id: new_snap_id,
      parent_snap_id: base.snap_id,
      hlc,
      files: { ...base.files },
    });
    this.branches.push({
      branch_id,
      parent_branch_id: this.world.branch_id,
      head_snap_id: new_snap_id,
      fork_snap_id: base.snap_id,
      version_seq: 1,
    });
    const copy_mount_id = `mount_${this.forkCount}`;
    this.world.roots.push({
      mount_path: args.target_mount_path,
      host_path: args.target_mount_path,
      is_private: 0,
      live: false,
      copy_of_snap_id: base.snap_id,
    });
    this.emit({
      event: 'snapshot.committed',
      branch_id,
      new_snap_id,
      tx_seq: this.world.tx.length + 1,
      hlc,
    });
    return { branch_id, copy_mount_id, new_snap_id };
  }

  async 'history.rollback_to'(args: HistoryRollbackArgs): Promise<RollbackResult> {
    this.assertPrincipal(args.principal_token);
    const branch =
      this.branches.find(
        (b) => b.branch_id === args.object.ref || args.object.ref === b.head_snap_id,
      ) ?? this.branches[0];
    const targetSeq = args.target.tx_seq ?? this.world.tx.length;
    const targetTx = this.world.tx.find((t) => t.tx_seq === targetSeq);
    const sourceSnap = this.snapshotById(targetTx?.new_snap_id ?? this.world.head_snap_id);
    const new_snap_id = `snap_rewind_${this.world.snapshots.length + 1}`;
    const hlc = this.nextHlc();
    this.world.snapshots.push({
      snap_id: new_snap_id,
      parent_snap_id: sourceSnap.snap_id,
      hlc,
      files: { ...sourceSnap.files },
    });
    const restored = branch ?? this.branches[0];
    if (restored) restored.head_snap_id = new_snap_id;
    this.world.head_snap_id = new_snap_id;
    this.emit({
      event: 'snapshot.committed',
      branch_id: restored?.branch_id ?? this.world.branch_id,
      new_snap_id,
      tx_seq: this.world.tx.length + 1,
      hlc,
    });
    return { new_snap_id, crossed_irreversible: [] };
  }

  async 'branch.list'(args: { wp_id: string }): Promise<{ branches: BranchRow[] }> {
    this.assertWorkspace(args.wp_id);
    return { branches: this.branches.map((b) => ({ ...b })) };
  }

  async 'session.list'(args: SessionListArgs): Promise<Page<SessionRow>> {
    if (args.wp_id) this.assertWorkspace(args.wp_id);
    const rows = this.sessions
      .map((s) => s.row)
      .filter((s) => !args.wait_state || s.wait_state === args.wait_state)
      .sort((a, b) => (b.first_hlc?.wall_ms ?? 0) - (a.first_hlc?.wall_ms ?? 0));
    return paginate(rows, args.limit, args.cursor, (r) => ({ id: r.session_id }));
  }

  async 'session.get'(args: { session_id: string }): Promise<SessionRow> {
    const s = this.sessions.find((x) => x.row.session_id === args.session_id);
    if (!s) throw new GatewayError('ErrNotFound', { session_id: args.session_id });
    return { ...s.row };
  }

  async 'context.read'(args: ContextReadArgs): Promise<ContextReadResult> {
    const s = this.sessionByContext(args.context_id);
    const scoped = s.events.filter(
      (e) =>
        (args.from_seq === undefined || e.seq >= args.from_seq) &&
        (args.to_seq === undefined || e.seq <= args.to_seq),
    );
    const page = paginate<ContextEvent>(scoped, args.limit, args.cursor, (e) => ({ s: e.seq }));
    return { ...page, boundary_seq: s.events.length };
  }

  async 'context.grep'(args: {
    context_id: string;
    pattern: string;
  }): Promise<{ matches: { seq: number; block_index: number; start: number; end: number }[] }> {
    const s = this.sessionByContext(args.context_id);
    const needle = args.pattern.toLowerCase();
    const matches: { seq: number; block_index: number; start: number; end: number }[] = [];
    for (const e of s.events) {
      e.blocks.forEach((block, block_index) => {
        if (block.kind !== 'text') return;
        const hay = block.text.toLowerCase();
        const start = hay.indexOf(needle);
        if (needle && start >= 0)
          matches.push({ seq: e.seq, block_index, start, end: start + needle.length });
      });
    }
    return { matches };
  }

  async 'context.append'(args: ContextAppendArgs): Promise<{ seq: number }> {
    this.assertPrincipal(args.principal_token);
    const s = this.sessionByContext(args.context_id);
    const seq = s.events.length + 1;
    const hlc = this.nextHlc();
    const turn_id = `t_human_${seq}`;
    s.events.push({
      seq,
      role: args.role,
      blocks: [{ kind: 'text', text: args.text }],
      turn_id,
      hlc,
    });
    this.emit({ event: 'context.event_appended', context_id: args.context_id, seq, turn_id, hlc });
    return { seq };
  }

  async 'context.send'(
    args: ContextSendArgs,
  ): Promise<{ reservation_id: string; status: 'IN_FLIGHT' }> {
    this.assertPrincipal(args.principal_token);
    const s = this.sessionByContext(args.context_id);
    const seq = s.events.length + 1;
    this.scheduleStream(args.context_id, seq);
    return { reservation_id: `res_${args.idempotency_key}`, status: 'IN_FLIGHT' };
  }

  async 'approval.list'(args: ApprovalListArgs): Promise<Page<Ticket>> {
    const rows = this.tickets
      .filter((t) => {
        const decided = this.decided.has(t.ticket_id);
        if (args.status === 'pending') return !decided;
        if (args.status === 'decided') return decided;
        return true;
      })
      .sort((a, b) => a.expires_at_ms - b.expires_at_ms);
    return paginate(rows, args.limit, args.cursor, (t) => ({ id: t.ticket_id }));
  }

  async 'approval.decide'(args: ApprovalDecideArgs): Promise<TicketDecision> {
    const result = decideTicket(
      this.tickets,
      this.decided,
      args.ticket_id,
      args.decision,
      args.typed_confirmation,
      this.nowMs(),
    );
    const ticket = this.tickets.find((t) => t.ticket_id === args.ticket_id);
    this.settleWaitState(ticket?.session_id);
    return result;
  }

  async 'session.grant.get'(args: { session_id: string }): Promise<{ grants: GrantRow[] }> {
    if (!this.sessions.some((s) => s.row.session_id === args.session_id)) {
      throw new GatewayError('ErrNotFound', { session_id: args.session_id });
    }
    return { grants: buildGrants() };
  }

  async fs_cat(args: FsCatArgs): Promise<{ content_base64: string; truncated: boolean }> {
    const snap = this.snapshotById(args.base_snap_id);
    const content = snap.files[normalizePath(args.path)];
    if (content === undefined) throw new GatewayError('ErrPathRejected', { path: args.path });
    return { content_base64: encodeBase64(content), truncated: false };
  }

  async fs_sed_r(args: FsSedRArgs): Promise<{ lines: string[]; total_lines: number }> {
    const snap = this.snapshotById(args.base_snap_id);
    const content = snap.files[normalizePath(args.path)];
    if (content === undefined) throw new GatewayError('ErrPathRejected', { path: args.path });
    const all = content.split('\n');
    if (args.start_line < 1 || args.end_line < args.start_line)
      throw new GatewayError('ErrPathRejected', {
        start_line: args.start_line,
        end_line: args.end_line,
      });
    return { lines: all.slice(args.start_line - 1, args.end_line), total_lines: all.length };
  }

  async 'tree.list'(args: TreeListArgs): Promise<Page<TreeEntryItem>> {
    const snap = this.snapshotById(args.base_snap_id);
    return this.treeEntries(snap, normalizeDir(args.dir_path), args.cursor, args.limit ?? 200);
  }

  async 'trace.query'(args: TraceQueryArgs): Promise<TraceQueryResult> {
    const rows = this.spans
      .filter((s) => !args.session_id || s.session_id === args.session_id)
      .filter((s) => !args.branch_id || s.branch_id === args.branch_id)
      .sort((a, b) => a.start_time_ns - b.start_time_ns);
    const page = paginate<SpanRow>(rows, args.limit, args.cursor, (s) => ({
      n: s.start_time_ns,
      id: s.span_id,
    }));
    const ids = new Set(page.items.map((s) => s.span_id));
    return { ...page, events: this.spanEvents.filter((e) => ids.has(e.span_id)) };
  }

  async 'snapshot.get'(args: { snap_id: string }): Promise<{
    snap_id: string;
    wp_id: string;
    parent_snap_id?: string;
    root_tree_sha256: string;
    hlc: Hlc;
  }> {
    const snap = this.snapshotById(args.snap_id);
    return {
      snap_id: snap.snap_id,
      wp_id: this.world.wp_id,
      parent_snap_id: snap.parent_snap_id,
      root_tree_sha256: `sha_${snap.snap_id}`,
      hlc: snap.hlc,
    };
  }

  async 'branch.head'(args: { branch_id: string }): Promise<BranchHead> {
    const branch = this.branches.find((b) => b.branch_id === args.branch_id);
    if (!branch) throw new GatewayError('ErrNotFound', { branch_id: args.branch_id });
    const snap = this.snapshotById(branch.head_snap_id);
    return {
      branch_id: branch.branch_id,
      head_snap_id: branch.head_snap_id,
      hlc: snap.hlc,
      version_seq: branch.version_seq,
    };
  }

  async 'fs.grep'(
    args: FsGrepArgs,
  ): Promise<{ items: { path: string; line: number; text: string }[]; has_more: boolean }> {
    const snap = this.snapshotById(args.base_snap_id);
    const needle = args.pattern.toLowerCase();
    const prefix = args.path_prefix ? normalizePath(args.path_prefix) : '';
    const items: { path: string; line: number; text: string }[] = [];
    for (const [path, content] of Object.entries(snap.files)) {
      if (prefix && !path.startsWith(prefix)) continue;
      content.split('\n').forEach((text, i) => {
        if (needle && text.toLowerCase().includes(needle)) items.push({ path, line: i + 1, text });
      });
    }
    return { items, has_more: false };
  }

  subscribe(events: NotificationFilter[] | '*', listener: (n: Notification) => void): () => void {
    const entry: Listener = { events: new Set(events === '*' ? ['*'] : events), fn: listener };
    this.listeners.add(entry);
    return () => {
      this.listeners.delete(entry);
    };
  }

  async handshake(): Promise<HandshakeResult> {
    return {
      gateway_version: '0.1.0-mock',
      admin_token: this.adminToken,
      boot_id: this.bootId,
      expires_at_ms: this.nowMs() + ADMIN_TOKEN_TTL_MS,
      wp_ids: [this.world.wp_id],
      mode: 'mock',
    };
  }

  async defaultContext(): Promise<{ wp_id: string; branch_id: string; snap_id: string; hlc: Hlc }> {
    const branch = this.branches[0];
    const snap = this.snapshotById(branch?.head_snap_id ?? this.world.head_snap_id);
    return {
      wp_id: this.world.wp_id,
      branch_id: this.world.branch_id,
      snap_id: snap.snap_id,
      hlc: snap.hlc,
    };
  }

  async 'meta.workspaces.list'() {
    return listWorkspaces(this.meta);
  }

  async 'meta.workspaces.create'(args: MetaWorkspaceCreateArgs) {
    return createWorkspace(this.meta, args, this.nowMs());
  }

  async 'meta.roots.list'(args: { wp_id: string }) {
    this.assertWorkspace(args.wp_id);
    return listRoots(this.meta, args.wp_id);
  }

  async 'meta.roots.add'(args: MetaRootsAddArgs) {
    return addRoot(this.meta, args);
  }

  async 'meta.roots.remove'(args: MetaRootsRemoveArgs) {
    return removeRoot(this.meta, args);
  }

  async 'meta.presets.list'() {
    return listPresets(this.meta);
  }

  async 'meta.presets.create'(args: MetaPresetUpsertArgs) {
    return upsertPreset(this.meta, args, this.nowMs());
  }

  async 'meta.endpoints.list'() {
    return listEndpoints(this.meta);
  }

  async 'meta.endpoints.upsert'(args: MetaEndpointUpsertArgs) {
    return upsertEndpoint(this.meta, args);
  }

  async 'meta.app_connectors.list'() {
    return listAppConnectors(this.meta);
  }

  async 'meta.app_connectors.upsert'(args: MetaAppConnectorUpsertArgs) {
    return upsertAppConnector(this.meta, args);
  }

  dispose(): void {
    for (const t of this.timers) clearTimeout(t);
    this.timers.length = 0;
    this.listeners.clear();
  }

  private scheduleStream(contextId: string, seq: number): void {
    const s = this.sessionByContext(contextId);
    const reply =
      'Acknowledged. The change is recorded as a new snapshot; scrub time to inspect it.';
    const chunks = reply.match(/.{1,9}/g) ?? [];
    const turn_id = `t_assistant_${seq}`;
    chunks.forEach((delta, index) => {
      this.timers.push(
        setTimeout(
          () =>
            this.emit({
              event: 'stream.delta',
              context_id: contextId,
              turn_id,
              block_index: 0,
              delta,
            }),
          STREAM_START_MS + index * STREAM_STEP_MS,
        ),
      );
    });
    this.timers.push(
      setTimeout(
        () => {
          const hlc = this.nextHlc();
          s.events.push({
            seq,
            role: 'assistant',
            blocks: [{ kind: 'text', text: reply }],
            turn_id,
            hlc,
          });
          this.emit({ event: 'context.event_appended', context_id: contextId, seq, turn_id, hlc });
        },
        STREAM_START_MS + chunks.length * STREAM_STEP_MS + STREAM_SETTLE_MS,
      ),
    );
  }

  private settleWaitState(sessionId: string | undefined): void {
    if (!sessionId) return;
    const session = this.sessions.find((s) => s.row.session_id === sessionId);
    if (!session || session.row.wait_state !== 'WaitingHuman') return;
    const stillPending = this.tickets.some(
      (t) => t.session_id === sessionId && !this.decided.has(t.ticket_id),
    );
    if (stillPending) return;
    session.row.wait_state = 'Ready';
    this.emit({
      event: 'wait_state.changed',
      session_id: sessionId,
      wait_state: 'Ready',
      hlc: this.nextHlc(),
    });
  }

  private sessionByContext(contextId: string): SessionData {
    const s = this.sessions.find((x) => x.row.active_context_id === contextId);
    if (!s) throw new GatewayError('ErrNotFound', { context_id: contextId });
    return s;
  }

  private snapshotById(snapId: string): Snapshot {
    const snap = this.world.snapshots.find((s) => s.snap_id === snapId);
    if (!snap) throw new GatewayError('ErrUnknownSnapshot', { snap_id: snapId });
    return snap;
  }

  private resolveSnapRef(ref: SnapRef): Snapshot {
    if ('snap_id' in ref) return this.snapshotById(ref.snap_id);
    const matches = this.world.snapshots.filter(
      (s) => s.hlc.wall_ms === ref.hlc.wall_ms && s.hlc.counter === ref.hlc.counter,
    );
    if (matches.length === 0) throw new GatewayError('ErrUnknownSnapshot', { hlc: ref.hlc });
    if (matches.length > 1) throw new GatewayError('ErrAmbiguousHlc', { hlc: ref.hlc });
    return matches[0] as Snapshot;
  }

  private assertWorkspace(wpId: string): void {
    if (wpId !== this.world.wp_id) throw new GatewayError('ErrUnknownWorkspace', { wp_id: wpId });
  }

  private assertPrincipal(token: string): void {
    if (!token)
      throw new GatewayError('ErrUnauthorizedScope', { reason: 'principal_token required' });
  }

  private nextHlc(): Hlc {
    this.world.clock_wall = Math.max(this.nowMs(), this.world.clock_wall);
    this.world.clock_counter = (this.world.clock_counter + 1) % 4096;
    return { wall_ms: this.world.clock_wall, counter: this.world.clock_counter };
  }

  private emit(notification: Notification): void {
    for (const listener of this.listeners) {
      if (listener.events.has('*') || listener.events.has(notification.event))
        listener.fn(notification);
    }
  }

  private treeEntries(
    snap: Snapshot,
    dir: string,
    cursor: string | undefined,
    limit: number,
  ): Page<TreeEntryItem> & {
    snap_id: string;
    dir_path: string;
    items: TreeEntryItem[];
    has_more: boolean;
  } {
    const entries = listDirectory(snap.files, dir);
    const page = paginate(entries, limit, cursor, (e) => ({ name: e.name }));
    return { snap_id: snap.snap_id, dir_path: dir, ...page, items: page.items };
  }
}

function listDirectory(files: Record<string, string>, dir: string): TreeEntryItem[] {
  const prefix = dir ? `${dir}/` : '';
  const childDirs = new Set<string>();
  const childFiles: TreeEntryItem[] = [];
  for (const [path, content] of Object.entries(files)) {
    if (prefix && !path.startsWith(prefix)) continue;
    const rest = path.slice(prefix.length);
    if (!rest) continue;
    const slash = rest.indexOf('/');
    if (slash >= 0) {
      childDirs.add(rest.slice(0, slash));
    } else {
      childFiles.push({ path, name: rest, kind: 'file', size: content.length });
    }
  }
  const dirs: TreeEntryItem[] = [...childDirs]
    .sort()
    .map((name) => ({ path: `${prefix}${name}`, name, kind: 'dir' }));
  return [...dirs, ...childFiles.sort((a, b) => a.name.localeCompare(b.name))];
}

function diffSnaps(a: Snapshot, b: Snapshot, object: HistoryDiffArgs['object']): ChangedPath[] {
  const only = object.kind === 'path' ? normalizePath(object.ref) : undefined;
  const paths = new Set([...Object.keys(a.files), ...Object.keys(b.files)]);
  const changed: ChangedPath[] = [];
  for (const path of [...paths].sort()) {
    if (only && path !== only) continue;
    const before = a.files[path];
    const after = b.files[path];
    if (before === after) continue;
    const kind = before === undefined ? 'added' : after === undefined ? 'removed' : 'modified';
    changed.push({ path, kind });
  }
  return changed;
}

function normalizePath(path: string): string {
  return path.replace(/^\/+/, '').replace(/\/+$/, '');
}

function normalizeDir(dir: string): string {
  if (dir === '/' || dir === '.') return '';
  return normalizePath(dir);
}

function encodeBase64(text: string): string {
  const bytes = new TextEncoder().encode(text);
  let binary = '';
  const chunk = 0x8000;
  for (let i = 0; i < bytes.length; i += chunk) {
    binary += String.fromCharCode(...bytes.subarray(i, i + chunk));
  }
  return btoa(binary);
}
