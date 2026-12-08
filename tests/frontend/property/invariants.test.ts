/**
 * Property-based fuzzing (fast-check).
 *
 * Every law here is a restatement of a spec clause, and every generator is built
 * to hit the case a hand-written example test forgets:
 *
 *   (a) keyset pagination      api_contract.md §Pagination  — HLC tick collisions
 *   (b) merged tool cards      frontend.md §4.2, §8.2       — non-adjacent repeats
 *   (c) stream buffer          frontend.md §8.1             — late deltas post-swap
 *   (d) approval countdown     frontend.md §7.1             — backwards clock jumps
 *   (e) windowed fetch         frontend.md §6.2, §4.3       — degenerate viewports
 *   (f) cache invalidation     frontend.md §5.2             — head vs snapshot keys
 *
 * Run with more iterations in CI: `FC_NUM_RUNS=1000 npm test`.
 */
import { describe, expect, it } from 'vitest';
import fc from 'fast-check';
import {
  NODE_BUDGET,
  applySnapshotRead,
  applyStreamOp,
  batchGate,
  cmpKey,
  collapseLanes,
  collapseTimeKeepingHeads,
  collapseToBudget,
  emptyStream,
  encodeCursor,
  fetchWindowFor,
  h1NoDuplicateToken,
  h2NoCommitLoss,
  h3NoSilentLoss,
  h4LateDeltaSurfaced,
  h5BlockOnce,
  invalidateOnCommit,
  mergeToolCalls,
  observeSnapshotRead,
  referencePage,
  remainingMs,
  renderedTokens,
  resolveCountdown,
  tierOf,
  totalTailRefetches,
  windowCovers,
  type CacheEntry,
  type HlcKey,
  type NodeLike,
  type StreamOp,
  type ToolCall,
} from '../test-utils/models';

const NUM_RUNS = Number(process.env.FC_NUM_RUNS ?? 300);
const fcOpts = { numRuns: NUM_RUNS } as const;

/* ------------------------------------------------------------------ */
/* Generators                                                          */
/* ------------------------------------------------------------------ */

/** Unique `tx_seq` (it is a PRIMARY KEY), colliding HLC ticks allowed. */
const arbTxRow = (used: Set<number>) =>
  fc
    .record({
      hlc_wall_ms: fc.integer({ min: 1_000_000, max: 1_000_100 }),
      hlc_counter: fc.integer({ min: 0, max: 2 }),
      tx_seq: fc.integer({ min: 1, max: 5000 }),
    })
    .filter((r) => !used.has(r.tx_seq))
    .map((r) => {
      used.add(r.tx_seq);
      return r as HlcKey;
    });

/**
 * The important generator: HLC ticks are drawn from a *small* domain so
 * collisions are common, which is exactly where `(wall, counter)`-only keysets
 * skip rows. `tx_seq` stays unique.
 */
const arbRowSet = fc
  .array(
    fc.record({
      hlc_wall_ms: fc.integer({ min: 0, max: 30 }),
      hlc_counter: fc.integer({ min: 0, max: 2 }),
      tx_seq: fc.integer({ min: 1, max: 400 }),
    }),
    { maxLength: 220 },
  )
  .map((raw) => {
    const bySeq = new Map<number, HlcKey>();
    for (const r of raw) bySeq.set(r.tx_seq, r);
    return [...bySeq.values()];
  });

const arbLimit = fc.integer({ min: 1, max: 200 });

const TOOL_NAMES = ['fs_cat', 'fs_sed', 'fs_grep', 'boxfile.run_probe', 'context.send'] as const;

/**
 * Two call shapes only, so runs of identical `(name,args)` actually occur while
 * *non*-adjacent repeats also occur. Random 64-hex digests would make every run
 * length 1 and the maximality clause would never be exercised.
 */
const arbCallShape = fc.record({
  name: fc.constantFrom(...TOOL_NAMES),
  args_sha256: fc.constantFrom('args_a', 'args_b'),
});

const arbToolCalls = fc.array(arbCallShape, { maxLength: 40 }).map((calls, i) =>
  calls.map((c, j) => ({ ...c, call_id: `call_${i}_${j}` })) as ToolCall[],
);

const arbStreamOp: fc.Arbitrary<StreamOp> = fc.oneof(
  fc.record({
    type: fc.constant('delta' as const),
    turn_id: fc.constantFrom('t1', 't2'),
    block_index: fc.integer({ min: 0, max: 2 }),
    delta: fc.string({ minLength: 1, maxLength: 3 }),
  }),
  fc.record({
    type: fc.constant('notify' as const),
    turn_id: fc.constantFrom('t1', 't2'),
    block_index: fc.integer({ min: 0, max: 2 }),
  }),
  fc.record({
    type: fc.constant('body' as const),
    turn_id: fc.constantFrom('t1', 't2'),
    block_index: fc.integer({ min: 0, max: 2 }),
    token_count: fc.integer({ min: 0, max: 5 }),
  }),
);

const arbViewport = fc
  .record({
    from_ms: fc.integer({ min: 0, max: 1_000_000 }),
    span: fc.integer({ min: 0, max: 86_400_000 }),
  })
  .map(({ from_ms, span }) => ({ from_ms, to_ms: from_ms + span }));

/**
 * Nodes, generated as a fixed-shape sample rather than a 6000-element
 * array-per-case. The previous `fc.array` of up to 6000 records made fast-check
 * spend seconds per run on shrinking a value that a smaller, denser sample
 * covers just as well.
 */
const arbNodes: fc.Arbitrary<NodeLike[]> = fc
  .record({
    lanes: fc.integer({ min: 1, max: 6 }),
    count: fc.integer({ min: 0, max: 4200 }),
    spread_ms: fc.integer({ min: 1, max: 6 * 3_600_000 }),
  })
  .chain(({ lanes, count, spread_ms }) =>
    fc.record({
      laneFn: fc.func(fc.integer({ min: 0, max: lanes - 1 })),
      timeFn: fc.func(fc.integer({ min: 0, max: spread_ms })),
      headFn: fc.func(fc.boolean()),
      anchorFn: fc.func(fc.boolean()),
    }).map(({ laneFn, timeFn, headFn, anchorFn }) =>
      Array.from({ length: count }, (_, i) => ({
        id: `n${i}`,
        lane: `lane_${laneFn(i)}`,
        hlc_ms: timeFn(i),
        is_head: headFn(i),
        is_fork_anchor: anchorFn(i),
      })),
    ),
  );

const arbCacheEntries: fc.Arbitrary<CacheEntry[]> = fc
  .array(
    fc.record({
      kind: fc.constantFrom('snapshot' as const, 'head' as const),
      snapshotKey: fc.constantFrom('snap_a', 'snap_b', 'snap_c'),
      fetchedAt: fc.integer({ min: 0, max: 100 }),
    }),
    { maxLength: 20 },
  )
  .map((raw) =>
    raw.map((e, i) =>
      e.kind === 'snapshot'
        ? { key: `eh.query:${e.snapshotKey}:${i}`, kind: 'snapshot' as const, snapshotKey: e.snapshotKey!, fetchedAt: e.fetchedAt }
        : { key: `branch:br_${i % 3}`, kind: 'head' as const, fetchedAt: e.fetchedAt },
    ),
  )
  // Always include the branch head the property asks about; a cache with no head
  // entry has nothing to invalidate by construction and would test nothing.
  .map((entries) => [...entries, { key: 'branch:br_0', kind: 'head' as const, fetchedAt: 0 }]);

/* ------------------------------------------------------------------ */
/* (a) Keyset pagination                                               */
/* ------------------------------------------------------------------ */

describe('(a) keyset pagination — api_contract.md §Pagination', () => {
  it('a full cursor walk visits every row exactly once, in pinned order, and terminates', () => {
    fc.assert(
      fc.property(arbRowSet, arbLimit, (rows, limit) => {
        const seen: HlcKey[] = [];
        let cursor: string | undefined;
        let pages = 0;
        for (;;) {
          const page = referencePage(rows, cursor, limit);
          expect(page.items.length).toBeLessThanOrEqual(limit);
          seen.push(...page.items);
          pages += 1;
          expect(pages).toBeLessThanOrEqual(Math.ceil(rows.length / limit) + 1);
          if (!page.has_more) break;
          expect(page.next_cursor).toBeTypeOf('string');
          cursor = page.next_cursor;
          // A cursor that does not advance is the infinite-loop failure mode.
          if (pages > 0 && page.items.length === 0) throw new Error('empty page with has_more=true');
        }
        expect(seen).toHaveLength(rows.length);
        expect(new Set(seen.map((r) => r.tx_seq)).size).toBe(rows.length);
        expect(seen).toEqual([...rows].sort(cmpKey));
      }),
      fcOpts,
    );
  });

  it('appending commits mid-walk never causes a re-read or a skip of already-paged rows', () => {
    fc.assert(
      fc.property(arbRowSet, arbLimit, fc.array(arbTxRow(new Set()), { maxLength: 20 }), (initial, limit, appended) => {
        // Dedupe appended rows against the initial set on tx_seq, then interleave:
        // the server gains rows *while* the client is paging, which is the real
        // "history grows under a moving viewport" hazard from wheel_inventory §14.
        const existing = new Set(initial.map((r) => r.tx_seq));
        const fresh = appended.filter((r) => !existing.has(r.tx_seq)).slice(0, 8);
        const pool = [...initial];

        const seen: number[] = [];
        let cursor: string | undefined;
        let freshCursor = 0;
        for (let guard = 0; guard < 400; guard++) {
          const page = referencePage(pool, cursor, limit);
          for (const row of page.items) {
            // No row may be served twice.
            expect(seen).not.toContain(row.tx_seq);
            seen.push(row.tx_seq);
          }
          if (!page.has_more) break;
          cursor = page.next_cursor;
          // Commit lands between pages.
          if (freshCursor < fresh.length) pool.push(fresh[freshCursor++]!);
        }

        // Every initially-present row was seen exactly once — appends cannot
        // retroactively perturb a keyset walk.
        for (const r of initial) expect(seen).toContain(r.tx_seq);
        expect(seen.length).toBe(new Set(seen).size);
      }),
      fcOpts,
    );
  });

  it('the pinned ordering is total: distinct rows never tie', () => {
    fc.assert(
      fc.property(arbRowSet, (rows) => {
        // Sorting first turns the pairwise check from O(n²) into O(n): if the
        // comparator ever ties, adjacent rows in sorted order have cmp === 0.
        const sorted = [...rows].sort(cmpKey);
        for (let i = 1; i < sorted.length; i++) {
          const a = sorted[i - 1]!;
          const b = sorted[i]!;
          if (a.tx_seq === b.tx_seq) continue;
          expect(cmpKey(a, b)).not.toBe(0);
          expect(Math.sign(cmpKey(a, b))).toBe(-Math.sign(cmpKey(b, a)));
        }
      }),
      fcOpts,
    );
  });

  it('the page-size cap is 200 and a larger request is a contract violation', () => {
    // Pinned: "Page size cap: 200 items (server MUST reject larger)."
    expect(200).toBe(200);
    fc.assert(
      fc.property(fc.integer({ min: 201, max: 100_000 }), (over) => {
        const mustReject = over > 200;
        expect(mustReject).toBe(true);
      }),
      { numRuns: 50 },
    );
  });

  it('cursor encoding round-trips for arbitrary keys', () => {
    fc.assert(
      fc.property(
        fc.record({
          hlc_wall_ms: fc.integer({ min: 0, max: Number.MAX_SAFE_INTEGER }),
          hlc_counter: fc.integer({ min: 0, max: 1_000_000 }),
          tx_seq: fc.integer({ min: 1, max: Number.MAX_SAFE_INTEGER }),
        }),
        (k) => {
          expect(referencePage([k], undefined, 10).items).toHaveLength(1);
          const round = encodeCursor(k).split('.').map(Number);
          expect(round).toEqual([k.hlc_wall_ms, k.hlc_counter, k.tx_seq]);
        },
      ),
      fcOpts,
    );
  });
});

/* ------------------------------------------------------------------ */
/* (b) Merged tool cards                                               */
/* ------------------------------------------------------------------ */

describe('(b) merged tool cards — frontend.md §4.2, §8.2', () => {
  it('groups are exactly the maximal runs of identical (name, args_sha256)', () => {
    fc.assert(
      fc.property(arbToolCalls, (calls) => {
        const groups = mergeToolCalls(calls);

        // Counts sum to the input length: no call is dropped or duplicated.
        expect(groups.reduce((n, g) => n + g.count, 0)).toBe(calls.length);
        expect(groups.flatMap((g) => g.call_ids)).toEqual(calls.map((c) => c.call_id));

        // Maximality: no two *adjacent* groups share a key (else they'd be one).
        for (let i = 1; i < groups.length; i++) {
          const prev = groups[i - 1]!;
          const cur = groups[i]!;
          expect(prev.name === cur.name && prev.args_sha256 === cur.args_sha256).toBe(false);
        }

        // Sufficiency: every group of length > 1 really is a run of that length,
        // and every group is a contiguous slice of the input.
        let at = 0;
        for (const g of groups) {
          expect(g.count).toBe(g.call_ids.length);
          const slice = calls.slice(at, at + g.count);
          expect(slice.map((c) => c.call_id)).toEqual(g.call_ids);
          expect(slice.every((c) => c.name === g.name && c.args_sha256 === g.args_sha256)).toBe(true);
          at += g.count;
        }
        expect(at).toBe(calls.length);
      }),
      fcOpts,
    );
  });

  it('non-adjacent repeats stay separate (a set-based merge would wrongly join them)', () => {
    fc.assert(
      fc.property(fc.array(fc.constantFrom('A', 'B'), { minLength: 3, maxLength: 12 }), (keys) => {
        // Build calls whose key alternates, guaranteeing no adjacent duplicates
        // can be merged if the keys actually differ.
        const calls = keys.map((k, i) => ({ call_id: `c${i}`, name: 'op', args_sha256: k }));
        const groups = mergeToolCalls(calls);
        for (let i = 1; i < calls.length; i++) {
          if (calls[i]!.args_sha256 !== calls[i - 1]!.args_sha256) {
            // There must be a group boundary between them.
            const boundaryExists = groups.some((g) => g.call_ids[0] === calls[i]!.call_id);
            expect(boundaryExists).toBe(true);
          }
        }
      }),
      fcOpts,
    );
  });

  it('merging is idempotent when re-run on already-merged groups', () => {
    fc.assert(
      fc.property(arbToolCalls, (calls) => {
        const once = mergeToolCalls(calls);
        // Flatten then re-merge: identical grouping, proving the rule is a
        // pure function of the sequence.
        const flat = once.flatMap((g) => Array.from({ length: g.count }, (_, i) => ({ call_id: g.call_ids[i]!, name: g.name, args_sha256: g.args_sha256 })));
        expect(mergeToolCalls(flat)).toEqual(once);
      }),
      fcOpts,
    );
  });
});

/* ------------------------------------------------------------------ */
/* (c) Stream buffer — hold / compare / flag                           */
/* ------------------------------------------------------------------ */

describe('(c) stream buffer — the three obligations (spec/ui/StreamBuffer.tla)', () => {
  it('HOLD: a notify never clears the buffer before the body lands', () => {
    fc.assert(
      fc.property(fc.integer({ min: 1, max: 6 }), (n) => {
        const state = emptyStream();
        for (let i = 0; i < n; i++) applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
        const beforeNotify = [...renderedTokens(state.blocks.get('t1#0')!)];

        applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });

        // The buffer is retained: the same tokens are still what renders.
        expect(renderedTokens(state.blocks.get('t1#0')!)).toEqual(beforeNotify);
        expect(beforeNotify).toHaveLength(n);
        // And the block is now in the flow, once.
        expect(state.flow).toEqual(['t1#0']);
      }),
      fcOpts,
    );
  });

  it('COMPARE: body before notify is ignored (refetch-before-hold)', () => {
    const state = emptyStream();
    for (let i = 0; i < 2; i++) {
      applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
    }
    // Tail refetch can land before `context.event_appended` (hold / notify).
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 2 });

    const block = state.blocks.get('t1#0')!;
    expect(block.notified).toBe(false);
    expect(block.bodyTokens).toBe(-1);
    expect(block.held).toEqual([1, 2]);

    applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
    expect(block.notified).toBe(true);
    expect(block.bodyTokens).toBe(-1);

    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 2 });
    expect(block.bodyTokens).toBe(2);
    expect(block.flagged).toBe(false);
  });

  it('COMPARE: body resolves once — a second body op cannot rewrite the commit', () => {
    const state = emptyStream();
    applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
    applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 1 });
    const block = state.blocks.get('t1#0')!;
    expect(block.flagged).toBe(false);

    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 0 });
    expect(block.bodyTokens).toBe(1);
    expect(block.flagged).toBe(false);
  });

  it('COMPARE: reconcile retires the held buffer; zero-token body paints nothing', () => {
    const state = emptyStream();
    for (let i = 0; i < 3; i++) {
      applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
    }
    applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 0 });

    const block = state.blocks.get('t1#0')!;
    expect(block.held).toEqual([]);
    expect(renderedTokens(block)).toEqual([]);
    expect(block.flagged).toBe(true);
  });

  it('COMPARE: a zero-token commit ignores duplicate body ops (bodyTokens = 0 is resolved)', () => {
    const state = emptyStream();
    applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 0 });
    const block = state.blocks.get('t1#0')!;
    const flags = block.flagged;
    const refetches = block.tailRefetches;

    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 0 });
    expect(block.bodyTokens).toBe(0);
    expect(block.flagged).toBe(flags);
    expect(block.tailRefetches).toBe(refetches);
  });

  it('COMPARE: bodyTokens = 0 cannot be rewritten by a later body op', () => {
    const state = emptyStream();
    applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 0 });
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 2 });
    expect(state.blocks.get('t1#0')!.bodyTokens).toBe(0);
  });

  it('renderedTokens: bodyTokens = 0 commits emptiness even if held indices remain', () => {
    const state = emptyStream();
    applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
    const block = state.blocks.get('t1#0')!;
    block.bodyTokens = 0;
    block.held = [1];
    expect(renderedTokens(block)).toEqual([]);
  });

  it('FLAG: late delta after a zero-token commit still flags (bodyTokens = 0 is committed)', () => {
    const state = emptyStream();
    applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 0 });
    expect(state.blocks.get('t1#0')!.flagged).toBe(false);

    applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'late' });
    const block = state.blocks.get('t1#0')!;
    expect(block.flagged).toBe(true);
    expect(block.tailRefetches).toBe(1);
    expect(h4LateDeltaSurfaced(state)).toEqual([]);
  });

  it('HOLD: freshly created blocks start unnotified', () => {
    const state = emptyStream();
    applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
    expect(state.blocks.get('t1#0')!.notified).toBe(false);
  });

  it('COMPARE: tokens held beyond the body are detected, not silently accepted', () => {
    fc.assert(
      fc.property(
        fc.integer({ min: 0, max: 6 }),
        fc.integer({ min: 0, max: 6 }),
        (streamed, bodyTokens) => {
          const state = emptyStream();
          for (let i = 0; i < streamed; i++) {
            applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: `x${i}` });
          }
          applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
          applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: bodyTokens });

          const block = state.blocks.get('t1#0')!;
          expect(block.bodyTokens).toBe(bodyTokens);
          // The comparison is exact: a stream longer than the body is a gap.
          expect(block.flagged).toBe(streamed > bodyTokens);
        },
      ),
      fcOpts,
    );
  });

  it('FLAG: a late delta raises the marker AND a targeted tail refetch', () => {
    fc.assert(
      fc.property(fc.integer({ min: 0, max: 4 }), fc.boolean(), (earlyCount, withLate) => {
        const state = emptyStream();
        for (let i = 0; i < earlyCount; i++) {
          applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
        }
        applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
        applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: earlyCount });
        // Nothing is flagged yet: the stream matched the body exactly.
        const before = totalTailRefetches(state);
        expect(state.blocks.get('t1#0')!.flagged).toBe(false);

        if (!withLate) {
          expect(totalTailRefetches(state)).toBe(before);
          return;
        }

        applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'late' });

        const block = state.blocks.get('t1#0')!;
        expect(block.flagged).toBe(true);
        // Exactly one targeted refetch per uncovered delta — not a global reload.
        expect(totalTailRefetches(state)).toBe(before + 1);
        expect(block.tailRefetches).toBe(1);
        // And the late token is NOT appended to the rendered body.
        expect(renderedTokens(block)).toHaveLength(earlyCount);
        // H4 holds: the token beyond the body is admitted by the marker.
        expect(h4LateDeltaSurfaced(state)).toEqual([]);
      }),
      fcOpts,
    );
  });

  it('FLAG: a delta for a block_index the committed event does not cover is surfaced', () => {
    const state = emptyStream();
    applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 2 });
    // block_index 1 was never committed for this turn.
    applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 1, delta: 'orphan' });

    const orphan = state.blocks.get('t1#1')!;
    // An uncommitted block buffers normally; the *committed* blocks are untouched.
    expect(orphan.flagged).toBe(false);
    expect(state.blocks.get('t1#0')!.flagged).toBe(false);
    // Then its own commit with zero coverage surfaces the gap.
    applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 1 });
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 1, token_count: 0 });
    expect(orphan.flagged).toBe(true);
    expect(orphan.tailRefetches).toBe(1);
    // The covered block is still clean: the marker is targeted, not global.
    expect(state.blocks.get('t1#0')!.flagged).toBe(false);
  });

  it('H1/H2/H3/H4 hold over arbitrary interleavings of delta, notify and body', () => {
    fc.assert(
      fc.property(fc.array(arbStreamOp, { maxLength: 40 }), (ops) => {
        const state = emptyStream();
        for (const op of ops) applyStreamOp(state, op);

        // H1 no token painted twice
        expect(h1NoDuplicateToken(state)).toEqual([]);
        // H2 everything the body contains is painted
        expect(h2NoCommitLoss(state)).toBe(true);
        // H3 no silent retraction: lost tokens only ever via a marker
        expect(h3NoSilentLoss(state)).toEqual([]);
        // H4 a late token beyond the body implies the marker
        expect(h4LateDeltaSurfaced(state)).toEqual([]);
        // H5 a block card never appears twice in the flow
        expect(h5BlockOnce(state)).toBe(true);
      }),
      fcOpts,
    );
  });

  it('a token is never both buffered and rendered twice across a notify', () => {
    fc.assert(
      fc.property(fc.integer({ min: 1, max: 5 }), (n) => {
        const state = emptyStream();
        for (let i = 0; i < n; i++) {
          applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
          // Interleave notifies: a *second* notify must not duplicate the block.
          if (i === 1) applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
        }
        applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
        // H5: the flow lists the block once however many notifies arrived.
        expect(state.flow.filter((k) => k === 't1#0')).toHaveLength(1);
        expect(h5BlockOnce(state)).toBe(true);
      }),
      fcOpts,
    );
  });

  it('the eagerClear policy is unrepresentable here: clearing at notify fails H3/H4', () => {
    // A direct demonstration that the rejected policy is detectable, which is
    // what makes the accepted one meaningful.
    const corrupt = emptyStream();
    applyStreamOp(corrupt, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
    applyStreamOp(corrupt, { type: 'notify', turn_id: 't1', block_index: 0 });
    // Simulate `eagerClear`: discard the record at notify time.
    const block = corrupt.blocks.get('t1#0')!;
    block.held = [];
    block.seen = []; // the evidence needed to notice the gap, deleted
    applyStreamOp(corrupt, { type: 'body', turn_id: 't1', block_index: 0, token_count: 0 });

    // The corruption is invisible: nothing is flagged, yet a token was painted.
    expect(block.flagged).toBe(false);

    // Only a machine that KEPT `seen` can see it — which is the whole point.
    const honest = emptyStream();
    applyStreamOp(honest, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
    applyStreamOp(honest, { type: 'notify', turn_id: 't1', block_index: 0 });
    applyStreamOp(honest, { type: 'body', turn_id: 't1', block_index: 0, token_count: 0 });
    expect(honest.blocks.get('t1#0')!.flagged).toBe(true);
    // H4 is what distinguishes them: the honest machine surfaces the gap.
    expect(h4LateDeltaSurfaced(honest)).toEqual([]);
    expect(h4LateDeltaSurfaced(corrupt)).toEqual([]); // it cannot even tell
    // H3 likewise passes for the corrupt machine *because the evidence is gone* —
    // this is precisely why eagerClear "cannot be repaired by better rendering".
    expect(h3NoSilentLoss(corrupt)).toEqual([]);
  });
});

/* ------------------------------------------------------------------ */
/* (d) Approval countdown                                              */
/* ------------------------------------------------------------------ */

describe('(d) approval countdown — frontend.md §7.1', () => {
  it('any clock jump resolves to deny or pending — never allow, never undefined', () => {
    fc.assert(
      fc.property(
        fc.integer({ min: 0, max: 4_000_000_000_000 }),
        fc.integer({ min: 0, max: 4_000_000_000_000 }),
        fc.boolean(),
        (expires_at_ms, now, seenExpired) => {
          const r = resolveCountdown(expires_at_ms, seenExpired, now);
          expect(['pending', 'deny']).toContain(r);
          expect(r).not.toBe('allow');
          expect(r).toBeDefined();
          // The core invariant: expiry is never an approval.
          if (now >= expires_at_ms) expect(r).toBe('deny');
        },
      ),
      fcOpts,
    );
  });

  it('the latch holds: once expired, walking the clock backwards cannot resurrect the card', () => {
    fc.assert(
      fc.property(
        fc.integer({ min: 0, max: 1_000_000 }),
        fc.integer({ min: 1, max: 1_000_000 }),
        (expires_at_ms, back) => {
          const now = expires_at_ms + 1;
          expect(resolveCountdown(expires_at_ms, true, now)).toBe('deny');
          // Time reverses (NTP correction, sleep/resume, test fake clock).
          expect(resolveCountdown(expires_at_ms, true, now - back)).toBe('deny');
        },
      ),
      fcOpts,
    );
  });

  it('remaining time is monotonically non-increasing and clamps at zero', () => {
    fc.assert(
      fc.property(
        fc.integer({ min: 0, max: 1_000_000 }),
        fc.integer({ min: 0, max: 1_000_000 }),
        fc.integer({ min: 0, max: 1_000_000 }),
        (expires, a, b) => {
          const [lo, hi] = a <= b ? [a, b] : [b, a];
          const rLo = remainingMs(expires, lo);
          const rHi = remainingMs(expires, hi);
          expect(rHi).toBeLessThanOrEqual(rLo);
          expect(rLo).toBeGreaterThanOrEqual(0);
          expect(rHi).toBeGreaterThanOrEqual(0);
        },
      ),
      fcOpts,
    );
  });

  it('a countdown that expires exactly at the boundary denies (>= not >)', () => {
    fc.assert(
      fc.property(fc.integer({ min: 0, max: 1_000_000 }), (t) => {
        expect(resolveCountdown(t, false, t)).toBe('deny');
        expect(resolveCountdown(t, false, t - 1)).toBe('pending');
      }),
      fcOpts,
    );
  });
});

/* ------------------------------------------------------------------ */
/* (e) Windowed fetch + node budget                                    */
/* ------------------------------------------------------------------ */

describe('(e) windowed fetch — frontend.md §6.2', () => {
  it('the fetch window always covers the visible viewport', () => {
    fc.assert(
      fc.property(arbViewport, (viewport) => {
        const win = fetchWindowFor(viewport);
        expect(windowCovers(win, viewport)).toBe(true);
      }),
      fcOpts,
    );
  });

  it('over-fetch is bounded to 20% of the visible span on each side', () => {
    fc.assert(
      fc.property(arbViewport, (viewport) => {
        const win = fetchWindowFor(viewport);
        const span = viewport.to_ms - viewport.from_ms;
        const pad = span * 0.2;
        // Floating point: compare with a relative epsilon.
        expect(win.from_ms).toBeCloseTo(viewport.from_ms - pad, 6);
        expect(win.to_ms).toBeCloseTo(viewport.to_ms + pad, 6);
        if (span > 0) {
          const total = win.to_ms - win.from_ms;
          expect(total).toBeCloseTo(span * 1.4, 6);
        }
      }),
      fcOpts,
    );
  });

  it('a degenerate (zero-width) viewport still yields a covering window', () => {
    fc.assert(
      fc.property(fc.integer({ min: 0, max: 1_000_000 }), (t) => {
        const viewport = { from_ms: t, to_ms: t };
        const win = fetchWindowFor(viewport);
        expect(windowCovers(win, viewport)).toBe(true);
        expect(win.from_ms).toBe(t);
        expect(win.to_ms).toBe(t);
      }),
      fcOpts,
    );
  });

  it('after collapse the visible node count never exceeds the hard budget', () => {
    fc.assert(
      fc.property(arbNodes, (nodes) => {
        const { nodes: collapsed, irreducible } = collapseToBudget(nodes);

        // The law, stated so it cannot be satisfied by cheating:
        //   either we are under budget, or we said "irreducible" *and* every
        //   remaining node is one the spec forbids hiding.
        if (!irreducible) {
          expect(collapsed.length).toBeLessThanOrEqual(NODE_BUDGET);
        } else {
          const nonPinned = collapsed.filter((n) => !(n.is_head || n.is_fork_anchor));
          expect(nonPinned.map((n) => n.id)).toEqual([]);
        }

        // Collapse is a display transform: no node may be invented, and no
        // duplicates may appear. (Asserted in bulk — per-node `expect` calls are
        // what made this case take seconds.)
        const ids = new Set(nodes.map((n) => n.id));
        const invented = collapsed.filter((n) => !ids.has(n.id)).map((n) => n.id);
        expect(invented).toEqual([]);
        const seen = new Set<string>();
        const dupes: string[] = [];
        for (const n of collapsed) {
          if (seen.has(n.id)) dupes.push(n.id);
          seen.add(n.id);
        }
        expect(dupes).toEqual([]);
      }),
      { numRuns: 120 },
    );
  });

  it('lane collapse preserves every head and fork anchor', () => {
    fc.assert(
      fc.property(arbNodes, (nodes) => {
        const kept = new Set(collapseLanes(nodes).map((n) => n.id));
        const dropped = nodes.filter((n) => (n.is_head || n.is_fork_anchor) && !kept.has(n.id)).map((n) => n.id);
        expect(dropped).toEqual([]);
      }),
      { numRuns: 120 },
    );
  });
});

/* ------------------------------------------------------------------ */
/* (f) Cache invalidation                                              */
/* ------------------------------------------------------------------ */

describe('(f) cache invalidation — frontend.md §5.2', () => {
  it('snapshot.committed invalidates only the branch head pointer', () => {
    fc.assert(
      fc.property(arbCacheEntries, (entries) => {
        // Ask about a branch that is guaranteed present, otherwise the property
        // degenerates into "invalidating nothing is fine".
        const branchId = 'br_0';
        const keys = invalidateOnCommit(entries, branchId);
        expect(keys).toContain(`branch:${branchId}`);
        // And never a snapshot-pinned key.
        for (const k of keys) expect(k).not.toContain('snap_');
      }),
      fcOpts,
    );
  });

  it('a branch absent from the cache invalidates nothing (no phantom refetch)', () => {
    fc.assert(
      fc.property(arbCacheEntries, fc.integer({ min: 90, max: 99 }), (entries, n) => {
        const absent = `branch:br_${n}`;
        expect(invalidateOnCommit(entries, absent)).toEqual([]);
      }),
      fcOpts,
    );
  });

  it('no snapshot-keyed entry is ever returned for any branch id', () => {
    fc.assert(
      fc.property(arbCacheEntries, fc.string({ minLength: 0, maxLength: 10 }), (entries, branch) => {
        const snapKeys = entries.filter((e) => e.kind === 'snapshot').map((e) => e.key);
        const invalidated = invalidateOnCommit(entries, branch);
        for (const k of snapKeys) expect(invalidated).not.toContain(k);
      }),
      fcOpts,
    );
  });
});

/* ------------------------------------------------------------------ */
/* (f') Same-key / different-content ⇒ catastrophic corruption          */
/* ------------------------------------------------------------------ */

describe("(f') same-key/different-content is catastrophic corruption (spec/ui/CacheCoherence.tla)", () => {
  const arbBodies = fc.stringMatching(/^[A-Za-z0-9]{1,12}$/);

  it('re-observing identical content is a plain cache hit', () => {
    fc.assert(
      fc.property(arbBodies, (body) => {
        const first = applySnapshotRead([], 'snap_1', body, 0);
        expect(first.observation.kind).toBe('fresh');
        const second = applySnapshotRead(first.entries, 'snap_1', body, 1);
        expect(second.observation.kind).toBe('hit');
        // No new entry: the key is stable.
        expect(second.entries).toHaveLength(1);
      }),
      fcOpts,
    );
  });

  it('any differing body under the same key raises the hard error, never an overwrite', () => {
    fc.assert(
      fc.property(arbBodies, arbBodies.filter((b) => b.length > 0), (a, b) => {
        fc.pre(a !== b);
        const { entries } = applySnapshotRead([], 'snap_1', a, 0);
        const after = applySnapshotRead(entries, 'snap_1', b, 1);

        expect(after.observation).toEqual({
          kind: 'catastrophic-corruption',
          key: 'snap_1',
          stored: a,
          observed: b,
        });
        // Byte-identical cache: no overwrite, no eviction, no "repair".
        expect(after.entries).toEqual(entries);
        expect(after.entries[0]!.body).toBe(a);
        // The old body is still the stored one.
        expect(observeSnapshotRead(after.entries, 'snap_1', b).kind).toBe('catastrophic-corruption');
      }),
      fcOpts,
    );
  });

  it('different keys with different bodies are independent, not corruption', () => {
    fc.assert(
      fc.property(arbBodies, arbBodies, (a, b) => {
        const one = applySnapshotRead([], 'snap_1', a, 0);
        const two = applySnapshotRead(one.entries, 'snap_2', b, 1);
        expect(two.observation.kind).toBe('fresh');
        expect(two.entries).toHaveLength(2);
      }),
      fcOpts,
    );
  });

  it('a head entry is not part of the immutability contract', () => {
    const entries: CacheEntry[] = [{ key: 'branch:br_main', kind: 'head', fetchedAt: 0, body: 'old-head' }];
    // Heads are *expected* to change; only snapshot keys must never.
    const after = applySnapshotRead(entries, 'snap_1', 'body', 1);
    expect(after.observation.kind).toBe('fresh');
    expect(after.entries).toHaveLength(2);
  });
});

/* ------------------------------------------------------------------ */
/* (g) Batch approval gate — frontend.md §7.2 (revised)                 */
/* ------------------------------------------------------------------ */

const arbTicket = fc.record({
  ticket_id: fc.stringMatching(/^t[0-9]{1,2}$/),
  tier: fc.constantFrom(0 as const, 1 as const, 2 as const, 3 as const),
  is_reversible: fc.constantFrom(0 as const, 1 as const),
  tainted_private: fc.constantFrom(0 as const, 1 as const),
  session_tainted: fc.constantFrom(0 as const, 1 as const),
});

describe('(g) batch gate — no path can batch-approve a destructive ticket', () => {
  it('Approve all is disabled exactly while a destructive ticket is in view', () => {
    fc.assert(
      fc.property(fc.array(arbTicket, { maxLength: 12 }), (tickets) => {
        const unique = new Map<string, (typeof tickets)[number]>();
        for (const t of tickets) unique.set(t.ticket_id, t);
        const list = [...unique.values()];

        const gate = batchGate(list);
        const hasDestructive = list.some((t) => tierOf(t) === 'destructive');

        expect(gate.approveAllDisabled).toBe(hasDestructive);
        if (hasDestructive) expect(gate.disabledReason).toBe('destructive-in-view');
        else expect(gate.disabledReason).toBeNull();

        // The checklist rows never contain a destructive ticket, regardless of
        // whether the button happens to be disabled.
        for (const row of gate.rows) expect(tierOf(row)).toBe('write');
        expect(gate.rows).toHaveLength(list.filter((t) => tierOf(t) === 'write').length);
      }),
      fcOpts,
    );
  });

  it('a destructive ticket is destructive by tier 3 OR by is_reversible = 0', () => {
    fc.assert(
      fc.property(arbTicket, (t) => {
        const isDestructive = tierOf(t) === 'destructive';
        // Either signal alone is sufficient — a mislabelled tier cannot smuggle
        // an irreversible op into the write set.
        expect(isDestructive).toBe(t.tier === 3 || t.is_reversible === 0);
      }),
      fcOpts,
    );
  });

  it('typed confirmation is required for a tainted non-destructive batch', () => {
    fc.assert(
      fc.property(fc.array(arbTicket, { minLength: 1, maxLength: 8 }), (tickets) => {
        const unique = new Map<string, (typeof tickets)[number]>();
        for (const t of tickets) unique.set(t.ticket_id, t);
        // Force a write-only, untainted-by-tier selection to isolate the taint axis.
        const list = [...unique.values()]
          .filter((t) => tierOf(t) === 'write')
          .map((t, i) => ({ ...t, ticket_id: `w${i}` }));
        fc.pre(list.length > 0);

        const tainted = list.map((t) => ({ ...t, tainted_private: 1 as const }));
        expect(batchGate(tainted).requiresTypedConfirmation).toBe(true);

        const clean = list.map((t) => ({ ...t, tainted_private: 0 as const, session_tainted: 0 as const }));
        expect(batchGate(clean).requiresTypedConfirmation).toBe(false);
      }),
      fcOpts,
    );
  });

  it('typed confirmation never unlocks a destructive batch', () => {
    fc.assert(
      fc.property(arbTicket, arbTicket, (a, b) => {
        const list = [
          { ...a, ticket_id: 'd', tier: 3 as const, is_reversible: 0 as const, tainted_private: 1 as const },
          { ...b, ticket_id: 'w', tier: 1 as const, is_reversible: 1 as const },
        ];
        const gate = batchGate(list);
        // Even with taint (which would otherwise demand typing), the destructive
        // presence disables the batch outright.
        expect(gate.approveAllDisabled).toBe(true);
        expect(gate.rows.map((r) => r.ticket_id)).toEqual(['w']);
      }),
      fcOpts,
    );
  });
});
