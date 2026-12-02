import type { ContextEvent } from '../gateway/types';
import type { ContextReadResult } from '../gateway/client';

export function tailFromSeqForTurn(items: ContextEvent[], turnId: string): number {
  const anchor = items.find((event) => event.turn_id === turnId && event.role === 'assistant');
  if (anchor) return anchor.seq;
  if (items.length === 0) return 1;
  return Math.max(1, ...items.map((event) => event.seq));
}

export function mergeContextTailEvents(
  existing: ContextEvent[],
  incoming: ContextEvent[],
): ContextEvent[] {
  const bySeq = new Map<number, ContextEvent>();
  for (const event of existing) bySeq.set(event.seq, event);
  for (const event of incoming) bySeq.set(event.seq, event);
  return [...bySeq.values()].sort((a, b) => a.seq - b.seq);
}

export function contextCacheAfterTailRead(
  prev: ContextReadResult | undefined,
  page: ContextReadResult,
): ContextReadResult {
  const merged = mergeContextTailEvents(prev?.items ?? [], page.items);
  return { ...page, items: merged };
}

export function committedBlocksFromEvent(event: ContextEvent) {
  return event.blocks.flatMap((block, block_index) =>
    block.kind === 'text' ? [{ block_index, text: block.text }] : [],
  );
}
