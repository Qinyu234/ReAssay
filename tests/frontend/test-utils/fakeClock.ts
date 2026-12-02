/**
 * Time control for the countdown / duration / stream tests.
 *
 * Two clocks matter and conflating them produces flaky tests:
 *   - **wall clock** (`Date.now`) — drives `exec_tickets.expires_at_ms` countdowns.
 *   - **monotonic performance clock** — drives open-span duration ticks
 *     (`span.end_time_ns - span.start_time_ns`, `frontend.md` §4.2).
 *
 * `withFakeTime` installs both and exposes a single `advance(ms)`.
 */
import { act } from '@testing-library/react';
import { vi } from 'vitest';

export interface FakeClock {
  now(): number;
  /** Advance both clocks and flush React work so ticks land in the DOM. */
  advance(ms: number): Promise<void>;
  /** Advance without flushing (for pure-function tests). */
  setNow(ms: number): void;
  restore(): void;
}

const START = Date.UTC(2026, 11, 2, 6, 0, 0);

export function withFakeTime(startAt = START): FakeClock {
  let now = startAt;
  vi.useFakeTimers({ shouldAdvanceTime: false, toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'Date', 'performance'] });
  vi.setSystemTime(new Date(now));

  return {
    now: () => now,
    setNow(ms: number) {
      now = ms;
      vi.setSystemTime(new Date(ms));
    },
    async advance(ms: number) {
      now += ms;
      vi.setSystemTime(new Date(now));
      await act(async () => {
        await vi.advanceTimersByTimeAsync(ms);
      });
    },
    restore() {
      vi.useRealTimers();
    },
  };
}

/** Convenience: a `Date.now()` that a test can pin without fake timers. */
export function fixedNow(): number {
  return START;
}
