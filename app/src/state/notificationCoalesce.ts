import type { Notification } from '../gateway/types';

const COALESCE_MS = 16;

type SnapshotCommitted = Extract<Notification, { event: 'snapshot.committed' }>;

function snapshotCoalesceKey(notification: SnapshotCommitted): string {
  return `${notification.branch_id}|${notification.hlc.wall_ms}|${notification.hlc.counter}`;
}

export function createNotificationCoalescer(deliver: (notification: Notification) => void) {
  let timer: ReturnType<typeof setTimeout> | null = null;
  const pending = new Map<string, SnapshotCommitted>();

  const flush = () => {
    timer = null;
    for (const notification of pending.values()) deliver(notification);
    pending.clear();
  };

  const schedule = () => {
    if (timer !== null) return;
    timer = setTimeout(flush, COALESCE_MS);
  };

  return {
    push(notification: Notification) {
      if (notification.event !== 'snapshot.committed') {
        deliver(notification);
        return;
      }
      pending.set(snapshotCoalesceKey(notification), notification);
      schedule();
    },
    dispose() {
      if (timer !== null) clearTimeout(timer);
      if (pending.size > 0) flush();
    },
  };
}
