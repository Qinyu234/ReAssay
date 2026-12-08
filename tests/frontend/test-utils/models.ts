/**
 * Shared pure logic under test, expressed as *reference models*.
 *
 * Why models instead of importing app internals directly: the property suite has
 * to state the spec's law independently of the implementation, otherwise the
 * test just restates the bug. Each model below is the shortest correct reading of
 * the cited spec clause, written so a wrong implementation fails it.
 *
 * At integration `PLAN.md` §Integration-Contract maps each model to the app module
 * that must satisfy the same law; the `describe.each` adapter at the bottom lets a
 * single property file exercise both the model (Phase 1) and the real module
 * (Phase 2) without duplicating assertions.
 */

/* ------------------------------------------------------------------ */
/* (a) Keyset pagination — api_contract.md §Pagination                 */
/* ------------------------------------------------------------------ */

export interface HlcKey {
  hlc_wall_ms: number;
  hlc_counter: number;
  tx_seq: number;
}

/** The pinned total order. Total is load-bearing: pagination must never tie. */
export function cmpKey(a: HlcKey, b: HlcKey): number {
  if (a.hlc_wall_ms !== b.hlc_wall_ms) return a.hlc_wall_ms - b.hlc_wall_ms;
  if (a.hlc_counter !== b.hlc_counter) return a.hlc_counter - b.hlc_counter;
  return a.tx_seq - b.tx_seq;
}

export function encodeCursor(k: HlcKey): string {
  return `${k.hlc_wall_ms}.${k.hlc_counter}.${k.tx_seq}`;
}

export function decodeCursor(c: string): HlcKey {
  const [w, c2, s] = c.split('.').map(Number);
  if (![w, c2, s].every((n) => Number.isFinite(n))) throw new Error(`malformed cursor: ${c}`);
  return { hlc_wall_ms: w!, hlc_counter: c2!, tx_seq: s! };
}

/**
 * Reference keyset read: one page strictly after `cursor` under the total order.
 * `limit` is clamped by the caller to the 200 cap; this function never re-sorts
 * by a different key (that is the classic skip/duplicate bug).
 */
export function referencePage<T extends HlcKey>(
  rowsAfter: readonly T[],
  cursor: string | undefined,
  limit: number,
): { items: T[]; next_cursor?: string; has_more: boolean } {
  const sorted = [...rowsAfter].sort(cmpKey);
  let start = 0;
  if (cursor) {
    const k = decodeCursor(cursor);
    while (start < sorted.length && cmpKey(sorted[start]!, k) <= 0) start += 1;
  }
  const items = sorted.slice(start, start + limit);
  const has_more = start + items.length < sorted.length;
  const last = items[items.length - 1];
  return has_more && last ? { items, next_cursor: encodeCursor(last), has_more } : { items, has_more };
}

/* ------------------------------------------------------------------ */
/* (b) Merged tool cards — frontend.md §4.2 / §8.2                     */
/* ------------------------------------------------------------------ */

export interface ToolCall {
  call_id: string;
  name: string;
  args_sha256: string;
}

export interface MergedGroup {
  name: string;
  args_sha256: string;
  count: number;
  call_ids: string[];
}

/**
 * Merge rule: consecutive runs of identical `(name, args_sha256)` collapse into
 * one card with a count (§4.2 "Consecutive identical calls merge with a count").
 * Non-consecutive repeats must NOT merge — that is the maximality clause.
 */
export function mergeToolCalls(calls: readonly ToolCall[]): MergedGroup[] {
  const out: MergedGroup[] = [];
  for (const c of calls) {
    const last = out[out.length - 1];
    if (last && last.name === c.name && last.args_sha256 === c.args_sha256) {
      last.count += 1;
      last.call_ids.push(c.call_id);
    } else {
      out.push({ name: c.name, args_sha256: c.args_sha256, count: 1, call_ids: [c.call_id] });
    }
  }
  return out;
}

/* ------------------------------------------------------------------ */
/* (c) Stream buffer — frontend.md §8.1 (revised), spec/ui/StreamBuffer.tla */
/* ------------------------------------------------------------------ */

/**
 * The revised §8.1 obligation triplet. "Atomically swapped" is gone because it
 * is impossible: `context.event_appended` carries ids only (§2), so the swap
 * spans a refetch round trip while deltas keep arriving.
 *
 *   1. HOLD    — on notify, the buffer is *retained*, not cleared. Discarding
 *                early (`eagerClear`) is dishonest in principle: it deletes the
 *                evidence needed to detect its own lost tokens.
 *   2. COMPARE — the refetched committed event is reconciled against the held
 *                buffer by `(turn_id, block_index)`; deltas that arrived during
 *                the round trip are merged in order.
 *   3. FLAG    — a delta for an already-committed turn, or a `block_index` the
 *                committed event does not cover, surfaces a gap marker and a
 *                targeted tail refetch. Never silently dropped, never doubled.
 *
 * The invariants mirrored from the TLA+ model, by their names there:
 *   H1 NoDuplicateToken   no token painted twice for a block
 *   H2 NoCommitLoss       everything the committed body contains is painted
 *   H3 NoSilentLoss       anything ever painted is still painted, or flagged
 *   H4 LateDeltaSurfaced  a token beyond the body ⇒ the gap marker is up
 *   H5 BlockOnce          a block card never appears twice in the flow
 */

export interface Delta {
  type: 'delta';
  turn_id: string;
  block_index: number;
  delta: string;
}

/** `context.event_appended` — ids only, no payload (§2). */
export interface Notify {
  type: 'notify';
  turn_id: string;
  block_index: number;
}

/** The refetched committed body for one block: the token count it contains. */
export interface BodyArrives {
  type: 'body';
  turn_id: string;
  block_index: number;
  /** Number of tokens in the committed event's block. */
  token_count: number;
}

export type StreamOp = Delta | Notify | BodyArrives;

export interface BlockState {
  /**
   * Token indices the producer has emitted for this block. Model assumption A3
   * (`spec/ui/StreamBuffer.tla`): there is **one** tokenization per block, so a
   * delta and a body position denote the same token. Tokens are therefore
   * indices (1..n), not strings — the interesting failure is a *length*
   * disagreement between the stream and the body, and indices make that exact.
   */
  produced: number;
  /** Tokens painted at some point — the ghost `seen` in the model. */
  seen: number[];
  /** Tokens currently held (the buffer). Retained across notify under HOLD. */
  held: number[];
  notified: boolean;
  /** -1 = body not yet fetched. */
  bodyTokens: number;
  /** Gap marker shown for this block. */
  flagged: boolean;
  /** Tail refetches requested for this block (targeted, not a global reload). */
  tailRefetches: number;
}

export interface StreamState {
  blocks: Map<string, BlockState>;
  /** The flow's block list, in commit order — H5 lives here. */
  flow: string[];
}

const blockKey = (turn_id: string, block_index: number) => `${turn_id}#${block_index}`;

export function emptyStream(): StreamState {
  return { blocks: new Map(), flow: [] };
}

function blockOf(state: StreamState, key: string): BlockState {
  let b = state.blocks.get(key);
  if (!b) {
    b = { produced: 0, seen: [], held: [], notified: false, bodyTokens: -1, flagged: false, tailRefetches: 0 };
    state.blocks.set(key, b);
  }
  return b;
}

/**
 * Drives the reference stream machine.
 *
 * Returns the same (mutated) state, so a property can fold a list of ops and then
 * assert the invariants over the final state — exactly how the TLA+ model checks
 * safety over a whole trace.
 */
export function applyStreamOp(state: StreamState, op: StreamOp): StreamState {
  const key = blockKey(op.turn_id, op.block_index);
  const b = blockOf(state, key);

  if (op.type === 'delta') {
    // The producer emitted another token for this block; its index is its
    // identity under assumption A3.
    b.produced += 1;
    const idx = b.produced;
    if (b.bodyTokens >= 0) {
      // FLAG: a delta for an already-committed block, or one the body did not
      // cover. It is never appended to the committed text (that would
      // double-render) and never silently dropped (that would lose a token): it
      // raises the gap marker and requests a targeted tail refetch.
      b.seen.push(idx);
      b.flagged = true;
      b.tailRefetches += 1;
      return state;
    }
    // HOLD: uncommitted, so the token is buffered and painted.
    b.held.push(idx);
    b.seen.push(idx);
    return state;
  }

  if (op.type === 'notify') {
    // HOLD: nothing is cleared here. The buffer stays until the body lands.
    b.notified = true;
    if (!state.flow.includes(key)) state.flow.push(key);
    return state;
  }

  // COMPARE: the committed event arrives and is reconciled block-by-block.
  //
  // The committed event is authoritative for *which blocks exist*. Any held
  // block the commit does not cover becomes a gap marker (reason
  // `uncovered_block_index`) plus a targeted tail refetch — it must not simply
  // vanish with the retired buffer.
  //
  // A body cannot legitimately precede its notify: the refetch is *triggered* by
  // `context.event_appended` (TLA+ `BodyArrives` requires `notified[b]`). Such
  // an op is dropped rather than modelled, so the property cannot be satisfied
  // by exploring unreachable interleavings.
  if (!b.notified) return state;
  if (b.bodyTokens >= 0) return state; // a body resolves once
  b.bodyTokens = op.token_count;

  // `seen` tokens beyond the body's coverage, and any painted block whose
  // content the commit does not contain, are a real gap.
  const tokensBeyondBody = b.seen.filter((t) => t > op.token_count).length;
  if (tokensBeyondBody > 0) {
    b.flagged = true;
    b.tailRefetches += 1;
  }
  // The buffer is retired only now — after the comparison, never at notify.
  b.held = [];
  return state;
}

/** The tokens actually painted for a block, per §8.1: the body wins once known. */
export function renderedTokens(b: BlockState): number[] {
  if (b.bodyTokens >= 0) return Array.from({ length: b.bodyTokens }, (_, i) => i + 1);
  return [...b.held];
}

/* ---- The five invariants, as executable predicates ---- */

/** H1: no token is painted twice for the same block. */
export function h1NoDuplicateToken(state: StreamState): string[] {
  const violations: string[] = [];
  for (const [key, b] of state.blocks) {
    const r = renderedTokens(b);
    if (new Set(r).size !== r.length) violations.push(key);
  }
  return violations;
}

/** H2: everything the committed body contains is painted. */
export function h2NoCommitLoss(state: StreamState): boolean {
  for (const b of state.blocks.values()) {
    if (b.bodyTokens < 0) continue;
    if (renderedTokens(b).length < b.bodyTokens) return false;
  }
  return true;
}

/**
 * H3: no silent retraction. Everything ever painted is either still painted, or
 * a gap marker admits it. Cannot be satisfied by painting nothing — that *is*
 * the retraction.
 */
export function h3NoSilentLoss(state: StreamState): string[] {
  const violations: string[] = [];
  for (const [key, b] of state.blocks) {
    const stillPainted = new Set(renderedTokens(b));
    const lost = b.seen.filter((t) => !stillPainted.has(t));
    if (lost.length > 0 && !b.flagged) violations.push(key);
  }
  return violations;
}

/** H4: if a painted token exceeds the body, the marker must be up. */
export function h4LateDeltaSurfaced(state: StreamState): string[] {
  const violations: string[] = [];
  for (const [key, b] of state.blocks) {
    if (b.bodyTokens < 0) continue;
    if (b.seen.length > b.bodyTokens && !b.flagged) violations.push(key);
  }
  return violations;
}

/** H5: the flow never shows the same block card twice. */
export function h5BlockOnce(state: StreamState): boolean {
  return new Set(state.flow).size === state.flow.length;
}

/** Total tail-refetch requests — the call pattern a test can assert on. */
export function totalTailRefetches(state: StreamState): number {
  let n = 0;
  for (const b of state.blocks.values()) n += b.tailRefetches;
  return n;
}

/* ------------------------------------------------------------------ */
/* (d) Approval countdown — frontend.md §7.1 / api_contract §1.4        */
/* ------------------------------------------------------------------ */

export type CountdownResolution = 'pending' | 'deny';

/**
 * Countdown → deny. Never allow (§7.1 "expiring to deny (never to allow)").
 *
 * Deliberately absolute-time based: `expires_at_ms` comes from the server, so a
 * client clock jump must never extend the window. `seenExpired` is the latch:
 * once the card has shown "expired", winding the clock backwards must not
 * resurrect an approvable card.
 */
export function resolveCountdown(expires_at_ms: number, seenExpired: boolean, now: number): CountdownResolution {
  if (seenExpired) return 'deny';
  return now >= expires_at_ms ? 'deny' : 'pending';
}

/** Remaining ms, clamped at zero; used for the visible `04:37` label. */
export function remainingMs(expires_at_ms: number, now: number): number {
  return Math.max(0, expires_at_ms - now);
}

/* ------------------------------------------------------------------ */
/* (e) Windowed fetch + node budget — frontend.md §6.2 / §4.3          */
/* ------------------------------------------------------------------ */

export interface FetchWindow {
  from_ms: number;
  to_ms: number;
}

/**
 * Visible range ±20%, per §6.2 ("only the visible HLC range ±20% is queried").
 * Must always cover the viewport; over-fetching is allowed but bounded.
 */
export function fetchWindowFor(viewport: FetchWindow): FetchWindow {
  const span = Math.max(0, viewport.to_ms - viewport.from_ms);
  const pad = span * 0.2;
  return { from_ms: viewport.from_ms - pad, to_ms: viewport.to_ms + pad };
}

export function windowCovers(win: FetchWindow, viewport: FetchWindow): boolean {
  return win.from_ms <= viewport.from_ms && win.to_ms >= viewport.to_ms;
}

/** Hard node budget (§4.3): "≤ 2–3k visible nodes", enforced by collapse. */
export const NODE_BUDGET = 2400;

export interface NodeLike {
  id: string;
  lane: string;
  hlc_ms: number;
  is_head: boolean;
  is_fork_anchor: boolean;
}

/**
 * Lane-axis collapse (§6.3): hide non-head nodes, keep fork anchors and heads.
 * This is the cheapest of the three axes and therefore the reference for
 * "collapse always brings the count within budget".
 */
export function collapseLanes(nodes: readonly NodeLike[]): NodeLike[] {
  return nodes.filter((n) => n.is_head || n.is_fork_anchor);
}

/** Time-axis collapse into fixed buckets, keeping one representative per bucket. */
export function collapseTime(nodes: readonly NodeLike[], bucket_ms: number): NodeLike[] {
  const seen = new Set<string>();
  const out: NodeLike[] = [];
  for (const n of nodes) {
    const bucket = `${n.lane}:${Math.floor(n.hlc_ms / Math.max(1, bucket_ms))}`;
    if (seen.has(bucket)) continue;
    seen.add(bucket);
    out.push(n);
  }
  return out;
}

/** Time-axis collapse keeps the HEAD of each lane even if its bucket is deduped. */
export function collapseTimeKeepingHeads(nodes: readonly NodeLike[]): NodeLike[] {
  // Bucket until under budget, widening geometrically. Heads/anchors are exempt.
  for (let bucket = 60_000; bucket <= 86_400_000; bucket *= 2) {
    const kept = collapseTime(nodes, bucket);
    const keptIds = new Set(kept.map((n) => n.id));
    const pinned = nodes.filter((n) => (n.is_head || n.is_fork_anchor) && !keptIds.has(n.id));
    const merged = [...kept, ...pinned];
    if (merged.length <= NODE_BUDGET) return merged;
  }
  // Last resort: lane collapse is guaranteed minimal.
  return collapseLanes(nodes);
}

export interface CollapseResult {
  nodes: NodeLike[];
  /** True when collapse alone could not reach the budget and lazy-load must shrink the window. */
  irreducible: boolean;
  /** Nodes collapse is forbidden to hide (§6.3 keeps heads and fork anchors). */
  pinned_count: number;
}

/**
 * The *honest* budget function. `frontend.md` §4.3 says the budget is enforced
 * "by collapsing **+ lazy loading**, not by hoping", so collapse is only one of
 * two levers. When every visible node is a head or a fork anchor, no collapse
 * axis can remove anything — that is a real state (a very wide fork fan-out) and
 * it must be reported, not hidden by silently dropping anchors.
 *
 * Invariant the property checks:
 *   nodes.length <= NODE_BUDGET  OR  (irreducible && nodes are exactly the pinned set)
 * i.e. we never exceed budget *without* saying so, and we never reach it by
 * deleting something the spec forbids hiding.
 */
export function collapseToBudget(nodes: readonly NodeLike[]): CollapseResult {
  const pinned = nodes.filter((n) => n.is_head || n.is_fork_anchor);
  const collapsed = collapseTimeKeepingHeads(nodes);
  if (collapsed.length <= NODE_BUDGET) {
    return { nodes: collapsed, irreducible: false, pinned_count: pinned.length };
  }
  if (pinned.length > NODE_BUDGET) {
    // Irreducible: only the other lever (lazy window fetch) can help.
    return { nodes: pinned, irreducible: true, pinned_count: pinned.length };
  }
  return { nodes: collapsed, irreducible: false, pinned_count: pinned.length };
}

/* ------------------------------------------------------------------ */
/* (f) Cache invalidation — frontend.md §5.2, §5.1 (revised caveat)      */
/* ------------------------------------------------------------------ */

export interface CacheEntry {
  key: string;
  /** `'snapshot'` entries are permanently cacheable; `'head'` entries are not. */
  kind: 'snapshot' | 'head';
  snapshotKey?: string;
  fetchedAt: number;
  /** The body this entry holds, for same-key/different-content detection. */
  body?: string;
}

/**
 * `snapshot.committed` must refetch the branch head pointer and **never**
 * invalidate `snapId`-keyed entries (§5.2: "never touch snapId-keyed caches").
 * Returns the keys to invalidate.
 */
export function invalidateOnCommit(entries: readonly CacheEntry[], branchId: string): string[] {
  return entries.filter((e) => e.kind === 'head' && e.key === `branch:${branchId}`).map((e) => e.key);
}

/**
 * §5.1 caveat, TLA+ `spec/ui/CacheCoherence.tla` (result C2 + the disproved
 * hypothesis):
 *
 * "Never invalidated" is sound *only* because the backend's `snapshots`/`tx_log`
 * are append-only. No cache-local invariant can distinguish a backend
 * history-rewrite from a client mis-keying — both leave exactly one body under
 * the key. Therefore the client **does not repair** a same-key/different-content
 * observation: it raises a catastrophic-corruption hard error.
 *
 * Silently overwriting would destroy the only evidence that history moved, and
 * would leave the UI confidently rendering a wrong tree under an
 * immutable-looking address (README §3.5 explicitly names this the worst
 * outcome).
 */
export type CacheObservation =
  | { kind: 'fresh' }
  | { kind: 'hit'; body: string }
  | { kind: 'catastrophic-corruption'; key: string; stored: string; observed: string };

export function observeSnapshotRead(entries: readonly CacheEntry[], key: string, freshBody: string): CacheObservation {
  const existing = entries.find((e) => e.key === key && e.kind === 'snapshot');
  if (!existing) return { kind: 'fresh' };
  if (existing.body === undefined) return { kind: 'hit', body: freshBody };
  if (existing.body === freshBody) return { kind: 'hit', body: existing.body };
  // Same key, different content: never overwrite, never "repair".
  return { kind: 'catastrophic-corruption', key, stored: existing.body, observed: freshBody };
}

/** Applies a read to the cache, refusing to overwrite on corruption. */
export function applySnapshotRead(entries: CacheEntry[], key: string, freshBody: string, now: number): {
  entries: CacheEntry[];
  observation: CacheObservation;
} {
  const observation = observeSnapshotRead(entries, key, freshBody);
  if (observation.kind === 'catastrophic-corruption') {
    // The cache is left byte-identical: no silent overwrite, no eviction.
    return { entries, observation };
  }
  if (observation.kind === 'hit') return { entries, observation };
  return {
    entries: [...entries, { key, kind: 'snapshot', snapshotKey: key, fetchedAt: now, body: freshBody }],
    observation,
  };
}

/* ------------------------------------------------------------------ */
/* (g) Batch approval eligibility — frontend.md §7.2 (revised)           */
/* ------------------------------------------------------------------ */

/** Tiers per §7.2. `is_reversible = 0` is destructive whatever the tier says. */
export type ApprovalTier = 'read' | 'write' | 'destructive';

export interface ApprovableTicket {
  ticket_id: string;
  tier: 0 | 1 | 2 | 3;
  is_reversible: 0 | 1;
  tainted_private?: 0 | 1;
  session_tainted?: 0 | 1;
}

export function tierOf(t: ApprovableTicket): ApprovalTier {
  if (t.tier === 3 || t.is_reversible === 0) return 'destructive';
  if (t.tier === 0) return 'read';
  return 'write';
}

export interface BatchGate {
  /** Rows the checklist may contain: same-tier writes only. */
  rows: ApprovableTicket[];
  /** `Approve all visible` is *disabled*, not merely guarded (§7.2 revised). */
  approveAllDisabled: boolean;
  /** Why it is disabled, when it is. */
  disabledReason: 'destructive-in-view' | null;
  /** A typed confirmation is required before the batch may be approved. */
  requiresTypedConfirmation: boolean;
}

/**
 * The corrected §7.2 rule. There is **no** "approve all" path that can include an
 * `is_reversible = 0` op — typed confirmation or not. The button is disabled
 * while any destructive ticket is *in view*, because a live-but-guarded button is
 * one mis-placed `if` from being the bug TLA+ config `ApprovalGate_FlatBatch`
 * exhibits.
 *
 * Separately, a `tainted_private = 1` session still requires typed confirmation
 * for the (non-destructive) batch — the no-write-down rule.
 */
export function batchGate(tickets: readonly ApprovableTicket[]): BatchGate {
  const destructives = tickets.filter((t) => tierOf(t) === 'destructive');
  const writes = tickets.filter((t) => tierOf(t) === 'write');
  const anyDestructive = destructives.length > 0;
  const tainted = writes.some((t) => t.tainted_private === 1 || t.session_tainted === 1);
  return {
    rows: writes,
    approveAllDisabled: anyDestructive,
    disabledReason: anyDestructive ? 'destructive-in-view' : null,
    // Typed confirmation is required for tainted batches, but it never unlocks
    // a destructive batch — that is unreachable by construction.
    requiresTypedConfirmation: !anyDestructive && tainted,
  };
}
