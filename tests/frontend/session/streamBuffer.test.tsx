/**
 * Stream buffer behavior — `frontend.md` §8.1 (revised) + `spec/ui/StreamBuffer.tla`.
 *
 * The doc no longer says "atomically swapped" (impossible: the commit
 * notification carries ids only, §2). Three separate obligations, tested
 * separately here against the real reducer in `app/src/state/stream.ts`:
 *
 *   HOLD    — `hold()` retains the buffer and marks the turn `committing`
 *   COMPARE — `reconcile()` treats the committed event as authoritative per block
 *   FLAG    — an uncovered block / a post-commit delta becomes a gap marker plus
 *             a targeted tail-refetch request
 *
 * The reducers are exported as pure functions, so these drive them directly —
 * no React needed for the protocol itself, which keeps the assertions exact.
 */
import { beforeEach, describe, expect, it } from 'vitest';
import {
  emptyStreamState,
  reducePush,
  reduceReconcile,
  turnKey,
  useStreamStore,
  type CommittedTurn,
} from '@/state/stream';

const NOW = 1_700_000_000_000;

const delta = (over: Partial<{ context_id: string; turn_id: string; block_index: number; delta: string }> = {}) => ({
  context_id: 'ctx_01',
  turn_id: 'turn_1',
  block_index: 0,
  delta: 'tok',
  ...over,
});

function stream(n: number, over: Parameters<typeof delta>[0] = {}) {
  let state = emptyStreamState();
  for (let i = 0; i < n; i++) state = reducePush(state, delta({ delta: `t${i}`, ...over }), NOW + i);
  return state;
}

function hold(state: ReturnType<typeof emptyStreamState>, turn = turnKey('ctx_01', 'turn_1')) {
  return { ...state, phases: { ...state.phases, [turn]: 'committing' as const } };
}

function commit(blocks: { block_index: number; text: string }[]): CommittedTurn {
  return { context_id: 'ctx_01', turn_id: 'turn_1', blocks };
}

beforeEach(() => {
  useStreamStore.getState().clear();
});

/* ================================================================== */
/* HOLD                                                                */
/* ================================================================== */

describe('§8.1 HOLD — the buffer is retained across the commit notification', () => {
  it('hold() changes the phase to committing and does NOT clear held text', () => {
    const streamed = stream(2);
    expect(streamed.held[`${turnKey('ctx_01', 'turn_1')}#0`]!.text).toBe('t0t1');

    const held = hold(streamed);
    // The text is still there — this is precisely the `eagerClear` bug avoided.
    expect(held.held[`${turnKey('ctx_01', 'turn_1')}#0`]!.text).toBe('t0t1');
    expect(held.phases[turnKey('ctx_01', 'turn_1')]).toBe('committing');
    // And nothing was flagged: no gap has been detected yet.
    expect(held.gaps).toHaveLength(0);
  });

  it('a delta arriving during the round trip goes to the hold-over buffer, not the held one', () => {
    let state = hold(stream(1));
    state = reducePush(state, delta({ delta: '-late' }), NOW + 10);

    const turn = turnKey('ctx_01', 'turn_1');
    expect(state.held[`${turn}#0`]!.text).toBe('t0');
    expect(state.holdOver[`${turn}#0`]!.text).toBe('-late');
    // Still no gap: hold-over text is expected, not an error.
    expect(state.gaps).toHaveLength(0);
  });

  it('the store exposes the merged text in block order (held then hold-over)', () => {
    const store = useStreamStore.getState();
    store.push({ ...delta(), delta: 'Hello ' });
    store.hold('ctx_01', 'turn_1');
    store.push({ ...delta(), delta: 'world' });

    const blocks = useStreamStore.getState().blocksFor('ctx_01', 'turn_1');
    expect(blocks).toHaveLength(1);
    // Hold-over text is merged in order on top of the held block.
    expect(blocks[0]!.text).toBe('Hello world');
  });

  it('the phase is observable: streaming → committing → committed', () => {
    const store = useStreamStore.getState();
    expect(useStreamStore.getState().phaseOf('ctx_01', 'turn_1')).toBe('streaming');

    store.push(delta());
    store.hold('ctx_01', 'turn_1');
    expect(useStreamStore.getState().phaseOf('ctx_01', 'turn_1')).toBe('committing');

    store.reconcile(commit([{ block_index: 0, text: 'tok' }]));
    expect(useStreamStore.getState().phaseOf('ctx_01', 'turn_1')).toBe('committed');
  });
});

/* ================================================================== */
/* COMPARE                                                             */
/* ================================================================== */

describe('§8.1 COMPARE — the committed event is authoritative per block', () => {
  it('a fully covered turn reconciles with no gap and no refetch request', () => {
    let state = hold(stream(2));
    state = reducePush(state, delta({ delta: 'more' }), NOW + 5);
    state = reduceReconcile(state, commit([{ block_index: 0, text: 't0t1more' }]), NOW + 20);

    expect(state.gaps).toHaveLength(0);
    expect(state.refetchQueue).toHaveLength(0);
    expect(state.phases[turnKey('ctx_01', 'turn_1')]).toBe('committed');
    // Buffers are retired only after the comparison.
    expect(Object.keys(state.held)).toHaveLength(0);
    expect(Object.keys(state.holdOver)).toHaveLength(0);
  });

  it('multi-block turns reconcile per block, not per turn', () => {
    let state = emptyStreamState();
    state = reducePush(state, delta({ block_index: 0, delta: 'a' }), NOW);
    state = reducePush(state, delta({ block_index: 1, delta: 'b' }), NOW + 1);
    state = hold(state);
    state = reduceReconcile(
      state,
      commit([
        { block_index: 0, text: 'a' },
        { block_index: 1, text: 'b' },
      ]),
      NOW + 10,
    );
    expect(state.gaps).toHaveLength(0);
  });

  it('the committed text wins over held text for a covered block (no double render)', () => {
    let state = hold(stream(1, { delta: 'AB' }));
    // The commit says the block is 'AB'; the store must not end up with 'ABAB'.
    state = reduceReconcile(state, commit([{ block_index: 0, text: 'AB' }]), NOW + 10);
    expect(state.committed[turnKey('ctx_01', 'turn_1')]!.blocks[0]!.text).toBe('AB');
    expect(state.held).toEqual({});
  });
});

/* ================================================================== */
/* FLAG                                                                */
/* ================================================================== */

describe('§8.1 FLAG — gaps surface instead of vanishing', () => {
  it('a held block the commit does not cover becomes an uncovered_block_index gap', () => {
    let state = emptyStreamState();
    state = reducePush(state, delta({ block_index: 0, delta: 'covered' }), NOW);
    state = reducePush(state, delta({ block_index: 1, delta: 'orphan' }), NOW + 1);
    state = hold(state);
    // The commit contains only block 0.
    state = reduceReconcile(state, commit([{ block_index: 0, text: 'covered' }]), NOW + 10);

    expect(state.gaps).toHaveLength(1);
    expect(state.gaps[0]).toMatchObject({
      context_id: 'ctx_01',
      turn_id: 'turn_1',
      block_index: 1,
      reason: 'uncovered_block_index',
      // The dropped character count is recorded, so the marker can say how much.
      dropped_chars: 'orphan'.length,
    });
  });

  it('an uncovered block also requests a targeted tail refetch', () => {
    let state = emptyStreamState();
    state = reducePush(state, delta({ block_index: 2, delta: 'x' }), NOW);
    state = hold(state);
    state = reduceReconcile(state, commit([]), NOW + 10);

    expect(state.refetchQueue).toEqual([turnKey('ctx_01', 'turn_1')]);
    // The queue is drainable by the UI.
    expect(state.refetchQueue).toHaveLength(1);
  });

  it('a delta after commit becomes a late_delta_after_commit gap, not fresh text', () => {
    let state = emptyStreamState();
    state = reducePush(state, delta({ delta: 'streamed' }), NOW);
    state = hold(state);
    state = reduceReconcile(state, commit([{ block_index: 0, text: 'streamed' }]), NOW + 10);
    expect(state.gaps).toHaveLength(0);

    // The late delta arrives after the turn committed.
    state = reducePush(state, delta({ delta: 'late' }), NOW + 20);

    expect(state.gaps).toHaveLength(1);
    expect(state.gaps[0]).toMatchObject({
      reason: 'late_delta_after_commit',
      block_index: 0,
      dropped_chars: 4,
    });
    // It is NOT appended to any buffer that renders.
    expect(state.held).toEqual({});
    expect(state.holdOver).toEqual({});
    // And a refetch is requested.
    expect(state.refetchQueue).toContain(turnKey('ctx_01', 'turn_1'));
  });

  it('each late delta adds its own marker (nothing is coalesced away silently)', () => {
    let state = emptyStreamState();
    state = reducePush(state, delta({ delta: 'a' }), NOW);
    state = hold(state);
    state = reduceReconcile(state, commit([{ block_index: 0, text: 'a' }]), NOW + 10);
    state = reducePush(state, delta({ delta: 'x' }), NOW + 20);
    state = reducePush(state, delta({ delta: 'y' }), NOW + 21);

    expect(state.gaps).toHaveLength(2);
    expect(state.gaps.map((g) => g.dropped_chars)).toEqual([1, 1]);
  });

  it('gapsFor() filters by context and turn', () => {
    const store = useStreamStore.getState();
    store.push({ ...delta({ context_id: 'ctx_01', turn_id: 'turn_1' }) });
    store.hold('ctx_01', 'turn_1');
    store.reconcile(commit([{ block_index: 0, text: 'tok' }]));
    store.push({ ...delta({ context_id: 'ctx_01', turn_id: 'turn_1', delta: 'late' }) });

    expect(useStreamStore.getState().gapsFor('ctx_01', 'turn_1')).toHaveLength(1);
    expect(useStreamStore.getState().gapsFor('ctx_02', 'turn_1')).toHaveLength(0);
    expect(useStreamStore.getState().gapsFor('ctx_01', 'turn_2')).toHaveLength(0);
  });

  it('clear() drops gaps and refetch requests for that context only', () => {
    const store = useStreamStore.getState();
    store.push(delta());
    store.hold('ctx_01', 'turn_1');
    store.reconcile(commit([]));
    store.push({ ...delta({ context_id: 'ctx_02' }), turn_id: 'turn_9', block_index: 0, delta: 'keep' });

    const gapsBefore = useStreamStore.getState().gaps.length;
    expect(gapsBefore).toBeGreaterThan(0);

    store.clear('ctx_01');
    expect(useStreamStore.getState().gaps).toHaveLength(0);
    expect(useStreamStore.getState().refetchQueue).toHaveLength(0);
    // The other context's buffer is untouched.
    expect(useStreamStore.getState().blocksFor('ctx_02', 'turn_9')).toHaveLength(1);
  });
});
