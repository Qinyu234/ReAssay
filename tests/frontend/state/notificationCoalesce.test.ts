import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Hlc, Notification } from '@/gateway/types';
import { createNotificationCoalescer } from '@/state/notificationCoalesce';

const HLC: Hlc = { wall_ms: 1_700_000_000_000, counter: 3 };

function snapshotCommitted(
  over: Partial<Extract<Notification, { event: 'snapshot.committed' }>> = {},
): Notification {
  return {
    event: 'snapshot.committed',
    branch_id: 'branch_a',
    new_snap_id: 'snap_1',
    tx_seq: 1,
    hlc: HLC,
    ...over,
  };
}

describe('createNotificationCoalescer', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('delivers non-snapshot notifications immediately', () => {
    const deliver = vi.fn();
    const coalescer = createNotificationCoalescer(deliver);
    const n: Notification = {
    event: 'wait_state.changed',
    session_id: 'sess_1',
    wait_state: 'idle',
    hlc: HLC,
  };

    coalescer.push(n);

    expect(deliver).toHaveBeenCalledTimes(1);
    expect(deliver).toHaveBeenCalledWith(n);
    expect(vi.getTimerCount()).toBe(0);
    coalescer.dispose();
  });

  it('buffers snapshot.committed until 16ms elapses', () => {
    const deliver = vi.fn();
    const coalescer = createNotificationCoalescer(deliver);
    const n = snapshotCommitted();

    coalescer.push(n);

    expect(deliver).not.toHaveBeenCalled();
    vi.advanceTimersByTime(15);
    expect(deliver).not.toHaveBeenCalled();
    vi.advanceTimersByTime(1);
    expect(deliver).toHaveBeenCalledTimes(1);
    expect(deliver).toHaveBeenCalledWith(n);
    coalescer.dispose();
  });

  it('dedupes snapshot.committed by branch_id and hlc, keeping the last push', () => {
    const deliver = vi.fn();
    const coalescer = createNotificationCoalescer(deliver);

    coalescer.push(snapshotCommitted({ new_snap_id: 'snap_old', tx_seq: 1 }));
    coalescer.push(snapshotCommitted({ new_snap_id: 'snap_new', tx_seq: 2 }));

    vi.advanceTimersByTime(16);

    expect(deliver).toHaveBeenCalledTimes(1);
    expect(deliver).toHaveBeenCalledWith(
      snapshotCommitted({ new_snap_id: 'snap_new', tx_seq: 2 }),
    );
    coalescer.dispose();
  });

  it('flushes distinct branch_id|hlc keys together after one 16ms window', () => {
    const deliver = vi.fn();
    const coalescer = createNotificationCoalescer(deliver);

    coalescer.push(snapshotCommitted({ branch_id: 'branch_a', new_snap_id: 'snap_a' }));
    coalescer.push(
      snapshotCommitted({
        branch_id: 'branch_b',
        new_snap_id: 'snap_b',
        hlc: { wall_ms: HLC.wall_ms, counter: HLC.counter + 1 },
      }),
    );

    vi.advanceTimersByTime(16);

    expect(deliver).toHaveBeenCalledTimes(2);
    expect(deliver.mock.calls.map((c) => c[0])).toEqual([
      snapshotCommitted({ branch_id: 'branch_a', new_snap_id: 'snap_a' }),
      snapshotCommitted({
        branch_id: 'branch_b',
        new_snap_id: 'snap_b',
        hlc: { wall_ms: HLC.wall_ms, counter: HLC.counter + 1 },
      }),
    ]);
    coalescer.dispose();
  });

  it('schedules only one timer for a burst of snapshot commits', () => {
    const deliver = vi.fn();
    const coalescer = createNotificationCoalescer(deliver);

    coalescer.push(snapshotCommitted({ branch_id: 'b1', new_snap_id: 's1' }));
    coalescer.push(snapshotCommitted({ branch_id: 'b2', new_snap_id: 's2' }));
    coalescer.push(snapshotCommitted({ branch_id: 'b3', new_snap_id: 's3' }));

    expect(vi.getTimerCount()).toBe(1);
    vi.advanceTimersByTime(16);
    expect(deliver).toHaveBeenCalledTimes(3);
    coalescer.dispose();
  });

  it('dispose clears the timer and flushes pending snapshot events', () => {
    const deliver = vi.fn();
    const coalescer = createNotificationCoalescer(deliver);
    const pending = snapshotCommitted({ new_snap_id: 'snap_flush' });

    coalescer.push(pending);
    coalescer.dispose();

    expect(deliver).toHaveBeenCalledTimes(1);
    expect(deliver).toHaveBeenCalledWith(pending);
    expect(vi.getTimerCount()).toBe(0);
  });
});