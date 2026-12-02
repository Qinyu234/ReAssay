/**
 * `MockGateway` — the in-memory Host Gateway.
 *
 * A thin transport over the fixture world and the pure modules
 * (`mockHistory`, `mockApprovals`, `mockReads`, `mockSimulation`). It validates
 * at the boundary and maps failures to pinned `api_contract.md` codes via
 * `GatewayError`; it computes no history itself.
 *
 * Behaviour that matters to the UI:
 *  - every list is keyset-paginated as `{items, next_cursor?, has_more}` with the
 *    ≤200 cap enforced;
 *  - snapshot-pinned reads are immutable once served;
 *  - `eh.diff` ships hunks only when ≤50 paths changed;
 *  - approvals enforce expiry→deny and the typed-confirmation rule;
 *  - notifications carry ids + HLC only, except `stream.delta`.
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
import { MAX_PAGE_SIZE } from './client';
import { GatewayError } from './errors';
import { paginate } from './pagination';
import type {
  BranchRow,
  ContextEvent,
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
  SnapRef,
  SpanRow,
  Ticket,
  TicketDecision,
  TxLogRow,
} from './types';
import {
  buildSessions,
  buildTickets,
  buildWorld,
  type SessionBundle,
  type World,
} from './fixtures';
import { MS_PER_MINUTE, WP_ID } from './fixtures';
import { startSimulation } from './mockSimulation';
import { applyDecision, pendingForSession, type Decisions } from './mockApprovals';
import { listDirectory, readWindow, resolveFile } from './mockReads';
import { buildGrants } from './mockGrants';
import {
  branchHead,
  branchesOf,
  diffHistory,
  forkCopyMount,
  queryHistory,
  reconstruct,
  rewindTo,
  snapshotInfo,
} from './mockHistory';
import { grepEvents, grepTree } from './mockGrep';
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
import type {
  MetaAppConnectorUpsertArgs,
  MetaEndpointUpsertArgs,
  MetaPresetUpsertArgs,
  MetaRootsAddArgs,
  MetaRootsRemoveArgs,
  MetaWorkspaceCreateArgs,
} from './metaTypes';

/** Lines a single `fs_sed_r` window may return (`api_contract.md` §1.5). */
export const LINE_WINDOW_CAP = 2000;

/** Default simulated round-trip, so the UI exercises real loading states. */
const DEFAULT_LATENCY_MS = 70;

/** Admin-token lifetime for the mock handshake. */
const ADMIN_TOKEN_TTL_MINUTES = 12;
const MINUTES_TO_MS = MS_PER_MINUTE;

export interface MockGatewayOptions {
  simulatedLatencyMs?: number;
  liveSimulation?: boolean;
  /** Injected clock: countdowns, expiry and "now" all read this (style.md §5.8). */
  now?: () => number;
}

export class MockGateway implements GatewayClient {
  private readonly world: World;
  private readonly sessions: SessionBundle;
  private readonly tickets: Ticket[];
  private readonly decisions: Decisions = new Map();
  private readonly listeners = new Set<{
    events: Set<NotificationFilter>;
    fn: (n: Notification) => void;
  }>();
  private readonly timers: ReturnType<typeof setTimeout>[] = [];
  private readonly latency: number;
  private readonly nowMs: () => number;
  private readonly bootId = crypto.randomUUID();
  private readonly adminToken = crypto.randomUUID();
  private clockWall: number;
  private clockCounter = 0;
  private readonly meta: MetaStore;

  constructor(options: MockGatewayOptions = {}) {
    this.nowMs = options.now ?? (() => Date.now());
    this.clockWall = this.nowMs();
    this.world = buildWorld();
    this.meta = buildMetaStore();
    this.sessions = buildSessions();
    this.tickets = buildTickets(this.nowMs());
    this.latency = options.simulatedLatencyMs ?? DEFAULT_LATENCY_MS;
    if ((options.liveSimulation ?? true) && typeof window !== 'undefined') {
      startSimulation({
        world: this.world,
        sessions: this.sessions,
        clock: { nowMs: this.nowMs, monotonicMs: () => performance.now() },
        emit: (notification) => this.emit(notification),
        schedule: (fn, delayMs) => {
          this.timers.push(setTimeout(fn, delayMs));
        },
        nextHlc: () => this.nextHlc(),
      });
      const head = branchHead(this.world, 'br_harbor_main');
      this.timers.push(
        setTimeout(() => {
          this.emit({
            event: 'drift.reconciled',
            wp_id: WP_ID,
            hlc: head.hlc,
          });
        }, 4_000),
      );
    }
  }

  /* ---------------------------------------------------------------- */
  /* §1.1 workspace                                                    */
  /* ---------------------------------------------------------------- */

  async 'workspace.list_roots'(args: { wp_id: string }) {
    this.assertWorkspace(args.wp_id);
    return this.respond({ roots: this.world.roots.map((root) => ({ ...root })) });
  }

  /* ---------------------------------------------------------------- */
  /* §1.2 execution history                                            */
  /* ---------------------------------------------------------------- */

  async 'eh.query'(args: EhQueryArgs): Promise<Page<TxLogRow>> {
    this.assertWorkspace(args.wp_id);
    return this.respond(queryHistory(this.world, args));
  }

  async 'eh.diff'(args: EhDiffArgs): Promise<EhDiffResult> {
    return this.respond(diffHistory(this.world, args, (ref) => this.resolveSnapRef(ref)));
  }

  async 'eh.reconstruct'(args: EhReconstructArgs): Promise<ReconstructResult> {
    return this.respond(reconstruct(this.world, args, resolveFile));
  }

  async 'eh.fork'(args: EhForkArgs): Promise<ForkResult> {
    this.assertPrincipal(args.principal_token);
    const result = forkCopyMount(this.world, args, this.nextHlc());
    this.emit({
      event: 'snapshot.committed',
      branch_id: result.branch_id,
      new_snap_id: result.new_snap_id,
      tx_seq: this.world.txLog.length,
      hlc: this.nextHlc(),
    });
    return this.respond(result);
  }

  async 'eh.rollback_to'(args: EhRollbackArgs): Promise<RollbackResult> {
    this.assertPrincipal(args.principal_token);
    return this.respond(rewindTo(this.world, args, this.nextHlc()));
  }

  async 'branch.list'(args: { wp_id: string }): Promise<{ branches: BranchRow[] }> {
    this.assertWorkspace(args.wp_id);
    return this.respond({ branches: branchesOf(this.world) });
  }

  /* ---------------------------------------------------------------- */
  /* §1.3 session & context                                            */
  /* ---------------------------------------------------------------- */

  async 'session.list'(args: SessionListArgs): Promise<Page<SessionRow>> {
    if (args.wp_id) this.assertWorkspace(args.wp_id);
    const rows = this.sessions.sessions
      .filter((session) => !args.wait_state || session.wait_state === args.wait_state)
      .sort((a, b) => (b.first_hlc?.wall_ms ?? 0) - (a.first_hlc?.wall_ms ?? 0));
    return this.respond(
      paginate<SessionRow>(rows, args.limit, args.cursor, (row) => ({ id: row.session_id })),
    );
  }

  async 'session.get'(args: { session_id: string }): Promise<SessionRow> {
    const row = this.sessions.sessions.find((session) => session.session_id === args.session_id);
    if (!row) throw new GatewayError('ErrNotFound', { session_id: args.session_id });
    return this.respond({ ...row });
  }

  async 'context.read'(args: ContextReadArgs): Promise<ContextReadResult> {
    const all = this.sessions.events.get(args.context_id);
    if (!all) throw new GatewayError('ErrNotFound', { context_id: args.context_id });
    const scoped = all.filter(
      (event) =>
        (args.from_seq === undefined || event.seq >= args.from_seq) &&
        (args.to_seq === undefined || event.seq <= args.to_seq),
    );
    const page = paginate<ContextEvent>(scoped, args.limit, args.cursor, (row) => ({ s: row.seq }));
    return this.respond({ ...page, boundary_seq: all.length });
  }

  async 'context.grep'(args: { context_id: string; pattern: string }) {
    const events = this.sessions.events.get(args.context_id);
    if (!events) throw new GatewayError('ErrNotFound', { context_id: args.context_id });
    return this.respond({ matches: grepEvents(events, args.pattern) });
  }

  async 'context.append'(args: ContextAppendArgs): Promise<{ seq: number }> {
    this.assertPrincipal(args.principal_token);
    const events = this.sessions.events.get(args.context_id);
    if (!events) throw new GatewayError('ErrNotFound', { context_id: args.context_id });
    const seq = events.length + 1;
    const hlc = this.nextHlc();
    const turnId = `t_human_${seq}`;
    events.push({
      seq,
      role: args.role,
      blocks: [{ kind: 'text', text: args.text }],
      turn_id: turnId,
      hlc,
    });
    this.emit({
      event: 'context.event_appended',
      context_id: args.context_id,
      seq,
      turn_id: turnId,
      hlc,
    });
    return this.respond({ seq });
  }

  async 'context.send'(
    args: ContextSendArgs,
  ): Promise<{ reservation_id: string; status: 'IN_FLIGHT' }> {
    this.assertPrincipal(args.principal_token);
    const events = this.sessions.events.get(args.context_id);
    if (!events) throw new GatewayError('ErrNotFound', { context_id: args.context_id });
    this.scheduleStream(args.context_id, events.length + 1);
    return this.respond({
      reservation_id: `res_${args.idempotency_key}`,
      status: 'IN_FLIGHT' as const,
    });
  }

  /* ---------------------------------------------------------------- */
  /* §1.4 approvals                                                    */
  /* ---------------------------------------------------------------- */

  async 'approval.list'(args: ApprovalListArgs): Promise<Page<Ticket>> {
    const rows = this.tickets
      .filter((ticket) => {
        const decided = this.decisions.has(ticket.ticket_id);
        if (args.status === 'pending') return !decided;
        if (args.status === 'decided') return decided;
        return true;
      })
      .sort((a, b) => a.expires_at_ms - b.expires_at_ms);
    return this.respond(
      paginate<Ticket>(rows, args.limit, args.cursor, (row) => ({ id: row.ticket_id })),
    );
  }

  async 'approval.decide'(args: ApprovalDecideArgs): Promise<TicketDecision> {
    const decision = applyDecision(this.tickets, args, this.decisions, this.nowMs());
    const sessionId = this.tickets.find(
      (ticket) => ticket.ticket_id === decision.ticket_id,
    )?.session_id;
    this.settleWaitState(sessionId);
    return this.respond(decision);
  }

  async 'session.grant.get'(args: { session_id: string }): Promise<{ grants: GrantRow[] }> {
    if (!this.sessions.sessions.some((session) => session.session_id === args.session_id)) {
      throw new GatewayError('ErrNotFound', { session_id: args.session_id });
    }
    return this.respond({ grants: buildGrants() });
  }

  /* ---------------------------------------------------------------- */
  /* §1.5 filesystem reads                                             */
  /* ---------------------------------------------------------------- */

  async fs_cat(args: FsCatArgs) {
    const node = this.fileAt(args.base_snap_id, args.path);
    return this.respond(encodeFile(node.content));
  }

  async fs_sed_r(args: FsSedRArgs) {
    const node = this.fileAt(args.base_snap_id, args.path);
    if (args.start_line < 1 || args.end_line < args.start_line) {
      throw new GatewayError('ErrPathRejected', {
        start_line: args.start_line,
        end_line: args.end_line,
      });
    }
    const window = readWindow(node, args.start_line, args.end_line);
    return this.respond({
      lines: window.lines.slice(0, LINE_WINDOW_CAP),
      total_lines: window.total_lines,
    });
  }

  /* ---------------------------------------------------------------- */
  /* EXTENSION surfaces                                                */
  /* ---------------------------------------------------------------- */

  async 'tree.list'(args: TreeListArgs): Promise<Page<TreeEntryItem>> {
    const tree = this.world.trees.get(args.base_snap_id);
    if (!tree) throw new GatewayError('ErrUnknownSnapshot', { snap_id: args.base_snap_id });
    const page = listDirectory(this.world, tree, args.dir_path, args.limit, args.cursor);
    return this.respond({
      ...page,
      items: page.items.map((item): TreeEntryItem => ({
        ...item,
        copy_mount_path: this.copyMountOf(item.path),
      })),
    });
  }

  async 'trace.query'(args: TraceQueryArgs): Promise<TraceQueryResult> {
    const from = args.time_range?.from_hlc;
    const to = args.time_range?.to_hlc;
    const rows = this.sessions.spans
      .filter((span) => !args.session_id || span.session_id === args.session_id)
      .filter((span) => !args.branch_id || span.branch_id === args.branch_id)
      .filter((span) => !from || atOrAfter(span, from))
      .filter((span) => !to || before(span, to))
      .sort((a, b) => a.start_time_ns - b.start_time_ns);

    const page = paginate<SpanRow>(rows, args.limit, args.cursor, (row) => ({
      n: row.start_time_ns,
      id: row.span_id,
    }));
    const ids = new Set(page.items.map((span) => span.span_id));
    return this.respond({
      ...page,
      events: this.sessions.spanEvents.filter((event) => ids.has(event.span_id)),
    });
  }

  async 'snapshot.get'(args: { snap_id: string }): Promise<SnapshotInfo> {
    return this.respond(snapshotInfo(this.world, args.snap_id));
  }

  async 'branch.head'(args: { branch_id: string }) {
    const head = branchHead(this.world, args.branch_id);
    return this.respond({
      ...head,
      hlc: head.hlc.wall_ms === 0 ? this.nextHlc() : head.hlc,
    });
  }

  async 'fs.grep'(args: FsGrepArgs) {
    const tree = this.world.trees.get(args.base_snap_id);
    if (!tree) throw new GatewayError('ErrUnknownSnapshot', { snap_id: args.base_snap_id });
    const items = grepTree(tree, args);
    return this.respond({ items, has_more: items.length >= MAX_PAGE_SIZE });
  }

  /* ---------------------------------------------------------------- */
  /* §2 notifications                                                  */
  /* ---------------------------------------------------------------- */

  subscribe(
    events: NotificationFilter[] | '*',
    listener: (n: Notification) => void,
    _lastSeen?: { hlc?: Hlc; seq?: number },
  ): () => void {
    const entry = {
      events: new Set<NotificationFilter>(events === '*' ? ['*'] : events),
      fn: listener,
    };
    this.listeners.add(entry);
    return () => {
      this.listeners.delete(entry);
    };
  }

  /* ---------------------------------------------------------------- */
  /* §1.6 meta                                                         */
  /* ---------------------------------------------------------------- */

  async 'meta.workspaces.list'() {
    return this.respond(listWorkspaces(this.meta));
  }

  async 'meta.workspaces.create'(args: MetaWorkspaceCreateArgs) {
    return this.respond(createWorkspace(this.meta, args, this.nowMs()));
  }

  async 'meta.roots.list'(args: { wp_id: string }) {
    this.assertWorkspace(args.wp_id);
    return this.respond(listRoots(this.meta, args.wp_id));
  }

  async 'meta.roots.add'(args: MetaRootsAddArgs) {
    return this.respond(addRoot(this.meta, args));
  }

  async 'meta.roots.remove'(args: MetaRootsRemoveArgs) {
    return this.respond(removeRoot(this.meta, args));
  }

  async 'meta.presets.list'() {
    return this.respond(listPresets(this.meta));
  }

  async 'meta.presets.upsert'(args: MetaPresetUpsertArgs) {
    return this.respond(upsertPreset(this.meta, args, this.nowMs()));
  }

  async 'meta.endpoints.list'() {
    return this.respond(listEndpoints(this.meta));
  }

  async 'meta.endpoints.upsert'(args: MetaEndpointUpsertArgs) {
    return this.respond(upsertEndpoint(this.meta, args));
  }

  async 'meta.app_connectors.list'() {
    return this.respond(listAppConnectors(this.meta));
  }

  async 'meta.app_connectors.upsert'(args: MetaAppConnectorUpsertArgs) {
    return this.respond(upsertAppConnector(this.meta, args));
  }

  async handshake(): Promise<HandshakeResult> {
    return this.respond({
      gateway_version: '0.1.0-mock',
      admin_token: this.adminToken,
      boot_id: this.bootId,
      expires_at_ms: this.nowMs() + ADMIN_TOKEN_TTL_MINUTES * MINUTES_TO_MS,
      wp_ids: [WP_ID],
      mode: 'mock',
    });
  }

  async defaultContext() {
    const head = branchHead(this.world, 'br_harbor_main');
    return {
      wp_id: WP_ID,
      branch_id: head.branch_id,
      snap_id: head.head_snap_id,
      hlc: head.hlc,
    };
  }

  /** Test hook: stop background timers and drop listeners. */
  dispose(): void {
    for (const timer of this.timers) clearTimeout(timer);
    this.timers.length = 0;
    this.listeners.clear();
  }

  /* ---------------------------------------------------------------- */
  /* internals                                                         */
  /* ---------------------------------------------------------------- */

  private async respond<T>(value: T): Promise<T> {
    if (this.latency > 0) await new Promise<void>((resolve) => setTimeout(resolve, this.latency));
    return value;
  }

  /** Monotonic HLC: wall from the injected clock, counter breaking ties. */
  private nextHlc(): Hlc {
    this.clockWall = Math.max(this.nowMs(), this.clockWall);
    this.clockCounter = (this.clockCounter + 1) % 4096;
    return { wall_ms: this.clockWall, counter: this.clockCounter };
  }

  private emit(notification: Notification): void {
    for (const listener of this.listeners) {
      if (listener.events.has('*') || listener.events.has(notification.event)) {
        listener.fn(notification);
      }
    }
  }

  private assertWorkspace(wpId: string): void {
    if (wpId !== WP_ID) throw new GatewayError('ErrUnknownWorkspace', { wp_id: wpId });
  }

  private assertPrincipal(token: string): void {
    if (!token)
      throw new GatewayError('ErrUnauthorizedScope', { reason: 'principal_token required' });
  }

  private fileAt(snapId: string, path: string) {
    const tree = this.world.trees.get(snapId);
    if (!tree) throw new GatewayError('ErrStaleBaseSnap', { base_snap_id: snapId });
    const node = resolveFile(tree, path);
    if (!node) throw new GatewayError('ErrPathRejected', { path });
    return node;
  }

  private resolveSnapRef(ref: SnapRef): string {
    if ('snap_id' in ref) {
      if (!this.world.snapshots.has(ref.snap_id)) {
        throw new GatewayError('ErrUnknownSnapshot', { snap_id: ref.snap_id });
      }
      return ref.snap_id;
    }
    const matches = [...this.world.snapshots.values()].filter(
      (snapshot) =>
        snapshot.hlc.wall_ms === ref.hlc.wall_ms && snapshot.hlc.counter === ref.hlc.counter,
    );
    if (matches.length === 0) throw new GatewayError('ErrUnknownSnapshot', { hlc: ref.hlc });
    if (matches.length > 1) throw new GatewayError('ErrAmbiguousHlc', { hlc: ref.hlc });
    return matches[0].snap_id;
  }

  private copyMountOf(path: string): string | undefined {
    return this.world.roots.find(
      (root) =>
        root.copy_of_snap_id !== undefined &&
        (path === root.mount_path || path.startsWith(root.mount_path + '/')),
    )?.mount_path;
  }

  /** A `WaitingHuman` session returns to Ready only when nothing pends. */
  private settleWaitState(sessionId: string | undefined): void {
    if (!sessionId) return;
    const pending = pendingForSession(this.tickets, sessionId, this.decisions);
    const session = this.sessions.sessions.find((candidate) => candidate.session_id === sessionId);
    if (pending.length > 0 || !session || session.wait_state !== 'WaitingHuman') return;
    session.wait_state = 'Ready';
    this.emit({
      event: 'wait_state.changed',
      session_id: sessionId,
      wait_state: 'Ready',
      hlc: this.nextHlc(),
    });
  }

  /** Short `stream.delta` burst, then the id-only append that ends it. */
  private scheduleStream(contextId: string, seq: number): void {
    const chunks = STREAM_REPLY.match(/.{1,9}/g) ?? [];
    chunks.forEach((delta, index) => {
      this.timers.push(
        setTimeout(
          () => {
            this.emit({
              event: 'stream.delta',
              context_id: contextId,
              turn_id: `t_human_${seq}`,
              block_index: 0,
              delta,
            });
          },
          STREAM_START_MS + index * STREAM_STEP_MS,
        ),
      );
    });
    this.timers.push(
      setTimeout(
        () => {
          this.emit({
            event: 'context.event_appended',
            context_id: contextId,
            seq,
            turn_id: `t_human_${seq}`,
            hlc: this.nextHlc(),
          });
        },
        STREAM_START_MS + chunks.length * STREAM_STEP_MS + STREAM_SETTLE_MS,
      ),
    );
  }
}

/** Canned assistant reply for a human send, split into token-sized chunks. */
const STREAM_REPLY =
  "Reading the ring's overflow path next — the fix has to keep the depth/log invariant that the crash test asserts.";
const STREAM_START_MS = 120;
const STREAM_STEP_MS = 45;
const STREAM_SETTLE_MS = 200;

function encodeFile(content: string): { content_base64: string; truncated: boolean } {
  const bytes = new TextEncoder().encode(content);
  const slice = bytes;
  let binary = '';
  const chunkSize = 0x8000;
  for (let i = 0; i < slice.length; i += chunkSize) {
    binary += String.fromCharCode(...slice.subarray(i, i + chunkSize));
  }
  return { content_base64: btoa(binary), truncated: false };
}

function atOrAfter(span: SpanRow, hlc: Hlc): boolean {
  return (
    span.hlc_wall_ms > hlc.wall_ms ||
    (span.hlc_wall_ms === hlc.wall_ms && span.hlc_counter >= hlc.counter)
  );
}

function before(span: SpanRow, hlc: Hlc): boolean {
  return (
    span.hlc_wall_ms < hlc.wall_ms ||
    (span.hlc_wall_ms === hlc.wall_ms && span.hlc_counter < hlc.counter)
  );
}
