import { GatewayError } from '@/gateway/errors';

/**
 * `mockGateway` — test harness around the pinned Gateway RPC port.
 *
 * Conformance target: `docs/engineering/api_contract.md` (pinned) and the app's
 * `GatewayClient` interface (`app/src/gateway/client.ts`), which uses the wire
 * names verbatim: dotted method ids (`'eh.query'`, `'approval.decide'`),
 * snake_case params, and `{ items, next_cursor?, has_more }` pages with a hard
 * 200-item cap.
 *
 * The harness has two jobs:
 *   1. Be a *faithful* server, so behavior tests drive real UI code.
 *   2. Be a *strict* server, so contract drift fails a test instead of reaching a
 *      reviewer. It throws on a limit above the cap, on a notification carrying a
 *      payload, and on an approval decision that would let an expired ticket pass.
 *
 * Dependency-free on purpose (no MSW, no fetch): the seam under test is the
 * `GatewayClient` interface, not HTTP framing.
 */

/* ------------------------------------------------------------------ */
/* Contract types (api_contract.md §1, §2, §3)                         */
/* ------------------------------------------------------------------ */

export interface Hlc {
  wall_ms: number;
  counter: number;
}

/** Pinned page-size cap: "server MUST reject larger" (api_contract §Pagination). */
export const PAGE_LIMIT_MAX = 200;

export interface Page<T> {
  items: T[];
  next_cursor?: string;
  has_more: boolean;
}

/** `eh.query` item. Pinned names: `changed_path_count`, `invocation_ids: string[]`. */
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
}

export type WaitState = 'Ready' | 'WaitingTool' | 'WaitingHuman' | 'Stopped';

export interface SessionRow {
  session_id: string;
  wp_id: string;
  branch_id: string;
  parent_session_id?: string;
  active_context_id: string;
  wait_state: WaitState;
  wait_reason_json?: unknown;
  tainted_private: 0 | 1;
  model_spec: { endpoint_id: string; model_id: string };
}

/** Approval ticket (api_contract §1.4). `tier` is 0|1|2|3 — a number, not a label. */
export interface Ticket {
  ticket_id: string;
  session_id: string;
  op: string;
  /** The exact command line, rendered in full above the buttons (§7.1). */
  args_human: string;
  args_sha256: string;
  tier: 0 | 1 | 2 | 3;
  is_reversible: 0 | 1;
  tainted_private: 0 | 1;
  wp_scopes: string[];
  /** Absolute epoch ms; the countdown derives from this, never from a client start. */
  expires_at_ms: number;
  intent?: string;
  affected?: { prefix: string; files: number }[];
  /** Present iff the ticket widens egress (§7.3): the token the human must type. */
  egress?: {
    hosts: string[];
    access_mode: string;
    typed_token: string;
    invariant: string;
    payload_class?: string;
  };
}

export type Block =
  | { kind: 'text'; text: string }
  | { kind: 'tool_call'; call_id: string; name: string; args_json: string }
  | { kind: 'tool_result'; call_id: string; output_ref: string; truncated: boolean }
  | { kind: 'opaque'; opaque_origin_tag: string; byte_len: number };

export interface ContextEvent {
  seq: number;
  role: 'user' | 'assistant' | 'tool' | 'system_summary';
  blocks: Block[];
  input_snap_id?: string;
  output_snap_id?: string;
  turn_id?: string;
}

export interface SpanRow {
  span_id: string;
  session_id?: string;
  name: string;
  start_time_ns: number;
  end_time_ns?: number;
  status_code?: 'UNSET' | 'OK' | 'ERROR';
  context_seq?: number;
  call_id?: string;
}

/** Error envelope (api_contract §3). `data.err` is the machine contract. */
export interface RpcErrorEnvelope {
  jsonrpc: '2.0';
  id: number;
  error: { code: -32000; message: string; data: { err: ErrCode; detail?: Record<string, unknown> } };
}

export type ErrCode =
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
  | 'ErrStaleBaseSnap';

/** Notifications (api_contract §2). Every member but `stream.delta` is ids+HLC only. */
export type Notification =
  | { type: 'session.changed'; session_id: string; wait_state?: WaitState; active_context_id?: string; hlc?: Hlc }
  | { type: 'wait_state.changed'; session_id: string; wait_state: WaitState; wait_reason_json?: unknown; hlc?: Hlc }
  | { type: 'snapshot.committed'; branch_id: string; new_snap_id: string; tx_seq: number; hlc: Hlc }
  | { type: 'context.event_appended'; context_id: string; seq: number; turn_id?: string }
  | { type: 'span.opened'; span_id: string; session_id?: string; name: string; start_hlc: Hlc }
  | { type: 'span.closed'; span_id: string; session_id?: string; name: string; start_hlc: Hlc; end_hlc?: Hlc }
  | { type: 'approval.requested'; ticket_id: string; session_id: string; tier: 0 | 1 | 2 | 3 }
  | { type: 'approval.resolved'; ticket_id: string; session_id: string; decision: 'allow' | 'deny'; hlc?: Hlc }
  | { type: 'stream.delta'; context_id: string; turn_id: string; call_id?: string; block_index: number; delta: string }
  | { type: 'drift.reconciled'; wp_id: string; hlc: Hlc };

export type NotificationType = Notification['type'];

/** The only event allowed to carry a payload (api_contract §2). */
export const PAYLOAD_BEARING_NOTIFICATION: NotificationType = 'stream.delta';

/* ------------------------------------------------------------------ */
/* The client surface — matches `app/src/gateway/client.ts` exactly     */
/* ------------------------------------------------------------------ */

export interface TestGatewayClient {
  'workspace.list_roots'(a: { wp_id: string }): Promise<{
    roots: {
      wp_id: string;
      mount_path: string;
      host_path: string;
      is_private: 0 | 1;
      live: boolean;
      copy_of_snap_id?: string;
    }[];
  }>;
  'eh.query'(a: {
    wp_id: string;
    branch_id?: string;
    scope?: 'branch' | 'node' | 'workspace';
    time_range?: { from_hlc?: Hlc; to_hlc?: Hlc };
    filter?: { is_reversible?: 0 | 1; writer_principal?: string };
    cursor?: string;
    limit?: number;
  }): Promise<Page<TxLogRow>>;
  'eh.diff'(a: {
    object: { kind: 'path' | 'snapshot' | 'workspace'; ref: string };
    a: { snap_id: string } | { hlc: Hlc };
    b: { snap_id: string } | { hlc: Hlc };
  }): Promise<{ changed_paths: { path: string; kind: 'added' | 'removed' | 'modified'; additions?: number; deletions?: number; hunks?: unknown[] }[] }>;
  'branch.list'(a: { wp_id: string }): Promise<{
    branches: { branch_id: string; parent_branch_id?: string; head_snap_id: string; fork_snap_id?: string; version_seq: number }[];
  }>;
  'branch.head'(a: { branch_id: string }): Promise<{ branch_id: string; head_snap_id: string; hlc: Hlc; version_seq: number }>;
  'snapshot.get'(a: { snap_id: string }): Promise<{ snap_id: string; parent_snap_id: string | null; hlc: Hlc; root_tree_sha256: string }>;
  'session.list'(a: { wp_id?: string; wait_state?: WaitState; cursor?: string; limit?: number }): Promise<Page<SessionRow>>;
  'session.get'(a: { session_id: string }): Promise<SessionRow>;
  'context.read'(a: { context_id: string; from_seq?: number; to_seq?: number; cursor?: string; limit?: number }): Promise<
    Page<ContextEvent> & { boundary_seq: number }
  >;
  'approval.list'(a?: { status?: 'pending' | 'decided'; cursor?: string; limit?: number }): Promise<Page<Ticket>>;
  'approval.decide'(a: {
    ticket_id: string;
    decision: 'allow_once' | 'allow_for_turn' | 'deny';
    typed_confirmation?: string;
  }): Promise<{ ticket_id: string; status: 'approved' | 'denied' }>;
  'session.grant.get'(a: { session_id: string }): Promise<{ grants: { grant_id: string; class: 0 | 1 | 2 | 3 }[] }>;
  'fs_cat'(a: { path: string; base_snap_id: string }): Promise<{ content_base64: string; truncated: boolean }>;
  'fs_sed_r'(a: { path: string; base_snap_id: string; start_line: number; end_line: number }): Promise<{
    lines: string[];
    total_lines: number;
  }>;
  'tree.list'(a: { wp_id?: string; base_snap_id: string; dir_path: string; cursor?: string; limit?: number }): Promise<
    Page<{ name: string; path: string; kind: 'file' | 'dir'; size: number | null; exec: boolean; blob_sha256: string | null; tree_sha256: string | null }>
  >;
  'trace.query'(a: { session_id?: string; limit?: number }): Promise<{ spans: SpanRow[]; events?: unknown[]; has_more?: boolean }>;
  'eh.rollback_to'(a: {
    object: { kind: 'workspace' | 'conversation' | 'both'; ref: string };
    target: { tx_seq?: number; hlc?: Hlc };
    principal_token: string;
  }): Promise<{ new_snap_id: string; crossed_irreversible: TxLogRow[] }>;
  subscribe(types: NotificationType[] | '*', listener: (n: Notification) => void): () => void;
}

/* ------------------------------------------------------------------ */
/* Call recording                                                      */
/* ------------------------------------------------------------------ */

export interface RecordedCall {
  method: string;
  params: Record<string, unknown>;
  /** Monotonic index, so tests can assert order and not just counts. */
  n: number;
  ok: boolean;
  err?: ErrCode;
}

export interface SeedWorld {
  wp_id: string;
  branch_id: string;
  head_snap_id: string;
  head_hlc: Hlc;
  tx: TxLogRow[];
  sessions: SessionRow[];
  tickets: Ticket[];
  events: ContextEvent[];
  spans: SpanRow[];
  files: Map<string, { content: string; exec: boolean }>;
  /** Run-plane copy mounts shown as roots with `copy_of_snap_id` (§4.1). */
  copyMounts: { copy_id: string; mount_path: string; source_snap_id: string }[];
}

export interface HarnessOptions {
  seed?: Partial<SeedWorld>;
  /** Simulated latency per call, in ms. Use fake timers to observe in-flight states. */
  latencyMs?: number;
  /** Force a specific call to fail with a pinned `data.err`. */
  failWith?: { method: string; err: ErrCode; detail?: Record<string, unknown> }[];
}

export function createSeedWorld(over: Partial<SeedWorld> = {}): SeedWorld {
  return {
    wp_id: 'wp_test',
    branch_id: 'br_main',
    head_snap_id: 'snap_0001',
    head_hlc: { wall_ms: 1_700_000_000_000, counter: 0 },
    tx: [],
    sessions: [],
    tickets: [],
    events: [],
    spans: [],
    files: new Map(),
    copyMounts: [],
    ...over,
  };
}

/* ------------------------------------------------------------------ */
/* Keyset ordering — the harness's single definition of "correct order" */
/* ------------------------------------------------------------------ */

/** Total order pinned by api_contract: `(hlc_wall_ms, hlc_counter, tx_seq)`. */
export function compareTxKey(a: TxLogRow, b: TxLogRow): number {
  if (a.hlc_wall_ms !== b.hlc_wall_ms) return a.hlc_wall_ms - b.hlc_wall_ms;
  if (a.hlc_counter !== b.hlc_counter) return a.hlc_counter - b.hlc_counter;
  return a.tx_seq - b.tx_seq;
}

export function encodeTxCursor(row: TxLogRow): string {
  return `${row.hlc_wall_ms}.${row.hlc_counter}.${row.tx_seq}`;
}

export function decodeTxCursor(cursor: string): [number, number, number] {
  const parts = cursor.split('.').map(Number);
  if (parts.length !== 3 || parts.some((p) => !Number.isFinite(p))) throw new Error(`bad cursor: ${cursor}`);
  return [parts[0]!, parts[1]!, parts[2]!];
}

/* ------------------------------------------------------------------ */
/* The harness                                                         */
/* ------------------------------------------------------------------ */

export interface Harness {
  /** Pass to `renderWithGateway` / `withGatewayMock`. */
  client: TestGatewayClient;
  /** Append-only call log — "fetch pattern" assertions read this. */
  calls: RecordedCall[];
  world: SeedWorld;
  /** Push a notification to every subscriber. Throws if it violates §2. */
  emit(n: Notification): void;
  /** Notifications the client has actually received, in order. */
  received: Notification[];
  /** The client's acknowledged cursor; reconnect replays after it (§2). */
  lastSeen(): { hlc?: Hlc; seq?: number };
  /** Drop the SSE connection: the server keeps producing, the client sees nothing. */
  drop(): void;
  /** Reconnect from `last_seen`; returns the replayed (never `stream.delta`) events. */
  reconnect(): Notification[];
  methods(): string[];
  callsTo(method: string): RecordedCall[];
  /** Fails the test if the method was called at all. */
  expectNeverCalled(method: string): void;
  resetCalls(): void;
  /** Apply a commit as the server would, then notify. */
  commitTx(row: TxLogRow): void;
}

/** Thrown by the harness for a pinned `data.err`, with the wire envelope available. */
export class RpcCallError extends GatewayError {
  readonly code: ErrCode;
  constructor(code: ErrCode, detail?: Record<string, unknown>) {
    super(code, detail ?? {});
    this.name = 'RpcCallError';
    this.code = code;
  }
  toEnvelope(id = 1): RpcErrorEnvelope {
    return {
      jsonrpc: '2.0',
      id,
      error: {
        code: -32000,
        message: this.code,
        data: { err: this.code, ...(Object.keys(this.detail).length ? { detail: this.detail } : {}) },
      },
    };
  }
}

export function createHarness(opts: HarnessOptions = {}): Harness {
  const world = createSeedWorld(opts.seed);
  const calls: RecordedCall[] = [];
  const received: Notification[] = [];
  const listeners = new Set<(n: Notification) => void>();
  let seen: { hlc?: Hlc; seq?: number } = {};
  /** Index into `allNotifications` the client has been served up to. */
  let delivered = 0;
  const allNotifications: Notification[] = [];
  let disconnected = false;
  const latency = opts.latencyMs ?? 0;

  function record(method: string, params: Record<string, unknown>, ok: boolean, err?: ErrCode): void {
    calls.push({ method, params, n: calls.length, ok, err });
  }

  function clampLimit(requested: number | undefined): number {
    const limit = requested ?? 50;
    if (!Number.isFinite(limit) || limit <= 0 || limit > PAGE_LIMIT_MAX) {
      // api_contract: "Page size cap: 200 items (server MUST reject larger)."
      throw new RpcCallError('ErrPathRejected', { reason: 'limit outside 1..200', limit });
    }
    return Math.floor(limit);
  }

  async function dispatch<T>(method: string, params: Record<string, unknown>, fn: () => T): Promise<T> {
    const injected = opts.failWith?.find((f) => f.method === method || f.method === '*');
    if (latency > 0) await new Promise((r) => setTimeout(r, latency));
    if (injected) {
      record(method, params, false, injected.err);
      throw new RpcCallError(injected.err, injected.detail);
    }
    try {
      const out = fn();
      record(method, params, true);
      return out;
    } catch (e) {
      record(method, params, false, e instanceof RpcCallError ? e.code : 'ErrPathRejected');
      throw e;
    }
  }

  function pageTx(all: TxLogRow[], cursor: string | undefined, limit: number): Page<TxLogRow> {
    const sorted = [...all].sort(compareTxKey);
    let start = 0;
    if (cursor) {
      // "Strictly after" the cursor *key tuple*, never after one row object: a
      // row-identity compare silently drops rows sharing an HLC tick.
      const [w, c, s] = decodeTxCursor(cursor);
      while (start < sorted.length) {
        const r = sorted[start]!;
        const after = r.hlc_wall_ms > w || (r.hlc_wall_ms === w && (r.hlc_counter > c || (r.hlc_counter === c && r.tx_seq > s)));
        if (after) break;
        start += 1;
      }
    }
    const items = sorted.slice(start, start + limit);
    const has_more = start + items.length < sorted.length;
    const last = items[items.length - 1];
    return has_more && last ? { items, next_cursor: encodeTxCursor(last), has_more } : { items, has_more };
  }

  function pageByOffset<T>(rows: T[], cursor: string | undefined, limit: number): Page<T> {
    const offset = cursor ? Number(cursor) : 0;
    const items = rows.slice(offset, offset + limit);
    const has_more = offset + items.length < rows.length;
    return has_more ? { items, next_cursor: String(offset + items.length), has_more } : { items, has_more };
  }

  const branchState = () => ({
    branch_id: world.branch_id,
    head_snap_id: world.head_snap_id,
    hlc: world.head_hlc,
    version_seq: world.tx.length,
  });

  const client: TestGatewayClient = {
    'workspace.list_roots': (p) =>
      dispatch('workspace.list_roots', p as unknown as Record<string, unknown>, () => {
        if (p.wp_id !== world.wp_id) throw new RpcCallError('ErrUnknownWorkspace', { wp_id: p.wp_id });
        return {
          roots: [
            {
              wp_id: world.wp_id,
              mount_path: 'harbor/fs_1',
              host_path: 'D:/work/harbor',
              is_private: 1,
              live: true,
            },
            ...world.copyMounts.map((c) => ({
              wp_id: world.wp_id,
              mount_path: c.mount_path,
              host_path: `D:/work/reassay-copies/${c.copy_id}`,
              is_private: 0 as const,
              live: false,
              copy_of_snap_id: c.source_snap_id,
            })),
          ],
        };
      }),

    'eh.query': (p) =>
      dispatch('eh.query', p as unknown as Record<string, unknown>, () => {
        const limit = clampLimit(p.limit);
        let rows = world.tx;
        if (p.branch_id) rows = rows.filter((r) => r.branch_id === p.branch_id);
        if (p.filter?.is_reversible !== undefined) rows = rows.filter((r) => r.is_reversible === p.filter!.is_reversible);
        if (p.filter?.writer_principal) rows = rows.filter((r) => r.writer_principal === p.filter!.writer_principal);
        if (p.time_range?.from_hlc) {
          const from = p.time_range.from_hlc;
          rows = rows.filter((r) => r.hlc_wall_ms > from.wall_ms || (r.hlc_wall_ms === from.wall_ms && r.hlc_counter >= from.counter));
        }
        if (p.time_range?.to_hlc) {
          const to = p.time_range.to_hlc;
          rows = rows.filter((r) => r.hlc_wall_ms < to.wall_ms || (r.hlc_wall_ms === to.wall_ms && r.hlc_counter < to.counter));
        }
        return pageTx(rows, p.cursor, limit);
      }),

    'eh.diff': (p) =>
      dispatch('eh.diff', p as unknown as Record<string, unknown>, () => ({
        // One added line per changed path, expressed the way the port does it —
        // as a unified hunk. `ChangedFilesPanel` counts `+`/`-` lines from
        // `hunks`, not from a precomputed total, so a fixture without hunks
        // legitimately renders `+0`.
        changed_paths: [...world.files.keys()].map((path) => ({
          path,
          kind: 'modified' as const,
          hunks: [
            {
              old_start: 1,
              old_lines: 0,
              new_start: 1,
              new_lines: 1,
              lines: ['+export const added = true;'],
            },
          ],
        })),
      })),

    'branch.list': (p) =>
      dispatch('branch.list', p as unknown as Record<string, unknown>, () => ({
        branches: [
          {
            branch_id: world.branch_id,
            head_snap_id: world.head_snap_id,
            fork_snap_id: 'snap_0000',
            version_seq: world.tx.length,
          },
        ],
      })),

    'branch.head': (p) =>
      dispatch('branch.head', p as unknown as Record<string, unknown>, () => {
        if (p.branch_id !== world.branch_id) throw new RpcCallError('ErrStaleBranch', { branch_id: p.branch_id });
        return branchState();
      }),

    'snapshot.get': (p) =>
      dispatch('snapshot.get', p as unknown as Record<string, unknown>, () => ({
        snap_id: p.snap_id,
        parent_snap_id: null,
        hlc: world.head_hlc,
        root_tree_sha256: 'tree_stub',
      })),

    'session.list': (p = {}) =>
      dispatch('session.list', p as unknown as Record<string, unknown>, () => {
        const limit = clampLimit(p.limit);
        let rows = world.sessions;
        if (p.wp_id) rows = rows.filter((s) => s.wp_id === p.wp_id);
        if (p.wait_state) rows = rows.filter((s) => s.wait_state === p.wait_state);
        return pageByOffset(rows, p.cursor, limit);
      }),

    'session.get': (p) =>
      dispatch('session.get', p as unknown as Record<string, unknown>, () => {
        const s = world.sessions.find((x) => x.session_id === p.session_id);
        if (!s) throw new RpcCallError('ErrUnknownWorkspace', { session_id: p.session_id });
        return s;
      }),

    'context.read': (p) =>
      dispatch('context.read', p as unknown as Record<string, unknown>, () => {
        const limit = clampLimit(p.limit);
        const rows = [...world.events].sort((a, b) => a.seq - b.seq);
        const after = p.cursor ? Number(p.cursor) : (p.from_seq ?? 1) - 1;
        const within = rows.filter((e) => e.seq > after && (p.to_seq === undefined || e.seq <= p.to_seq));
        const items = within.slice(0, limit);
        const has_more = items.length < within.length;
        const last = items[items.length - 1];
        return {
          items,
          ...(has_more && last ? { next_cursor: String(last.seq) } : {}),
          has_more,
          boundary_seq: rows.length ? rows[rows.length - 1]!.seq : 0,
        };
      }),

    'approval.list': (p = {}) =>
      dispatch('approval.list', p as unknown as Record<string, unknown>, () => {
        const limit = clampLimit(p.limit);
        // Destructive tickets sort last so a batch UI cannot accidentally swallow them.
        const rows = [...world.tickets].sort((a, b) => a.tier - b.tier || a.ticket_id.localeCompare(b.ticket_id));
        return pageByOffset(rows, p.cursor, limit);
      }),

    'approval.decide': (p) =>
      dispatch('approval.decide', p as unknown as Record<string, unknown>, () => {
        const t = world.tickets.find((x) => x.ticket_id === p.ticket_id);
        if (!t) throw new RpcCallError('ErrTicketConsumed', { ticket_id: p.ticket_id });
        if (t.expires_at_ms <= Date.now()) {
          // "ErrTicketExpired (expiry resolves to deny)" — api_contract §1.4.
          throw new RpcCallError('ErrTicketExpired', { ticket_id: t.ticket_id, expires_at_ms: t.expires_at_ms });
        }
        const destructive = t.tier === 3 || t.is_reversible === 0;
        if (destructive && p.decision !== 'deny') {
          // The typed token is the endpoint name for egress, else the op name —
          // matching `DestructiveApprovalDialog`'s `expected` (§7.3).
          const expected = t.egress?.typed_token ?? t.op;
          if (p.typed_confirmation !== expected) {
            throw new RpcCallError('ErrConfirmationMismatch', { expected });
          }
        }
        world.tickets = world.tickets.filter((x) => x.ticket_id !== p.ticket_id);
        return { ticket_id: p.ticket_id, status: p.decision === 'deny' ? ('denied' as const) : ('approved' as const) };
      }),

    'session.grant.get': (p) =>
      dispatch('session.grant.get', p as unknown as Record<string, unknown>, () => ({
        grants: [{ grant_id: 'g1', class: 1 }],
      })),

    'fs_cat': (p) =>
      dispatch('fs_cat', p as unknown as Record<string, unknown>, () => {
        const content = world.files.get(p.path);
        if (content === undefined) throw new RpcCallError('ErrPathRejected', { path: p.path });
        return { content_base64: btoa(unescape(encodeURIComponent(content))), truncated: false };
      }),

    'fs_sed_r': (p) =>
      dispatch('fs_sed_r', p as unknown as Record<string, unknown>, () => {
        if (p.end_line - p.start_line + 1 > 2000) {
          throw new RpcCallError('ErrPathRejected', { reason: 'window exceeds 2000 lines' });
        }
        const content = world.files.get(p.path);
        if (content === undefined) throw new RpcCallError('ErrPathRejected', { path: p.path });
        const all = content.split('\n');
        return { lines: all.slice(p.start_line - 1, p.end_line), total_lines: all.length };
      }),

    'tree.list': (p) =>
      dispatch('tree.list', p as unknown as Record<string, unknown>, () => {
        const limit = clampLimit(p.limit);
        // One level only. Deriving children from stored paths is exactly the
        // "never the whole tree" contract this suite asserts on the call pattern.
        const prefix = p.dir_path ? `${p.dir_path}/` : '';
        const children = new Map<string, { name: string; path: string; kind: 'file' | 'dir' }>();
        for (const path of world.files.keys()) {
          if (!path.startsWith(prefix)) continue;
          const rest = path.slice(prefix.length);
          if (!rest) continue;
          const seg = rest.split('/')[0]!;
          const isDir = rest.includes('/');
          children.set(seg, { name: seg, path: `${prefix}${seg}`, kind: isDir ? 'dir' : 'file' });
        }
        const rows = [...children.values()]
          .sort((a, b) => a.path.localeCompare(b.path))
          .map((c) => ({
            ...c,
            size: c.kind === 'file' ? (world.files.get(c.path)?.length ?? 0) : null,
            exec: false,
            blob_sha256: c.kind === 'file' ? 'blob_stub' : null,
            tree_sha256: c.kind === 'dir' ? 'tree_stub' : null,
          }));
        return pageByOffset(rows, p.cursor, limit);
      }),

    'trace.query': (p) =>
      dispatch('trace.query', p as unknown as Record<string, unknown>, () => {
        const limit = clampLimit(p.limit);
        const rows = p.session_id ? world.spans.filter((s) => s.session_id === p.session_id) : world.spans;
        return { spans: rows.slice(0, limit), events: [], has_more: rows.length > limit };
      }),

    'eh.rollback_to': (p) =>
      dispatch('eh.rollback_to', p as unknown as Record<string, unknown>, () => {
        const target = p.target.tx_seq;
        const crossed = target === undefined ? [] : world.tx.filter((r) => r.tx_seq > target && r.is_reversible === 0);
        // Forward compensating commit: the head moves FORWARD, never backward.
        const newSnap = `snap_rb_${world.tx.length + 1}`;
        world.head_snap_id = newSnap;
        return { new_snap_id: newSnap, crossed_irreversible: crossed };
      }),

    subscribe: (listener) => listener as never,
  };

  // `subscribe` takes (types, listener); keep the signature honest without
  // duplicating the union type in the object literal above.
  const subscribeImpl: TestGatewayClient['subscribe'] = (_types, listener) => {
    listeners.add(listener);
    return () => void listeners.delete(listener);
  };
  (client as { subscribe: TestGatewayClient['subscribe'] }).subscribe = subscribeImpl;

  function assertPayloadFree(n: Notification): void {
    if (n.type === PAYLOAD_BEARING_NOTIFICATION) return;
    const forbidden = ['blocks', 'content', 'delta', 'text', 'body', 'payload', 'args_json', 'result', 'events'];
    const bad = Object.keys(n as Record<string, unknown>).filter((k) => forbidden.includes(k));
    if (bad.length > 0) {
      throw new Error(`notification ${n.type} carries payload field(s) ${bad.join(', ')} — api_contract.md §2 forbids this`);
    }
  }

  function advanceSeen(n: Notification): void {
    if (n.type === 'context.event_appended') seen = { ...seen, seq: Math.max(seen.seq ?? 0, n.seq) };
    if ('hlc' in n && n.hlc) seen = { ...seen, hlc: n.hlc };
  }

  const harness: Harness = {
    client,
    calls,
    world,
    received,
    emit(n) {
      assertPayloadFree(n);
      allNotifications.push(n);
      if (disconnected) return; // the client's cursor freezes; the server log grows
      advanceSeen(n);
      delivered = allNotifications.length;
      received.push(n);
      for (const l of [...listeners]) l(n);
    },
    lastSeen: () => ({ ...seen }),
    drop() {
      disconnected = true;
    },
    reconnect() {
      disconnected = false;
      const missed = allNotifications.slice(delivered).filter((n) => n.type !== PAYLOAD_BEARING_NOTIFICATION);
      delivered = allNotifications.length;
      received.push(...missed);
      for (const n of missed) advanceSeen(n);
      for (const l of [...listeners]) for (const n of missed) l(n);
      return missed;
    },
    methods: () => calls.map((c) => c.method),
    callsTo: (method) => calls.filter((c) => c.method === method),
    expectNeverCalled(method) {
      const hit = calls.filter((c) => c.method === method);
      if (hit.length > 0) {
        throw new Error(`expected ${method} never to be called, saw ${hit.length}: ${JSON.stringify(hit[0]!.params)}`);
      }
    },
    resetCalls() {
      calls.length = 0;
    },
    commitTx(row) {
      world.tx.push(row);
      world.head_snap_id = row.new_snap_id;
      world.head_hlc = { wall_ms: row.hlc_wall_ms, counter: row.hlc_counter };
      harness.emit({
        type: 'snapshot.committed',
        branch_id: row.branch_id,
        new_snap_id: row.new_snap_id,
        tx_seq: row.tx_seq,
        hlc: { wall_ms: row.hlc_wall_ms, counter: row.hlc_counter },
      });
    },
  };

  return harness;
}

/* ------------------------------------------------------------------ */
/* Fixture builders (pinned field names only)                          */
/* ------------------------------------------------------------------ */

let txSeqCounter = 0;
let ticketCounter = 0;

export function resetFixtureCounters(): void {
  txSeqCounter = 0;
  ticketCounter = 0;
}

export function makeTx(over: Partial<TxLogRow> = {}): TxLogRow {
  txSeqCounter += 1;
  const seq = over.tx_seq ?? txSeqCounter;
  return {
    tx_seq: seq,
    branch_id: 'br_main',
    hlc_wall_ms: 1_700_000_000_000 + seq * 1000,
    hlc_counter: 0,
    base_snap_id: `snap_${seq - 1}`,
    new_snap_id: `snap_${seq}`,
    writer_principal: 'session:s_01/agent',
    is_reversible: 1,
    changed_path_count: 1,
    invocation_ids: [`inv_${seq}`],
    ...over,
  };
}

export function makeTicket(over: Partial<Ticket> = {}): Ticket {
  ticketCounter += 1;
  return {
    ticket_id: over.ticket_id ?? `tkt_${String(ticketCounter).padStart(4, '0')}`,
    session_id: 's_01',
    op: 'fs_rm_r',
    args_human: 'fs_rm_r project_name/fs_1/dist',
    args_sha256: `sha_${ticketCounter}`,
    tier: 1,
    is_reversible: 1,
    tainted_private: 0,
    wp_scopes: ['repo/dist'],
    expires_at_ms: Date.now() + 300_000,
    intent: 'clean the previous build output',
    ...over,
  };
}

export function makeSession(over: Partial<SessionRow> = {}): SessionRow {
  return {
    session_id: 's_01',
    wp_id: 'wp_test',
    branch_id: 'br_main',
    active_context_id: 'ctx_01',
    wait_state: 'Ready',
    tainted_private: 0,
    model_spec: { endpoint_id: 'deepseek-official', model_id: 'deepseek-chat' },
    ...over,
  };
}

export function makeEvent(over: Partial<ContextEvent> = {}): ContextEvent {
  return { seq: 1, role: 'assistant', blocks: [], ...over };
}
