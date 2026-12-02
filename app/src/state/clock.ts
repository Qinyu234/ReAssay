/**
 * Injected-clock hooks (`docs/engineering/style.md` §5.8).
 *
 * Countdown and elapsed logic never calls `Date.now()` inline: they read the
 * clock this module provides, which defaults to the system clock and can be
 * swapped for a manual one in tests. That is what makes the approval countdown
 * and the open-span duration property-testable without sleeping.
 */

import { createContext, useContext, useEffect, useMemo, useState } from 'react';
import type { Clock } from '../gateway/fixtures/clock';
import { systemClock } from '../gateway/fixtures/clock';

const ClockContext = createContext<Clock>(systemClock);

export const ClockProvider = ClockContext.Provider;

export function useClock(): Clock {
  return useContext(ClockContext);
}

/**
 * Re-render at `intervalMs` while `active`, returning the injected clock's
 * current wall time. One interval per subscriber; callers pass the interval that
 * matches what they display (1s for a countdown, 500ms for a running duration).
 */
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

/**
 * Seconds remaining until `expiresAtMs`, floored at zero. The value comes from
 * the injected clock, so a test can advance it instead of waiting five minutes.
 */
export function useCountdownSeconds(expiresAtMs: number, intervalMs = 1_000): number {
  const now = useTick(true, intervalMs);
  return useMemo(() => Math.max(0, Math.floor((expiresAtMs - now) / 1_000)), [expiresAtMs, now]);
}

/**
 * Elapsed milliseconds since `startedAtMs` on the injected clock. Used by open
 * spans and the `WaitingTool` strip, where the honest label is "still running".
 */
export function useElapsedMs(startedAtMs: number, active: boolean, intervalMs = 500): number {
  const now = useTick(active, intervalMs);
  return Math.max(0, now - startedAtMs);
}
