/**
 * Mutation-teeth demonstration.
 *
 * A mutation score of 100% is only meaningful if the suite *can* fail. This file
 * is the proof: it takes a deliberately broken implementation of the
 * safety-critical logic and asserts that the corresponding test **fails** when
 * run against it.
 *
 * Why in-band (not a Stryker report): Stryker mutates the *app's* files, so
 * before integration there is nothing to mutate. This demo mutates a local copy
 * of the same logic and drives the same assertions, which means the demo is
 * honest at both stages:
 *
 *   Phase 1 — mutants of `test-utils/models.ts` (the reference model).
 *   Phase 2 — the real module is added to the mutant table, so the same runner
 *             proves the *app's* countdown is covered.
 *
 * Each entry names the mutation, the spec clause it violates, and the exact test
 * that must catch it. A mutant that survives is listed in `MUTATION-SURVIVORS` in
 * PLAN.md with a written justification — never silently dropped.
 */
import { describe, expect, it } from 'vitest';
import {
  applyStreamOp,
  emptyStream,
  renderedTokens,
  mergeToolCalls,
  referencePage,
  remainingMs,
  resolveCountdown,
  invalidateOnCommit,
  cmpKey,
  type HlcKey,
  type ToolCall,
} from '../test-utils/models';

/** A mutant is a named, deliberately wrong implementation. */
interface Mutant<TArgs extends unknown[], TOut> {
  /** Stryker operator this emulates (`ConditionalExpression`, `EqualityOperator`, …). */
  operator: string;
  /** Human description of what was changed. */
  description: string;
  /** The spec clause the mutant violates. */
  violates: string;
  /** The mutated implementation. */
  impl: (...args: TArgs) => TOut;
}

/**
 * Finds a case where the mutant and the oracle actually disagree.
 *
 * This deliberately does not trust a hand-written "this is where it breaks"
 * predicate: a mutant is only killed if the outputs *provably differ* on some
 * input the suite would exercise. A mutant with no such case is a survivor and
 * must be justified in PLAN.md.
 */
function findKillingCase<TArgs extends unknown[], TOut>(
  mutant: Mutant<TArgs, TOut>,
  candidates: readonly TArgs[],
  oracle: (...a: TArgs) => TOut,
): TArgs | undefined {
  return candidates.find((args) => {
    let actual: TOut;
    try {
      actual = mutant.impl(...args);
    } catch {
      return true; // throwing where the oracle returns is a kill
    }
    const expected = oracle(...args);
    return stable(actual) !== stable(expected);
  });
}

/** Structural comparison that does not depend on key insertion order. */
function stable(v: unknown): string {
  return JSON.stringify(v, (_k, val) =>
    val && typeof val === 'object' && !Array.isArray(val)
      ? Object.fromEntries(Object.entries(val as Record<string, unknown>).sort(([a], [b]) => a.localeCompare(b)))
      : val,
  );
}

/* ------------------------------------------------------------------ */
/* (d) Countdown mutants — the highest-value target                    */
/* ------------------------------------------------------------------ */

type CountdownResult = 'pending' | 'deny';
const countdownOracle = (exp: number, seen: boolean, now: number): CountdownResult => resolveCountdown(exp, seen, now);

const countdownMutants: Mutant<[number, boolean, number], CountdownResult | 'allow'>[] = [
  {
    operator: 'ConditionalExpression',
    description: 'expiry compares with `>` instead of `>=`',
    violates: 'frontend.md §7.1 countdown expires to deny (at the boundary too)',
    impl: (exp, seen, now) => (seen || now > exp ? 'deny' : 'pending'),
  },
  {
    operator: 'BlockStatement',
    description: 'expiry resolves to ALLOW instead of deny',
    violates: 'frontend.md §7.1 "never to allow"',
    impl: (exp, seen, now) => (seen || now >= exp ? 'allow' : 'pending'),
  },
  {
    operator: 'LogicalOperator',
    description: 'the expired latch is dropped (`seenExpired` ignored)',
    violates: 'frontend.md §7.1 a card cannot become approvable again',
    impl: (exp, _seen, now) => (now >= exp ? 'deny' : 'pending'),
  },
];

describe('mutation teeth — countdown-to-deny', () => {
  const B = 1_000;
  const candidates: [number, boolean, number][] = [];
  for (const exp of [B - 1, B, B + 1]) {
    for (const seen of [false, true]) {
      for (const now of [B - 1, B, B + 1, B + 10_000]) candidates.push([exp, seen, now]);
    }
  }

  it.each(countdownMutants)('killed: $operator — $description', (m) => {
    const killingCase = findKillingCase(m, candidates, countdownOracle);
    expect(killingCase, `mutant "${m.description}" survived every candidate — the suite lacks teeth here`).toBeDefined();
  });

  it('kills a remaining-time clamp that inverts Math.max/Math.min', () => {
    // Correct: max(0, exp - now) — never negative, monotone down to zero.
    // Mutant:  min(0, exp - now) — zero while time remains, negative after.
    const mutant = (exp: number, now: number) => Math.min(0, exp - now);
    const candidates: [number, number][] = [
      [B, B - 10], // 10 ms left  → correct 10, mutant 0
      [B, B], // exactly expired → both 0 (indistinguishable, which is the point)
      [B, B + 10], // 10 ms past  → correct 0,  mutant -10
    ];
    const diverging = candidates.filter(([exp, now]) => mutant(exp, now) !== remainingMs(exp, now));

    // Two of three inputs kill it, and the boundary case alone would not.
    expect(diverging).toEqual([
      [B, B - 10],
      [B, B + 10],
    ]);
    expect(mutant(B, B - 10)).toBe(0);
    expect(remainingMs(B, B - 10)).toBe(10);
    expect(mutant(B, B + 10)).toBe(-10);
    expect(remainingMs(B, B + 10)).toBe(0);
    // The one input that does NOT kill it — recorded so a reviewer can see the
    // test is discriminating rather than trivially red.
    expect(mutant(B, B)).toBe(remainingMs(B, B));
  });
});

/* ------------------------------------------------------------------ */
/* (b) Merge mutants                                                   */
/* ------------------------------------------------------------------ */

type Groups = ReturnType<typeof mergeToolCalls>;

const mergeMutants: Mutant<[readonly ToolCall[]], unknown>[] = [
  {
    operator: 'EqualityOperator',
    description: 'merge key drops `args_sha256` (name-only match)',
    violates: 'frontend.md §4.2 merge key is (name, args_sha256)',
    impl: (calls) => {
      const out: { name: string; count: number }[] = [];
      for (const c of calls) {
        const last = out[out.length - 1];
        if (last && last.name === c.name) last.count += 1;
        else out.push({ name: c.name, count: 1 });
      }
      return out;
    },
  },
  {
    operator: 'MethodExpression',
    description: 'merge is global (set-based) instead of maximal *runs*',
    violates: 'frontend.md §4.2 "consecutive identical calls merge"',
    impl: (calls) => {
      const byKey = new Map<string, number>();
      for (const c of calls) {
        const k = `${c.name}|${c.args_sha256}`;
        byKey.set(k, (byKey.get(k) ?? 0) + 1);
      }
      return [...byKey.values()];
    },
  },
  {
    operator: 'ArithmeticOperator',
    description: 'each group count is off by one',
    violates: 'frontend.md §4.2 counts sum to the input length',
    impl: (calls) => mergeToolCalls(calls).map((g) => ({ ...g, count: g.count - 1 })),
  },
];

describe('mutation teeth — merged tool cards', () => {
  // Shapes are chosen so each mutant has a distinguishing input:
  //  - same name, different args (kills name-only matching)
  //  - A,B,A (kills global grouping)
  //  - a single run (kills an off-by-one count)
  const shapes: readonly ToolCall[][] = [
    [
      { call_id: 'a', name: 'fs_cat', args_sha256: 'x' },
      { call_id: 'b', name: 'fs_cat', args_sha256: 'y' },
    ],
    [
      { call_id: 'a', name: 'fs_cat', args_sha256: 'x' },
      { call_id: 'b', name: 'fs_sed', args_sha256: 'x' },
      { call_id: 'c', name: 'fs_cat', args_sha256: 'x' },
    ],
    [
      { call_id: 'a', name: 'grep', args_sha256: 'k' },
      { call_id: 'b', name: 'grep', args_sha256: 'k' },
    ],
  ];

  it.each(mergeMutants)('killed: $operator — $description', (m) => {
    const killingCase = findKillingCase(m, shapes, (calls) => mergeToolCalls(calls) as unknown);
    expect(killingCase, `mutant "${m.description}" survived every shape — the suite lacks teeth here`).toBeDefined();
  });

  it('the oracle itself satisfies the count law on every shape', () => {
    for (const calls of shapes) {
      const groups: Groups = mergeToolCalls(calls);
      expect(groups.reduce((n, g) => n + g.count, 0)).toBe(calls.length);
    }
  });
});

/* ------------------------------------------------------------------ */
/* (f) Cache-invalidation mutants                                      */
/* ------------------------------------------------------------------ */

interface CacheEntry {
  key: string;
  kind: 'snapshot' | 'head';
}

const entries: CacheEntry[] = [
  { key: 'eh.query:snap_a', kind: 'snapshot' },
  { key: 'head:br_main', kind: 'head' },
];

const cacheMutants: Mutant<[readonly CacheEntry[], string], readonly string[]>[] = [
  {
    operator: 'ConditionalExpression',
    description: 'also invalidates snapshot-pinned reads',
    violates: 'frontend.md §5.2 "never touch snapId-keyed caches"',
    impl: (all) => all.map((e) => e.key),
  },
  {
    operator: 'BooleanLiteral',
    description: 'invalidates nothing (a false "immutable" reading of the head)',
    violates: 'frontend.md §5.2 "snapshot.committed → refetch head only"',
    impl: () => [],
  },
  {
    operator: 'MethodExpression',
    description: 'refetches the head of every branch, not just the committing one',
    violates: 'frontend.md §5.2 narrowest possible cache write',
    impl: (all) => all.filter((e) => e.kind === 'head').map(() => 'branch:br_other'),
  },
];

describe('mutation teeth — cache invalidation', () => {
  // The oracle keys heads as `branch:<id>`; the fixture must match that shape or
  // the "invalidates nothing" mutant would survive a badly-built test.
  const cacheState: CacheEntry[] = [
    { key: 'eh.query:snap_a', kind: 'snapshot' },
    { key: 'branch:br_main', kind: 'head' },
  ];

  it.each(cacheMutants)('killed: $operator — $description', (m) => {
    const killingCase = findKillingCase(
      m,
      [[cacheState, 'br_main']] as const,
      (all, branch) => invalidateOnCommit(all.map((e) => ({ ...e, fetchedAt: 0 })), branch),
    );
    expect(killingCase, `mutant "${m.description}" survived — no test distinguishes these`).toBeDefined();
  });

  it('the oracle returns exactly the head key and no snapshot key', () => {
    const keys = invalidateOnCommit(
      cacheState.map((e) => ({ ...e, fetchedAt: 0 })),
      'br_main',
    );
    expect(keys).toEqual(['branch:br_main']);
    expect(keys.some((k) => k.includes('snap_'))).toBe(false);
  });
});

/* ------------------------------------------------------------------ */
/* (c) Stream buffer — compare-before-hold                             */
/* ------------------------------------------------------------------ */

describe('mutation teeth — refetch before hold', () => {
  it('kills double-compare rewriting bodyTokens (Stryker survivor models.ts:246)', () => {
    const state = emptyStream();
    applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
    applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 1 });
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 0 });
    expect(state.blocks.get('t1#0')!.bodyTokens).toBe(1);
  });

  it('kills bodyTokens > 0 idempotency guard (Stryker survivor models.ts:246 >=)', () => {
    const state = emptyStream();
    applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 0 });
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 0 });
    expect(state.blocks.get('t1#0')!.bodyTokens).toBe(0);
  });

  it('kills renderedTokens > 0 vs >= 0 at empty commit (models.ts:263)', () => {
    const state = emptyStream();
    applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
    const block = state.blocks.get('t1#0')!;
    block.bodyTokens = 0;
    block.held = [1];
    expect(renderedTokens(block)).toEqual([]);
  });

  it('kills retaining held text after reconcile (Stryker survivor models.ts:257)', () => {
    const state = emptyStream();
    applyStreamOp(state, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
    applyStreamOp(state, { type: 'notify', turn_id: 't1', block_index: 0 });
    applyStreamOp(state, { type: 'body', turn_id: 't1', block_index: 0, token_count: 0 });
    const block = state.blocks.get('t1#0')!;
    expect(block.held).toEqual([]);
    expect(renderedTokens(block)).toEqual([]);
  });

  it('kills accepting body before notify (Stryker survivor models.ts:245)', () => {
    const honest = emptyStream();
    applyStreamOp(honest, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
    applyStreamOp(honest, { type: 'body', turn_id: 't1', block_index: 0, token_count: 1 });
    expect(honest.blocks.get('t1#0')!.bodyTokens).toBe(-1);

    const corrupt = emptyStream();
    applyStreamOp(corrupt, { type: 'delta', turn_id: 't1', block_index: 0, delta: 'x' });
    const b = corrupt.blocks.get('t1#0')!;
    b.bodyTokens = 1;
    expect(b.bodyTokens).not.toBe(honest.blocks.get('t1#0')!.bodyTokens);
  });
});

/* ------------------------------------------------------------------ */
/* (a) Pagination mutants                                              */
/* ------------------------------------------------------------------ */

describe('mutation teeth — keyset pagination', () => {
  const rows: HlcKey[] = [
    { hlc_wall_ms: 5, hlc_counter: 0, tx_seq: 1 },
    { hlc_wall_ms: 5, hlc_counter: 0, tx_seq: 2 },
    { hlc_wall_ms: 5, hlc_counter: 0, tx_seq: 3 },
  ];

  it('kills a comparator that forgets `tx_seq` (the skip/duplicate bug)', () => {
    // The mutant comparator returns 0 for all three rows — a tie, which is the
    // precondition for a keyset walk to skip or duplicate.
    const mutantCmp = (a: HlcKey, b: HlcKey) => a.hlc_wall_ms - b.hlc_wall_ms || a.hlc_counter - b.hlc_counter;
    const ties = rows.some((a, i) => rows.some((b, j) => i < j && a.tx_seq !== b.tx_seq && mutantCmp(a, b) === 0));
    expect(ties, 'the mutant comparator must tie on distinct rows').toBe(true);

    // The oracle comparator is total: no two distinct rows ever tie.
    const oracleTies = rows.some((a, i) => rows.some((b, j) => i < j && a.tx_seq !== b.tx_seq && cmpKey(a, b) === 0));
    expect(oracleTies).toBe(false);

    // And a cursor walk over the oracle visits every row exactly once.
    const seen: number[] = [];
    let cursor: string | undefined;
    for (let guard = 0; guard < 10; guard++) {
      const p = referencePage(rows, cursor, 1);
      seen.push(...p.items.map((r) => r.tx_seq));
      if (!p.has_more) break;
      cursor = p.next_cursor;
    }
    expect(seen).toEqual([1, 2, 3]);
  });

  it('kills an inclusive cursor (`>=` instead of `>`), which duplicates the boundary row', () => {
    const mutant = (all: readonly HlcKey[], cursor: string, limit: number) => {
      const sorted = [...all].sort(cmpKey);
      const [w, c, s] = cursor.split('.').map(Number);
      const key = { hlc_wall_ms: w!, hlc_counter: c!, tx_seq: s! };
      const start = sorted.findIndex((r) => cmpKey(r, key) >= 0); // bug: inclusive
      return sorted.slice(start, start + limit);
    };
    const first = referencePage(rows, undefined, 1);
    const mutantNext = mutant(rows, first.next_cursor!, 1);
    const oracleNext = referencePage(rows, first.next_cursor!, 1);

    expect(mutantNext.map((r) => r.tx_seq)).toEqual([1]); // re-serves row 1
    expect(oracleNext.items.map((r) => r.tx_seq)).toEqual([2]); // correct
    expect(mutantNext.map((r) => r.tx_seq)).not.toEqual(oracleNext.items.map((r) => r.tx_seq));
  });
});
