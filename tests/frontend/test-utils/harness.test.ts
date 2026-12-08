/**
 * Harness self-test.
 *
 * The property and behavior suites are only as trustworthy as the mock they run
 * against, so the mock gets its own tests. These import nothing from the app,
 * which makes them runnable before integration and reusable as a regression gate
 * afterwards.
 */
import { describe, expect, it } from 'vitest';
import fc from 'fast-check';
import {
  PAGE_LIMIT_MAX,
  RpcCallError,
  compareTxKey,
  createHarness,
  decodeTxCursor,
  encodeTxCursor,
  makeSession,
  makeTicket,
  makeTx,
  resetFixtureCounters,
} from './mockGateway';

describe('harness / keyset pagination', () => {
  it('orders by (hlc_wall_ms, hlc_counter, tx_seq) and round-trips cursors', () => {
    resetFixtureCounters();
    const rows = [
      makeTx({ hlc_wall_ms: 10, hlc_counter: 0, tx_seq: 1 }),
      makeTx({ hlc_wall_ms: 9, hlc_counter: 5, tx_seq: 2 }),
      makeTx({ hlc_wall_ms: 10, hlc_counter: 0, tx_seq: 3 }),
      makeTx({ hlc_wall_ms: 10, hlc_counter: 1, tx_seq: 4 }),
    ];
    expect([...rows].sort(compareTxKey).map((r) => r.tx_seq)).toEqual([2, 1, 3, 4]);

    for (const r of rows) {
      expect(decodeTxCursor(encodeTxCursor(r))).toEqual([r.hlc_wall_ms, r.hlc_counter, r.tx_seq]);
    }
  });

  it('rejects a limit above the pinned 200 cap instead of silently clamping', async () => {
    const h = createHarness();
    const err = await h.client['eh.query']({ wp_id: 'wp_test', limit: PAGE_LIMIT_MAX + 1 }).catch((e) => e);
    expect(err).toBeInstanceOf(RpcCallError);
    expect(err.code).toBe('ErrPathRejected');
    // The rejected call is still recorded, with ok=false.
    expect(h.calls.at(-1)).toMatchObject({ method: 'eh.query', ok: false });
  });

  it('paginates a 500-row history without loss across a cursor walk', async () => {
    resetFixtureCounters();
    const h = createHarness({ seed: { tx: Array.from({ length: 500 }, () => makeTx()) } });

    const seen: number[] = [];
    let cursor: string | undefined;
    for (let guard = 0; guard < 50; guard++) {
      const page = await h.client['eh.query']({ wp_id: 'wp_test', limit: 200, ...(cursor ? { cursor } : {}) });
      seen.push(...page.items.map((r) => r.tx_seq));
      if (!page.has_more) break;
      cursor = page.next_cursor;
    }
    expect(seen).toHaveLength(500);
    expect(new Set(seen).size).toBe(500);
    expect(seen).toEqual([...seen].sort((a, b) => a - b));
  });

  it('omits next_cursor on the final page and reports has_more=false', async () => {
    resetFixtureCounters();
    const h = createHarness({ seed: { tx: [makeTx(), makeTx()] } });
    const page = await h.client['eh.query']({ wp_id: 'wp_test', limit: 10 });
    expect(page).toMatchObject({ has_more: false });
    expect(page.next_cursor).toBeUndefined();
    expect(page.items).toHaveLength(2);
  });

  it('rows sharing an HLC tick are never skipped by the cursor', async () => {
    resetFixtureCounters();
    // Three rows on the identical (wall, counter): only tx_seq distinguishes them.
    const rows = [
      makeTx({ hlc_wall_ms: 7, hlc_counter: 0, tx_seq: 1 }),
      makeTx({ hlc_wall_ms: 7, hlc_counter: 0, tx_seq: 2 }),
      makeTx({ hlc_wall_ms: 7, hlc_counter: 0, tx_seq: 3 }),
    ];
    const h = createHarness({ seed: { tx: rows } });

    const first = await h.client['eh.query']({ wp_id: 'wp_test', limit: 1 });
    expect(first.items.map((r) => r.tx_seq)).toEqual([1]);
    const second = await h.client['eh.query']({ wp_id: 'wp_test', limit: 1, cursor: first.next_cursor! });
    expect(second.items.map((r) => r.tx_seq)).toEqual([2]);
    const third = await h.client['eh.query']({ wp_id: 'wp_test', limit: 1, cursor: second.next_cursor! });
    expect(third.items.map((r) => r.tx_seq)).toEqual([3]);
  });
});

describe('harness / notification discipline', () => {
  it('refuses to deliver a payload-bearing id-only event (api_contract §2)', () => {
    const h = createHarness();
    expect(() =>
      h.emit(
        // @ts-expect-error -- deliberately violating the contract to prove the guard fires
        { type: 'context.event_appended', context_id: 'ctx_01', seq: 4, content: 'leaked assistant prose' },
      ),
    ).toThrow(/payload field/);
  });

  it('allows stream.delta to carry a delta', () => {
    const h = createHarness();
    const got: string[] = [];
    h.client.subscribe('*', (n) => {
      if (n.type === 'stream.delta') got.push(n.delta);
    });
    h.emit({ type: 'stream.delta', context_id: 'ctx_01', turn_id: 't1', block_index: 0, delta: 'hel' });
    expect(got).toEqual(['hel']);
  });

  it('reconnect replays ids-only events and never stream.delta', () => {
    const h = createHarness();
    const seen: string[] = [];
    h.client.subscribe('*', (n) => seen.push(n.type));

    h.emit({ type: 'snapshot.committed', branch_id: 'br_main', new_snap_id: 'snap_9', tx_seq: 9, hlc: { wall_ms: 5, counter: 0 } });
    h.emit({ type: 'stream.delta', context_id: 'ctx_01', turn_id: 't1', block_index: 0, delta: 'x' });
    expect(h.lastSeen()).toMatchObject({ hlc: { wall_ms: 5, counter: 0 } });

    h.drop();
    h.emit({ type: 'context.event_appended', context_id: 'ctx_01', seq: 9 });
    // While disconnected the client's cursor is frozen.
    expect(h.lastSeen().seq).toBeUndefined();

    const replayed = h.reconnect();
    expect(replayed.map((n) => n.type)).toEqual(['context.event_appended']);
    expect(h.lastSeen().seq).toBe(9);
    expect(seen.filter((t) => t === 'stream.delta')).toHaveLength(1);
  });

  it('records every call in order so fetch patterns are assertable', async () => {
    const h = createHarness();
    await h.client['branch.list']({ wp_id: 'wp_test' });
    await h.client['eh.query']({ wp_id: 'wp_test', limit: 5 });
    await h.client['branch.head']({ branch_id: 'br_main' });
    expect(h.methods()).toEqual(['branch.list', 'eh.query', 'branch.head']);
    expect(h.calls.map((c) => c.n)).toEqual([0, 1, 2]);
  });
});

describe('harness / approval semantics', () => {
  it('expired tickets reject every decision with ErrTicketExpired — expiry already resolved to deny', async () => {
    const h = createHarness({ seed: { tickets: [makeTicket({ tier: 1, expires_at_ms: Date.now() - 1 })] } });
    const id = h.world.tickets[0]!.ticket_id;

    // Allow is the dangerous direction, but deny is equally refused: the ticket is
    // no longer pending, so there is nothing left to decide. This is why the card
    // disables both buttons on expiry rather than sending a redundant deny.
    for (const decision of ['allow_once', 'allow_for_turn', 'deny'] as const) {
      const err = await h.client['approval.decide']({ ticket_id: id, decision }).catch((e) => e);
      expect(err.code).toBe('ErrTicketExpired');
      expect(err.toEnvelope().error.data.err).toBe('ErrTicketExpired');
    }
    // And the ticket is still listed as pending server-side: expiry is the
    // gateway's clock, not the client's, so the client cannot delete it.
    expect(h.world.tickets).toHaveLength(1);
  });

  it('a live ticket denies normally and leaves the pending set', async () => {
    const h = createHarness({ seed: { tickets: [makeTicket({ tier: 1, expires_at_ms: Date.now() + 60_000 })] } });
    const id = h.world.tickets[0]!.ticket_id;
    await expect(h.client['approval.decide']({ ticket_id: id, decision: 'deny' })).resolves.toEqual({
      ticket_id: id,
      status: 'denied',
    });
    expect(h.world.tickets).toHaveLength(0);
  });

  it('tier-3 requires the typed op name and rejects a bare allow', async () => {
    const h = createHarness({
      seed: { tickets: [makeTicket({ ticket_id: 'tkt_destr', tier: 3, is_reversible: 0, op: 'fs_rm_r' })] },
    });
    await expect(h.client['approval.decide']({ ticket_id: 'tkt_destr', decision: 'allow_once' })).rejects.toMatchObject({
      code: 'ErrConfirmationMismatch',
    });
    await expect(
      h.client['approval.decide']({ ticket_id: 'tkt_destr', decision: 'allow_once', typed_confirmation: 'fs_rm_r' }),
    ).resolves.toEqual({ ticket_id: 'tkt_destr', status: 'approved' });
  });

  it('egress widening needs the endpoint name, not the op', async () => {
    const h = createHarness({
      seed: {
        tickets: [
          makeTicket({
            ticket_id: 'tkt_egress01',
            tier: 3,
            is_reversible: 0,
            op: 'pkg_registry',
            egress: {
              hosts: ['proxy.golang.org'],
              access_mode: 'mutating',
              typed_token: 'proxy.golang.org',
              invariant: 'Tainted session may not egress to public_only endpoint',
            },
          }),
        ],
      },
    });
    await expect(
      h.client['approval.decide']({ ticket_id: 'tkt_egress01', decision: 'allow_once', typed_confirmation: 'pkg_registry' }),
    ).rejects.toMatchObject({ code: 'ErrConfirmationMismatch' });
    await expect(
      h.client['approval.decide']({ ticket_id: 'tkt_egress01', decision: 'allow_once', typed_confirmation: 'proxy.golang.org' }),
    ).resolves.toMatchObject({ status: 'approved' });
  });

  it('injects ErrSeqBlocked with blocking_status=UNKNOWN_INTERRUPTED', async () => {
    const h = createHarness({
      failWith: [
        {
          method: 'context.read',
          err: 'ErrSeqBlocked',
          detail: { context_id: 'ctx_01', expected_seq: 17, blocking_status: 'UNKNOWN_INTERRUPTED' },
        },
      ],
    });
    const err = await h.client['context.read']({ context_id: 'ctx_01' }).catch((e) => e);
    const env = err.toEnvelope(42);
    expect(env.error.code).toBe(-32000);
    expect(env.error.data.err).toBe('ErrSeqBlocked');
    expect(env.error.data.detail).toMatchObject({ blocking_status: 'UNKNOWN_INTERRUPTED', expected_seq: 17 });
  });
});

describe('harness / world', () => {
  it('commitTx advances the head and emits an ids-only snapshot.committed', () => {
    resetFixtureCounters();
    const h = createHarness({ seed: { sessions: [makeSession()] } });
    const seen: unknown[] = [];
    h.client.subscribe('*', (n) => seen.push(n));

    const row = makeTx({ tx_seq: 7, new_snap_id: 'snap_007' });
    h.commitTx(row);

    expect(h.world.head_snap_id).toBe('snap_007');
    expect(seen).toEqual([
      {
        type: 'snapshot.committed',
        branch_id: 'br_main',
        new_snap_id: 'snap_007',
        tx_seq: 7,
        hlc: { wall_ms: row.hlc_wall_ms, counter: row.hlc_counter },
      },
    ]);
  });

  it('branch.head reports the advanced head after a commit', async () => {
    resetFixtureCounters();
    const h = createHarness();
    const before = await h.client['branch.head']({ branch_id: 'br_main' });
    h.commitTx(makeTx({ tx_seq: 1, new_snap_id: 'snap_new', hlc_wall_ms: 1_700_000_500_000 }));
    const after = await h.client['branch.head']({ branch_id: 'br_main' });
    expect(before.head_snap_id).not.toBe(after.head_snap_id);
    expect(after.head_snap_id).toBe('snap_new');
    expect(after.hlc.wall_ms).toBe(1_700_000_500_000);
  });
});

describe('harness / property smoke', () => {
  it('a cursor walk over arbitrary keys terminates and preserves the total order', async () => {
    await fc.assert(
      fc.asyncProperty(
        fc.array(
          fc.record({
            w: fc.integer({ min: 0, max: 50 }),
            c: fc.integer({ min: 0, max: 3 }),
            s: fc.integer({ min: 1, max: 400 }),
          }),
          { maxLength: 250 },
        ),
        fc.integer({ min: 1, max: 200 }),
        async (raw, limit) => {
          // `tx_seq` is a PRIMARY KEY, so it must be unique per row. Two rows may
          // share an HLC tick; they may never share a tx_seq. `new Set(seen)`
          // below is a valid dedupe assertion only after that is guaranteed.
          const bySeq = new Map<number, { w: number; c: number; s: number }>();
          for (const r of raw) bySeq.set(r.s, r);
          const rows = [...bySeq.values()].map((r) => makeTx({ hlc_wall_ms: r.w, hlc_counter: r.c, tx_seq: r.s }));
          const h = createHarness({ seed: { tx: rows } });

          const seen: number[] = [];
          let cursor: string | undefined;
          let terminated = false;
          for (let guard = 0; guard < 10_000; guard++) {
            const page = await h.client['eh.query']({ wp_id: 'wp_test', limit, ...(cursor ? { cursor } : {}) });
            expect(page.items.length).toBeLessThanOrEqual(limit);
            seen.push(...page.items.map((x) => x.tx_seq));
            if (!page.has_more) {
              terminated = true;
              expect(page.next_cursor).toBeUndefined();
              break;
            }
            cursor = page.next_cursor;
            expect(cursor).toBeDefined();
          }
          expect(terminated).toBe(true);
          expect(seen).toHaveLength(rows.length);
          expect(new Set(seen).size).toBe(rows.length);
          expect(seen).toEqual([...rows].sort(compareTxKey).map((r) => r.tx_seq));
        },
      ),
      { numRuns: 60 },
    );
  });
});
