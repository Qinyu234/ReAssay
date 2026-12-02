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

interface GatewayContextValue {
  client: GatewayClient;
  mode: 'mock' | 'live';
}

const GatewayContext = createContext<GatewayContextValue | null>(null);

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

export function snapKey(op: string, snapId: string, args?: unknown) {
  return ['eh', op, snapId, args ?? null] as const;
}

export function headKey(branchId: string) {
  return ['head', branchId] as const;
}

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
      observeSnapshotRead(label, body);
      return body;
    },
    enabled,
    staleTime: Infinity,
    ...options,
  });

  return query;
}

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
