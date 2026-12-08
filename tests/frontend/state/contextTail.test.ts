/**
 * Context tail helpers — `SessionRoute` gap → `context.read({ from_seq })` →
 * merge cache → `clearGapsForTurn`.
 *
 * Pure functions in `@/state/contextTail`; gap clearing is the stream store
 * epilogue after a successful tail read (no full route mount needed).
 */
import { beforeEach, describe, expect, it } from 'vitest';
import type { ContextReadResult } from '@/gateway/client';
import type { ContextEvent } from '@/gateway/types';
import {
  committedBlocksFromEvent,
  contextCacheAfterTailRead,
  mergeContextTailEvents,
  tailFromSeqForTurn,
} from '@/state/contextTail';
import { turnKey, useStreamStore } from '@/state/stream';

const CTX = 'ctx_01';

function event(over: Partial<ContextEvent> & Pick<ContextEvent, 'seq'>): ContextEvent {
  return {
    turn_id: 'turn_1',
    role: 'assistant',
    blocks: [],
    ...over,
  };
}

function readPage(
  items: ContextEvent[],
  over: Partial<ContextReadResult> = {},
): ContextReadResult {
  return {
    items,
    has_more: false,
    boundary_seq: items.reduce((max, e) => Math.max(max, e.seq), 0) || 1,
    ...over,
  };
}

describe('tailFromSeqForTurn', () => {
  it('anchors on the assistant row for the turn', () => {
    const items = [
      event({ seq: 3, turn_id: 'turn_1', role: 'user' }),
      event({ seq: 7, turn_id: 'turn_1', role: 'assistant' }),
      event({ seq: 9, turn_id: 'turn_2', role: 'assistant' }),
    ];
    expect(tailFromSeqForTurn(items, 'turn_1')).toBe(7);
  });

  it('falls back to max seq when the turn has no assistant row yet', () => {
    const items = [
      event({ seq: 4, turn_id: 'turn_1', role: 'user' }),
      event({ seq: 8, turn_id: 'turn_2', role: 'assistant' }),
    ];
    expect(tailFromSeqForTurn(items, 'turn_1')).toBe(8);
  });

  it('returns 1 for an empty cache', () => {
    expect(tailFromSeqForTurn([], 'turn_1')).toBe(1);
  });

  it('ignores assistant rows belonging to other turns', () => {
    const items = [event({ seq: 12, turn_id: 'turn_9', role: 'assistant' })];
    expect(tailFromSeqForTurn(items, 'turn_1')).toBe(12);
  });
});

describe('mergeContextTailEvents', () => {
  it('sorts merged rows by seq', () => {
    const merged = mergeContextTailEvents(
      [event({ seq: 5 })],
      [event({ seq: 2, role: 'user' }), event({ seq: 8 })],
    );
    expect(merged.map((e) => e.seq)).toEqual([2, 5, 8]);
  });

  it('lets incoming rows replace same-seq cache entries', () => {
    const stale = event({ seq: 4, blocks: [{ kind: 'text', text: 'old' }] });
    const fresh = event({ seq: 4, blocks: [{ kind: 'text', text: 'new' }] });
    const merged = mergeContextTailEvents([stale], [fresh]);
    expect(merged).toHaveLength(1);
    expect(merged[0]!.blocks[0]).toMatchObject({ kind: 'text', text: 'new' });
  });
});

describe('contextCacheAfterTailRead', () => {
  it('merges prior items with the tail page and keeps page metadata', () => {
    const prev = readPage([event({ seq: 1 }), event({ seq: 2 })], { boundary_seq: 2 });
    const page = readPage([event({ seq: 2, blocks: [{ kind: 'text', text: 'v2' }] }), event({ seq: 3 })], {
      has_more: true,
      next_cursor: '3',
      boundary_seq: 3,
    });
    const next = contextCacheAfterTailRead(prev, page);
    expect(next.has_more).toBe(true);
    expect(next.next_cursor).toBe('3');
    expect(next.boundary_seq).toBe(3);
    expect(next.items.map((e) => e.seq)).toEqual([1, 2, 3]);
    expect(next.items.find((e) => e.seq === 2)!.blocks[0]).toMatchObject({ text: 'v2' });
  });

  it('treats undefined prior cache as empty', () => {
    const page = readPage([event({ seq: 10 })]);
    expect(contextCacheAfterTailRead(undefined, page).items).toHaveLength(1);
  });
});

describe('committedBlocksFromEvent', () => {
  it('keeps text blocks with their index', () => {
    const blocks = committedBlocksFromEvent({
      seq: 1,
      turn_id: 'turn_1',
      role: 'assistant',
      blocks: [
        { kind: 'text', text: 'hello' },
        { kind: 'tool_call', call_id: 'c1', name: 'read', args_json: '{}' },
        { kind: 'text', text: 'bye' },
      ],
    });
    expect(blocks).toEqual([
      { block_index: 0, text: 'hello' },
      { block_index: 2, text: 'bye' },
    ]);
  });
});

describe('SessionRoute tail read — clearGapsForTurn', () => {
  beforeEach(() => {
    useStreamStore.getState().clear();
  });

  it('drops gaps and refetch queue entries for the targeted turn only', () => {
    const store = useStreamStore.getState();
    const turn1 = turnKey(CTX, 'turn_1');
    const turn2 = turnKey(CTX, 'turn_2');

    store.push({ context_id: CTX, turn_id: 'turn_1', block_index: 0, delta: 'a' });
    store.hold(CTX, 'turn_1');
    store.reconcile({ context_id: CTX, turn_id: 'turn_1', blocks: [] });
    store.push({ context_id: CTX, turn_id: 'turn_1', block_index: 0, delta: 'late' });

    store.push({ context_id: CTX, turn_id: 'turn_2', block_index: 0, delta: 'b' });
    store.hold(CTX, 'turn_2');
    store.reconcile({ context_id: CTX, turn_id: 'turn_2', blocks: [] });

    expect(useStreamStore.getState().gapsFor(CTX, 'turn_1').length).toBeGreaterThan(0);
    expect(useStreamStore.getState().gapsFor(CTX, 'turn_2').length).toBeGreaterThan(0);
    expect(useStreamStore.getState().refetchQueue).toEqual(expect.arrayContaining([turn1, turn2]));

    store.clearGapsForTurn(CTX, 'turn_1');

    expect(useStreamStore.getState().gapsFor(CTX, 'turn_1')).toHaveLength(0);
    expect(useStreamStore.getState().refetchQueue).not.toContain(turn1);
    expect(useStreamStore.getState().gapsFor(CTX, 'turn_2').length).toBeGreaterThan(0);
    expect(useStreamStore.getState().refetchQueue).toContain(turn2);
  });
});