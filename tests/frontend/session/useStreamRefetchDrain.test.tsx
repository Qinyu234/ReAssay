/**
 * `useStreamRefetchDrain` — drains `refetchQueue` after §8.1 FLAG enqueues a turn.
 *
 * Obligations (distinct from reducer tests in `streamBuffer.test.tsx`):
 *   • FLAG enqueue ⇒ one automatic `refetchTurnTail` per queue key for the active context
 *   • sticky queue after a failed / no-op tail read ⇒ `clearRefetch` once, no spin
 *   • gap markers stay until a successful tail read (manual retry still has something to show)
 */
// @ts-nocheck

import { beforeEach, describe, expect, it, vi } from 'vitest';
import { act, render, waitFor } from '@testing-library/react';
import { useCallback } from 'react';
import { useStreamRefetchDrain } from '@/routes/session/useStreamRefetchDrain';
import { turnKey, useStreamStore } from '@/state/stream';

const CTX = 'ctx_01';

function DrainHarness({
  contextId,
  refetchTurnTail,
}: {
  contextId: string | undefined;
  refetchTurnTail: (turnId: string) => Promise<void>;
}) {
  const stableRefetch = useCallback(refetchTurnTail, [refetchTurnTail]);
  useStreamRefetchDrain(contextId, stableRefetch);
  return null;
}

/** FLAG path: uncovered reconcile enqueues `refetchQueue` without touching gaps setup details. */
function flagUncoveredTurn(contextId: string, turnId: string) {
  const store = useStreamStore.getState();
  store.push({ context_id: contextId, turn_id: turnId, block_index: 0, delta: 'held' });
  store.hold(contextId, turnId);
  store.reconcile({ context_id: contextId, turn_id: turnId, blocks: [] });
}

beforeEach(() => {
  useStreamStore.getState().clear();
});

describe('useStreamRefetchDrain', () => {
  it('FLAG enqueue on refetchQueue auto-calls refetchTurnTail once per key', async () => {
    flagUncoveredTurn(CTX, 'turn_1');
    flagUncoveredTurn(CTX, 'turn_2');
    const keys = useStreamStore.getState().refetchQueue;
    expect(keys).toEqual(expect.arrayContaining([turnKey(CTX, 'turn_1'), turnKey(CTX, 'turn_2')]));

    const refetchTurnTail = vi.fn(() => Promise.resolve());
    render(<DrainHarness contextId={CTX} refetchTurnTail={refetchTurnTail} />);

    await waitFor(() => expect(refetchTurnTail).toHaveBeenCalledTimes(2));
    expect(refetchTurnTail).toHaveBeenCalledWith('turn_1');
    expect(refetchTurnTail).toHaveBeenCalledWith('turn_2');
  });

  it('ignores refetch queue keys for other contexts', async () => {
    flagUncoveredTurn(CTX, 'turn_1');
    flagUncoveredTurn('ctx_other', 'turn_9');

    const refetchTurnTail = vi.fn(() => Promise.resolve());
    render(<DrainHarness contextId={CTX} refetchTurnTail={refetchTurnTail} />);

    await waitFor(() => expect(refetchTurnTail).toHaveBeenCalledTimes(1));
    expect(refetchTurnTail).toHaveBeenCalledWith('turn_1');
    expect(useStreamStore.getState().refetchQueue).toContain(turnKey('ctx_other', 'turn_9'));
  });

  it('does not drain when contextId is undefined', async () => {
    flagUncoveredTurn(CTX, 'turn_1');
    const refetchTurnTail = vi.fn(() => Promise.resolve());
    render(<DrainHarness contextId={undefined} refetchTurnTail={refetchTurnTail} />);

    await act(async () => {
      await Promise.resolve();
    });
    expect(refetchTurnTail).not.toHaveBeenCalled();
    expect(useStreamStore.getState().refetchQueue).toHaveLength(1);
  });

  it('sticky queue after a failed or no-op tail read: clearRefetch once, no spin', async () => {
    flagUncoveredTurn(CTX, 'turn_1');
    const key = turnKey(CTX, 'turn_1');
    const refetchTurnTail = vi.fn(() => Promise.resolve());

    const { rerender } = render(<DrainHarness contextId={CTX} refetchTurnTail={refetchTurnTail} />);
    await waitFor(() => expect(refetchTurnTail).toHaveBeenCalledTimes(1));
    await waitFor(() => expect(useStreamStore.getState().refetchQueue).toHaveLength(0));

    rerender(<DrainHarness contextId={CTX} refetchTurnTail={refetchTurnTail} />);
    await act(async () => {
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(refetchTurnTail).toHaveBeenCalledTimes(1);
    expect(useStreamStore.getState().refetchQueue).not.toContain(key);
  });

  it('gap markers stay for manual retry after a no-op drain', async () => {
    flagUncoveredTurn(CTX, 'turn_1');
    const gapsBefore = useStreamStore.getState().gapsFor(CTX, 'turn_1');
    expect(gapsBefore.length).toBeGreaterThan(0);

    const refetchTurnTail = vi.fn(() => Promise.resolve());
    render(<DrainHarness contextId={CTX} refetchTurnTail={refetchTurnTail} />);

    await waitFor(() => expect(refetchTurnTail).toHaveBeenCalledTimes(1));
    await waitFor(() => expect(useStreamStore.getState().refetchQueue).toHaveLength(0));

    expect(useStreamStore.getState().gapsFor(CTX, 'turn_1')).toHaveLength(gapsBefore.length);
    expect(useStreamStore.getState().gapsFor(CTX, 'turn_1')[0]).toMatchObject({
      reason: 'uncovered_block_index',
      block_index: 0,
    });
  });

  it('does not double-call refetchTurnTail for the same key while in flight', async () => {
    flagUncoveredTurn(CTX, 'turn_1');
    let release!: () => void;
    const gate = new Promise<void>((resolve) => {
      release = resolve;
    });
    const refetchTurnTail = vi.fn(() => gate);

    render(<DrainHarness contextId={CTX} refetchTurnTail={refetchTurnTail} />);
    await waitFor(() => expect(refetchTurnTail).toHaveBeenCalledTimes(1));

    act(() => {
      useStreamStore.setState((state) => ({
        refetchQueue: [...new Set([...state.refetchQueue, turnKey(CTX, 'turn_1')])],
      }));
    });
    await act(async () => {
      await Promise.resolve();
    });
    expect(refetchTurnTail).toHaveBeenCalledTimes(1);

    act(() => release());
    await waitFor(() => expect(useStreamStore.getState().refetchQueue).toHaveLength(0));
    expect(refetchTurnTail).toHaveBeenCalledTimes(1);
  });
});