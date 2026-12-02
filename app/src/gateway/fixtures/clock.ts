/**
 * Time constants for fixtures and simulations.
 *
 * The style guide bans magic numbers (§5.4), and "inject the clock" (§5.8) is why
 * this module also exports a `Clock` interface: countdown and elapsed logic take
 * one, so tests drive them instead of sleeping.
 */

export const MS_PER_SECOND = 1_000;
export const MS_PER_MINUTE = 60 * MS_PER_SECOND;
export const NS_PER_MS = 1_000_000;

/** HLC counters wrap here so the tuple stays a small integer. */
export const HLC_COUNTER_MODULUS = 6;

/** Fixed epoch the fixture history starts from: 2026-12-02T05:10:00Z. */
export const BASE_WALL_MS = Date.UTC(2026, 11, 2, 5, 10, 0);

/** Approval countdown default: 5 minutes to deny (`frontend.md` §7.1). */
export const APPROVAL_TIMEOUT_MS = 5 * MS_PER_MINUTE;

/**
 * Read clock.
 *
 * Injected everywhere a countdown, elapsed duration or "now" enters logic, so
 * property tests can advance it deterministically instead of waiting.
 */
export interface Clock {
  nowMs(): number;
  /** Monotonic milliseconds for elapsed measurement (immune to wall jumps). */
  monotonicMs(): number;
}

export const systemClock: Clock = {
  nowMs: () => Date.now(),
  monotonicMs: () => (typeof performance === 'undefined' ? Date.now() : performance.now()),
};

/** A clock the caller advances by hand. Used by tests and the mock's tests. */
export function manualClock(startMs: number): Clock & { advance: (ms: number) => void } {
  let wall = startMs;
  let mono = 0;
  return {
    nowMs: () => wall,
    monotonicMs: () => mono,
    advance: (ms) => {
      wall += ms;
      mono += ms;
    },
  };
}
