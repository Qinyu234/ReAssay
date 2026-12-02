import { useEffect, useRef } from 'react';
import { useStreamStore } from '../../state/stream';

export function useStreamRefetchDrain(
  contextId: string | undefined,
  refetchTurnTail: (turnId: string) => Promise<void>,
) {
  const refetchQueue = useStreamStore((s) => s.refetchQueue);
  const inFlight = useRef(new Set<string>());

  useEffect(() => {
    if (!contextId) return;
    const prefix = `${contextId}|`;
    for (const key of refetchQueue) {
      if (!key.startsWith(prefix)) continue;
      if (inFlight.current.has(key)) continue;
      const turnId = key.slice(prefix.length);
      if (!turnId) continue;
      inFlight.current.add(key);
      void refetchTurnTail(turnId)
        .catch(() => {})
        .finally(() => {
          inFlight.current.delete(key);
          const stream = useStreamStore.getState();
          if (stream.refetchQueue.includes(key)) stream.clearRefetch(key);
        });
    }
  }, [contextId, refetchQueue, refetchTurnTail]);
}
