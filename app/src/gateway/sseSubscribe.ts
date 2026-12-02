/**
 * SSE notification pipe via `fetch` + `ReadableStream` (`frontend.md` §2; never `EventSource`).
 *
 * Wire shape from `gateway` is `{ id, name, data }`; the SPA listens for flat
 * `Notification` (`{ event, ...payload }`). Reconnect sends `last_seen: { hlc?, seq? }`
 * per `api_contract.md` §2 and keeps a stream-offset for `Last-Event-ID`.
 */

import type { Hlc, Notification, NotificationFilter } from './types';
import { getAdminToken } from '../state/adminToken';

const MAX_BACKOFF_MS = 8_000;
const BASE_BACKOFF_MS = 400;

type WireFrame = {
  id?: number;
  name?: string;
  data?: Record<string, unknown> | null;
  event?: string;
};

export function subscribeSse(
  baseUrl: string,
  events: NotificationFilter[] | '*',
  listener: (n: Notification) => void,
  lastSeen?: { hlc?: Hlc; seq?: number },
): () => void {
  const controller = new AbortController();
  let disposed = false;
  let cursor = { ...lastSeen };
  let lastEventId: number | undefined;
  let attempt = 0;

  const wanted =
    events === '*'
      ? null
      : new Set<NotificationFilter>(events);

  const sleep = (ms: number) =>
    new Promise<void>((resolve) => {
      const timer = window.setTimeout(resolve, ms);
      controller.signal.addEventListener(
        'abort',
        () => {
          window.clearTimeout(timer);
          resolve();
        },
        { once: true },
      );
    });

  const run = async () => {
    while (!disposed) {
      const headers: Record<string, string> = { Accept: 'text/event-stream' };
      const admin = getAdminToken();
      if (admin) headers.Authorization = `Bearer ${admin}`;
      if (lastEventId !== undefined) headers['Last-Event-ID'] = String(lastEventId);

      const url = new URL(`${baseUrl}/rpc/events`);
      if (cursor.hlc || cursor.seq !== undefined) {
        const payload: { hlc?: Hlc; seq?: number } = {};
        if (cursor.hlc) payload.hlc = cursor.hlc;
        if (cursor.seq !== undefined) payload.seq = cursor.seq;
        url.searchParams.set('last_seen', JSON.stringify(payload));
      }

      let sawFrames = false;
      try {
        const response = await fetch(url, { headers, signal: controller.signal });
        if (!response.ok || !response.body) {
          throw new Error(`sse status ${response.status}`);
        }
        attempt = 0;
        const reader = response.body.getReader();
        const decoder = new TextDecoder();
        let buffer = '';

        while (!disposed) {
          const { value, done } = await reader.read();
          if (done) break;
          buffer += decoder.decode(value, { stream: true });
          const parts = buffer.split('\n\n');
          buffer = parts.pop() ?? '';
          for (const block of parts) {
            const notification = parseSseBlock(block);
            if (!notification) continue;
            sawFrames = true;
            if (typeof notification.__streamId === 'number') {
              lastEventId = notification.__streamId;
            }
            advanceCursor(cursor, notification);
            const { __streamId: _drop, ...flat } = notification;
            if (!wanted || wanted.has(flat.event) || wanted.has('*')) {
              listener(flat as Notification);
            }
          }
        }
      } catch (err) {
        if (disposed || (err instanceof DOMException && err.name === 'AbortError')) return;
      }

      if (disposed) return;
      // Empty / failed streams back off; successful frames reset attempt above.
      if (!sawFrames) attempt += 1;
      const delay = Math.min(MAX_BACKOFF_MS, BASE_BACKOFF_MS * 2 ** Math.min(attempt, 4));
      await sleep(delay);
    }
  };

  void run();

  return () => {
    disposed = true;
    controller.abort();
  };
}

function parseSseBlock(block: string): (Notification & { __streamId?: number }) | null {
  let id: number | undefined;
  let eventName: string | undefined;
  let dataRaw = '';
  for (const line of block.split('\n')) {
    if (line.startsWith('id:')) {
      const n = Number(line.slice(3).trim());
      if (Number.isFinite(n)) id = n;
    } else if (line.startsWith('event:')) {
      eventName = line.slice(6).trim();
    } else if (line.startsWith('data:')) {
      dataRaw += (dataRaw ? '\n' : '') + line.slice(5).trim();
    }
  }
  if (!dataRaw) return null;
  if (eventName === 'replay.gap') {
    // Contract recovery is re-query; surface nothing as a Notification.
    return null;
  }
  try {
    const parsed = JSON.parse(dataRaw) as WireFrame;
    const name = parsed.name ?? parsed.event ?? eventName;
    if (!name || name === 'replay.gap') return null;
    const payload =
      parsed.data && typeof parsed.data === 'object' && !Array.isArray(parsed.data)
        ? parsed.data
        : parsed.event
          ? omitKeys(parsed, ['id', 'name', 'data', 'event'])
          : {};
    return {
      event: name,
      ...payload,
      ...(id !== undefined ? { __streamId: id } : {}),
    } as Notification & { __streamId?: number };
  } catch {
    return null;
  }
}

function advanceCursor(
  cursor: { hlc?: Hlc; seq?: number },
  n: Notification & { __streamId?: number },
): void {
  const hlc =
    'hlc' in n && n.hlc
      ? n.hlc
      : 'start_hlc' in n && n.start_hlc
        ? n.start_hlc
        : undefined;
  if (hlc) {
    if (
      !cursor.hlc ||
      hlc.wall_ms > cursor.hlc.wall_ms ||
      (hlc.wall_ms === cursor.hlc.wall_ms && hlc.counter > cursor.hlc.counter)
    ) {
      cursor.hlc = hlc;
    }
  }
  if ('seq' in n && typeof n.seq === 'number') {
    cursor.seq = Math.max(cursor.seq ?? 0, n.seq);
  }
}

function omitKeys<T extends Record<string, unknown>>(obj: T, keys: string[]): Record<string, unknown> {
  const out: Record<string, unknown> = {};
  for (const [k, v] of Object.entries(obj)) {
    if (!keys.includes(k)) out[k] = v;
  }
  return out;
}
