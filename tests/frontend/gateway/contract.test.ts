/**
 * A. Gateway contract — `frontend.md` §2 / §5 + `api_contract.md` (pinned).
 *
 * These tests treat `api_contract.md` as law. Where the app disagrees with it,
 * the test is correct and the app has a bug (recorded in PLAN.md §App Bugs).
 */
import { describe, expect, it } from 'vitest';
import fc from 'fast-check';
import { createHarness, makeTicket, makeTx, resetFixtureCounters, PAGE_LIMIT_MAX } from '../test-utils/mockGateway';

describe('§Pagination — page-size cap', () => {
  it('never serves more than 200 items, however large the request', async () => {
    resetFixtureCounters();
    const rows = Array.from({ length: 450 }, () => makeTx());
    const harness = createHarness({ seed: { tx: rows } });

    // A conforming server either rejects >200 or clamps. Both are acceptable;
    // silently returning 450 is not.
    let over: unknown;
    try {
      over = await harness.client['eh.query']({ wp_id: 'wp_test', limit: 500 });
    } catch (e) {
      over = e;
    }

    if (over instanceof Error) {
      expect(String((over as { code?: string }).code)).toBeDefined();
    } else {
      expect((over as { items: unknown[] }).items.length).toBeLessThanOrEqual(PAGE_LIMIT_MAX);
    }
  });

  it('a walk over a 450-row history never skips or duplicates', async () => {
    resetFixtureCounters();
    const rows = Array.from({ length: 450 }, () => makeTx());
    const harness = createHarness({ seed: { tx: rows } });

    const seen: number[] = [];
    let cursor: string | undefined;
    for (;;) {
      const page = await harness.client['eh.query']({ wp_id: 'wp_test', limit: PAGE_LIMIT_MAX, ...(cursor ? { cursor } : {}) });
      seen.push(...page.items.map((r) => r.tx_seq));
      if (!page.has_more) break;
      cursor = page.next_cursor;
    }
    expect(seen).toHaveLength(450);
    expect(new Set(seen).size).toBe(450);
  });

  it('keyset pagination is stable under interleaved appends (property)', async () => {
    await fc.assert(
      fc.asyncProperty(
        fc.array(
          fc.record({
            w: fc.integer({ min: 0, max: 12 }),
            c: fc.integer({ min: 0, max: 1 }),
            s: fc.integer({ min: 1, max: 300 }),
          }),
          { maxLength: 180 },
        ),
        fc.integer({ min: 1, max: 60 }),
        async (raw, limit) => {
          // tx_seq is a PRIMARY KEY, so it must be unique across the world.
          const bySeq = new Map<number, { w: number; c: number; s: number }>();
          for (const r of raw) bySeq.set(r.s, r);
          const initial = [...bySeq.values()].map((r) => makeTx({ tx_seq: r.s, hlc_wall_ms: r.w, hlc_counter: r.c }));
          const harness = createHarness({ seed: { tx: [...initial] } });

          // Appends land *during* the walk — the real skip/duplicate hazard.
          const appended = Array.from({ length: 12 }, (_, i) =>
            makeTx({ tx_seq: 5000 + i, hlc_wall_ms: 50 + i, hlc_counter: 0 }),
          );

          const seen: number[] = [];
          let cursor: string | undefined;
          let appendsLeft = appended.length;
          for (let guard = 0; guard < 300; guard++) {
            const page = await harness.client['eh.query']({ wp_id: 'wp_test', limit, ...(cursor ? { cursor } : {}) });
            for (const r of page.items) {
              expect(seen).not.toContain(r.tx_seq);
              seen.push(r.tx_seq);
            }
            if (!page.has_more) break;
            cursor = page.next_cursor;
            if (appendsLeft > 0) {
              const next = appended[appended.length - appendsLeft]!;
              appendsLeft -= 1;
              harness.world.tx.push(next);
            }
          }
          // Every row that existed before the walk started is observed exactly once.
          for (const r of initial) expect(seen).toContain(r.tx_seq);
        },
      ),
      { numRuns: 40 },
    );
  });
});

describe('§2 notifications carry ids + HLC only', () => {
  it('refuses to emit a payload-bearing id-only event', () => {
    const harness = createHarness();
    expect(() =>
      // @ts-expect-error -- deliberately malformed to prove the guard exists
      harness.emit({ type: 'session.changed', session_id: 's1', events: [{ seq: 1, role: 'user' }] }),
    ).toThrow(/payload/);
  });

  it('stream.delta is the sole exception and carries its delta', () => {
    const harness = createHarness();
    const got: string[] = [];
    harness.client.subscribe('*', (n) => {
      if (n.type === 'stream.delta') got.push(n.delta);
    });
    harness.emit({ type: 'stream.delta', context_id: 'c1', turn_id: 't1', block_index: 0, delta: 'tok' });
    expect(got).toEqual(['tok']);
  });

  it('reconnect replays from last_seen and never replays stream.delta', () => {
    const harness = createHarness();
    const seen: string[] = [];
    harness.client.subscribe('*', (n) => seen.push(n.type));

    harness.emit({ type: 'snapshot.committed', branch_id: 'br_main', new_snap_id: 's1', tx_seq: 1, hlc: { wall_ms: 1, counter: 0 } });
    // One delta is delivered *before* the drop, so it exists exactly once.
    harness.emit({ type: 'stream.delta', context_id: 'c1', turn_id: 't1', block_index: 0, delta: 'live' });
    expect(seen.filter((t) => t === 'stream.delta')).toHaveLength(1);

    harness.drop();
    harness.emit({ type: 'context.event_appended', context_id: 'c1', seq: 7 });
    // A delta produced while disconnected is not queued for replay at all: it is
    // ephemeral by contract (§2), and the gap surfaces via the append event.
    harness.emit({ type: 'stream.delta', context_id: 'c1', turn_id: 't1', block_index: 0, delta: 'lost' });

    const replayed = harness.reconnect();
    expect(replayed.map((n) => n.type)).toEqual(['context.event_appended']);
    expect(harness.lastSeen().seq).toBe(7);
    // Exactly the one pre-drop delta was ever delivered; the replayed set carries
    // no payload-bearing event.
    expect(seen.filter((t) => t === 'stream.delta')).toHaveLength(1);
    expect(replayed.some((n) => n.type === 'stream.delta')).toBe(false);
  });
});

describe('§3 error envelope', () => {
  it('ErrSeqBlocked carries blocking_status=UNKNOWN_INTERRUPTED in data.detail', async () => {
    const harness = createHarness({
      failWith: [
        {
          method: 'context.read',
          err: 'ErrSeqBlocked',
          detail: { context_id: 'c1', expected_seq: 17, blocking_status: 'UNKNOWN_INTERRUPTED' },
        },
      ],
    });
    const err = await harness.client['context.read']({ context_id: 'c1' }).catch((e) => e);
    const env = err.toEnvelope(7);
    expect(env.error.code).toBe(-32000);
    expect(env.error.data.err).toBe('ErrSeqBlocked');
    expect(env.error.data.detail).toMatchObject({
      blocking_status: 'UNKNOWN_INTERRUPTED',
      expected_seq: 17,
    });
  });

  it('ErrTicketExpired is the wire signal for expiry-resolves-to-deny', async () => {
    const harness = createHarness({
      seed: { tickets: [makeTicket({ ticket_id: 't_old', expires_at_ms: Date.now() - 1 })] },
    });
    const err = await harness.client['approval.decide']({ ticket_id: 't_old', decision: 'allow_once' }).catch((e) => e);
    const env = err.toEnvelope();
    expect(env.error.data.err).toBe('ErrTicketExpired');
    // The envelope shape is pinned: code is always -32000, the machine contract is data.err.
    expect(env.error.code).toBe(-32000);
  });

  it('an unknown ticket is ErrTicketConsumed, never a silent allow', async () => {
    const harness = createHarness({ seed: { tickets: [] } });
    const err = await harness.client['approval.decide']({ ticket_id: 'nope', decision: 'allow_once' }).catch((e) => e);
    expect(err.toEnvelope().error.data.err).toBe('ErrTicketConsumed');
  });
});

describe('pinned field names', () => {
  it('TxLogRow exposes changed_path_count and invocation_ids as an array', async () => {
    resetFixtureCounters();
    const harness = createHarness({ seed: { tx: [makeTx({ changed_path_count: 3 })] } });
    const page = await harness.client['eh.query']({ wp_id: 'wp_test' });
    const row = page.items[0]!;
    expect(row.changed_path_count).toBe(3);
    expect(Array.isArray(row.invocation_ids)).toBe(true);
    // The unpinned alias must not leak onto the wire type.
    expect(row).not.toHaveProperty('path_count');
    expect(row).not.toHaveProperty('summary');
  });

  it('Ticket exposes tier as 0|1|2|3, args_human, expires_at_ms', async () => {
    const harness = createHarness({
      seed: { tickets: [{ ticket_id: 't', session_id: 's', op: 'fs_sed', args_human: 'fs_sed a', args_sha256: 'x', tier: 2, is_reversible: 1, tainted_private: 0, wp_scopes: [], expires_at_ms: 1 }] },
    });
    const page = await harness.client['approval.list']();
    const t = page.items[0]!;
    expect(t.tier).toBe(2);
    expect(typeof t.args_human).toBe('string');
    expect(typeof t.expires_at_ms).toBe('number');
    expect(t).not.toHaveProperty('isReversible');
  });
});
