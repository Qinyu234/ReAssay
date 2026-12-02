import { createContext, useContext, useEffect, useMemo, useState } from 'react';
import type { Clock } from '../gateway/fixtures/clock';
import { systemClock } from '../gateway/fixtures/clock';

const ClockContext = createContext<Clock>(systemClock);

export const ClockProvider = ClockContext.Provider;

export function useClock(): Clock {
  return useContext(ClockContext);
}

export function useTick(active: boolean, intervalMs: number): number {
  const clock = useClock();
  const [now, setNow] = useState(() => clock.nowMs());

  useEffect(() => {
    if (!active) return;
    setNow(clock.nowMs());
    const id = window.setInterval(() => setNow(clock.nowMs()), intervalMs);
    return () => window.clearInterval(id);
  }, [active, intervalMs, clock]);

  return now;
}

export function useCountdownSeconds(expiresAtMs: number, intervalMs = 1_000): number {
  const now = useTick(true, intervalMs);
  return useMemo(() => Math.max(0, Math.floor((expiresAtMs - now) / 1_000)), [expiresAtMs, now]);
}

export function useElapsedMs(startedAtMs: number, active: boolean, intervalMs = 500): number {
  const now = useTick(active, intervalMs);
  return Math.max(0, now - startedAtMs);
}
