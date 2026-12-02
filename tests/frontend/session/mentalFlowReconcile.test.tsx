/**
 * §8.1 regression — refetch-before-hold must not pin a turn as reconciled.
 *
 * Race: tail `context.read` can return the new assistant row before
 * `context.event_appended` runs `hold()`. The old MentalFlowList called
 * `onReconcile` on first row sight and added the turn to `reconciled` even while
 * phase was still `streaming`; SessionRoute then bailed in `reconcile()`, but the
 * turn stayed pinned — compare/flag never ran after hold.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { act, render, waitFor } from '@testing-library/react';
import type { ContextEvent } from '@/gateway/types';
import { MentalFlowList, type FlowRow } from '@/routes/session/MentalFlowList';
import { turnKey, useStreamStore } from '@/state/stream';

const CONTEXT = 'ctx_01';
const TURN = 'turn_1';

function assistantEvent(text: string): ContextEvent {
  return {
    seq: 1,
    role: 'assistant',
    turn_id: TURN,
    blocks: [{ kind: 'text', text }],
  };
}

function rowFor(event: ContextEvent): FlowRow {
  return { kind: 'event', seq: event.seq, event, spans: [] };
}

beforeEach(() => {
  useStreamStore.getState().clear();
  return import('@/state/stores').then(({ useViewStore }) => {
    useViewStore.setState({ followLive: true });
  });
});

describe('§8.1 MentalFlowList reconcile gating', () => {
  it('defers onReconcile until the turn leaves streaming (refetch-before-hold)', async () => {
    const store = useStreamStore.getState();
    store.push({
      context_id: CONTEXT,
      turn_id: TURN,
      block_index: 0,
      delta: 'tok',
    });
    expect(store.phaseOf(CONTEXT, TURN)).toBe('streaming');

    const event = assistantEvent('tok');
    const onReconcile = vi.fn();

    render(
      <MentalFlowList rows={[rowFor(event)]} contextId={CONTEXT} onReconcile={onReconcile} />,
    );

    // Tail refetch landed first; hold has not run yet.
    expect(onReconcile).not.toHaveBeenCalled();

    act(() => {
      useStreamStore.getState().hold(CONTEXT, TURN);
    });
    expect(useStreamStore.getState().phaseOf(CONTEXT, TURN)).toBe('committing');

    await waitFor(() => {
      expect(onReconcile).toHaveBeenCalledTimes(1);
    });
    expect(onReconcile).toHaveBeenCalledWith(TURN, event);
    expect(useStreamStore.getState().phases[turnKey(CONTEXT, TURN)]).toBe('committing');
  });

  it('runs compare again after context switch (reconciled set cleared)', async () => {
    const onReconcile = vi.fn();
    const eventA = assistantEvent('a');
    const eventB = { ...assistantEvent('b'), seq: 2, turn_id: 'turn_2' };

    const { rerender } = render(
      <MentalFlowList rows={[rowFor(eventA)]} contextId={CONTEXT} onReconcile={onReconcile} />,
    );
    useStreamStore.getState().push({
      context_id: CONTEXT,
      turn_id: TURN,
      block_index: 0,
      delta: 'a',
    });
    act(() => {
      useStreamStore.getState().hold(CONTEXT, TURN);
    });

    await waitFor(() => expect(onReconcile).toHaveBeenCalledTimes(1));

    rerender(
      <MentalFlowList rows={[rowFor(eventB)]} contextId="ctx_02" onReconcile={onReconcile} />,
    );
    act(() => {
      useStreamStore.getState().push({
        context_id: 'ctx_02',
        turn_id: 'turn_2',
        block_index: 0,
        delta: 'b',
      });
      useStreamStore.getState().hold('ctx_02', 'turn_2');
    });

    await waitFor(() => expect(onReconcile).toHaveBeenCalledTimes(2));
    expect(onReconcile).toHaveBeenLastCalledWith('turn_2', eventB);
  });
});