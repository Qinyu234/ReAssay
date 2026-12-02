/**
 * Gateway provider + query conventions.
 *
 * Rules encoded here, not repeated per-panel (`frontend.md` §5):
 *  - snapshot-pinned reads are keyed `['eh', op, snap_id, args]` and never
 *    invalidated (immutable), only garbage-collected — and every such read is
 *    run through the coherence guard, which turns a same-key/different-body
 *    observation into a hard error (§5.1);
 *  - branch-head reads are keyed `['head', branch_id]` and refetched on
 *    `snapshot.committed`;
 *  - context pages are append-only: `seq > maxKnown` is fetched, the prefix is
 *    never refetched;
 *  - `keepPreviousData`-style swaps everywhere so a live update can never
 *    unmount a panel or flicker to a skeleton.
 */

import {
  QueryClient,
  QueryClientProvider,
  useQuery,
  useQueryClient,
  type UseQueryOptions,
} from '@tanstack/react-query';
import { createContext, useContext, useEffect, useRef, type ReactNode } from 'react';
import { MockGateway } from '../gateway/MockGateway';
import { HttpGateway } from '../gateway/HttpGateway';
import type { GatewayClient } from '../gateway/client';
import { resolveRpcBaseUrl } from '../gateway/rpcTransport';
import { setAdminToken } from './adminToken';
import type { Hlc, Notification, NotificationFilter } from '../gateway/types';
import { observeSnapshotRead, snapshotKeyLabel } from './coherence';
import { useCursorStore } from './stores';
import { useDriftStore } from './drift';
import { createNotificationCoalescer } from './notificationCoalesce';
import { useStreamStore } from './stream';

/* ------------------------------------------------------------------ */
/* Client selection                                                    */
/* ------------------------------------------------------------------ */

interface GatewayContextValue {
  client: GatewayClient;
  mode: 'mock' | 'live';
}

const GatewayContext = createContext<GatewayContextValue | null>(null);

/**
 * The SPA is built against the mock.
 *
 * The instance is a **module-level singleton**, not a `useMemo` value: the mock
 * owns a timer-driven simulation and a listener set, and React 18's StrictMode
 * double-mounts providers in development. Creating it inside the component would
 * start one simulation, dispose it, and start another whose timers had already
 * fired into the void — the live stream would silently never arrive.
 *
 * When `VITE_REASSAY_RPC` is set (e.g. `http://127.0.0.1:7780`), the live
 * `HttpGateway` is used; otherwise the mock singleton boots unchanged.
 */
let clientSingleton: GatewayContextValue | null = null;

function createClient(): GatewayContextValue {
  if (!clientSingleton) {
    const liveBase = resolveRpcBaseUrl();
    if (liveBase) {
      clientSingleton = { client: new HttpGateway(liveBase), mode: 'live' };
    } else {
      clientSingleton = { client: new MockGateway({ liveSimulation: true }), mode: 'mock' };
    }
  }
  return clientSingleton;
}

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: Infinity, // immutable server facts; head pointers opt out explicitly
      gcTime: 30 * 60 * 1000,
      refetchOnWindowFocus: false,
      retry: 0,
      placeholderData: <T,>(previous: T | undefined) => previous, // keepPreviousData (v5)
    },
  },
});

export function GatewayProvider({ children }: { children: ReactNode }) {
  // Stable singleton: the mock's simulation must not be recreated per mount.
  const value = createClient();
  useEffect(() => {
    let cancelled = false;
    void (async () => {
      try {
        const hs = await value.client.handshake();
        if (!cancelled) setAdminToken(hs.admin_token);
      } catch {
        if (!cancelled) setAdminToken(undefined);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [value]);
  return (
    <GatewayContext.Provider value={value}>
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    </GatewayContext.Provider>
  );
}

export function useGateway(): GatewayClient {
  const ctx = useContext(GatewayContext);
  if (!ctx) throw new Error('useGateway must be used inside <GatewayProvider>');
  return ctx.client;
}

export function useGatewayMode(): 'mock' | 'live' {
  const ctx = useContext(GatewayContext);
  if (!ctx) throw new Error('useGatewayMode must be used inside <GatewayProvider>');
  return ctx.mode;
}

/* ------------------------------------------------------------------ */
/* Snapshot-pinned reads                                              */
/* ------------------------------------------------------------------ */

/** Key for a read pinned to an immutable snapshot. Never invalidated. */
export function snapKey(op: string, snapId: string, args?: unknown) {
  return ['eh', op, snapId, args ?? null] as const;
}

/** Key for a branch head pointer — the one mutable thing. */
export function headKey(branchId: string) {
  return ['head', branchId] as const;
}

/**
 * A snapshot-pinned query with the coherence guard attached.
 *
 * `staleTime: Infinity` and no invalidation path, because the result cannot
 * change. If it *does* change anyway, `observeSnapshotRead` raises the hard
 * error rather than letting a rewrite pass as a normal cache update.
 */
export function useSnapQuery<T>(
  op: string,
  snapId: string | undefined,
  args: unknown,
  fetcher: () => Promise<T>,
  options?: Omit<UseQueryOptions<T>, 'queryKey' | 'queryFn'>,
) {
  const enabled = Boolean(snapId) && (options?.enabled ?? true);
  const label = snapId ? snapshotKeyLabel(op, snapId, args) : '';

  const query = useQuery<T>({
    queryKey: snapKey(op, snapId ?? 'none', args),
    queryFn: async () => {
      const body = await fetcher();
      // Guard is called with the resolved body, so a re-read is a no-op and a
      // rewrite is fatal (§5.1).
      observeSnapshotRead(label, body);
      return body;
    },
    enabled,
    staleTime: Infinity,
    ...options,
  });

  return query;
}

/* ------------------------------------------------------------------ */
/* Head pointer + notification wiring                                  */
/* ------------------------------------------------------------------ */

/**
 * Subscribes to the notification pipe once, at the shell, and routes each event
 * to the narrowest possible cache write (`frontend.md` §5.2):
 *
 *  - `snapshot.committed` → advance the head pointer + bump the live token. No
 *    snapshot-keyed cache is touched.
 *  - `context.event_appended` → **hold** the stream buffer (§8.1) and invalidate
 *    only that context's tail page; the committed event, when it arrives, is
 *    reconciled against the held buffer by the consumer.
 *  - `stream.delta` → the ephemeral buffer, never the query cache.
 *  - `session.changed` / `wait_state.changed` → that session row only.
 */
export function useNotificationBridge(): void {
  const gateway = useGateway();
  const qc = useQueryClient();
  const advanced = useCursorStore((s) => s.advanceHead);
  const seen = useRef<Hlc | undefined>(undefined);

  useEffect(() => {
    const handle = (n: Notification) => {
      const stream = useStreamStore.getState();
      switch (n.event) {
        case 'snapshot.committed': {
          seen.current = n.hlc;
          advanced(n.branch_id, n.new_snap_id, n.hlc);
          void qc.invalidateQueries({ queryKey: headKey(n.branch_id) });
          void qc.invalidateQueries({ queryKey: ['lane', n.branch_id] });
          break;
        }
        case 'context.event_appended': {
          // Phase 1 of hold/compare/flag: retain the buffer, show `committing…`.
          stream.hold(n.context_id, n.turn_id);
          void qc.invalidateQueries({ queryKey: ['context', n.context_id] });
          break;
        }
        case 'stream.delta': {
          stream.push({
            context_id: n.context_id,
            turn_id: n.turn_id,
            call_id: n.call_id,
            block_index: n.block_index,
            delta: n.delta,
          });
          break;
        }
        case 'session.changed':
        case 'wait_state.changed': {
          void qc.invalidateQueries({ queryKey: ['session', n.session_id] });
          void qc.invalidateQueries({ queryKey: ['sessions'] });
          break;
        }
        case 'span.opened':
        case 'span.closed': {
          if (n.session_id) void qc.invalidateQueries({ queryKey: ['trace', n.session_id] });
          break;
        }
        case 'approval.requested': {
          void qc.invalidateQueries({ queryKey: ['approvals'] });
          void qc.invalidateQueries({ queryKey: ['session', n.session_id] });
          break;
        }
        case 'drift.reconciled': {
          useDriftStore.getState().noteReconciled(n.wp_id, n.hlc);
          void qc.invalidateQueries({ queryKey: ['drift', n.wp_id] });
          break;
        }
      }
    };
    const coalescer = createNotificationCoalescer(handle);
    const unsubscribe = gateway.subscribe(
      '*',
      (notification) => coalescer.push(notification),
      seen.current ? { hlc: seen.current } : undefined,
    );
    return () => {
      unsubscribe();
      coalescer.dispose();
    };
  }, [gateway, qc, advanced]);
}

/* ------------------------------------------------------------------ */
/* Notification filter helper                                          */
/* ------------------------------------------------------------------ */

/** Subscribe to a subset of notifications from a component. */
export function useNotifications(
  events: NotificationFilter[] | '*',
  handler: (n: Notification) => void,
): void {
  const gateway = useGateway();
  const ref = useRef(handler);
  ref.current = handler;
  useEffect(() => {
    return gateway.subscribe(events, (n) => ref.current(n));
  }, [gateway, events]);
}
