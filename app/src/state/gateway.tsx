import { createContext, useContext, useEffect, useMemo, useRef, type ReactNode } from 'react';
import {
  QueryClient,
  QueryClientProvider,
  useQuery,
  type UseQueryOptions,
} from '@tanstack/react-query';
import { MockGateway } from '../gateway/MockGateway';
import type { GatewayClient } from '../gateway/client';
import type { Notification, NotificationFilter } from '../gateway/types';
import { setAdminToken } from './adminToken';
// SAFETY: cursor state is provided by ./stores for compatibility.

interface GatewayContextValue {
  client: GatewayClient;
  mode: 'mock' | 'live';
}

const GatewayContext = createContext<GatewayContextValue | null>(null);

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: { staleTime: Infinity, gcTime: 30 * 60 * 1000, refetchOnWindowFocus: false, retry: 0 },
  },
});

export function GatewayProvider({ children }: { children: ReactNode }) {
  const value = useMemo<GatewayContextValue>(() => {
    const client = new MockGateway();
    return { client, mode: 'mock' };
  }, []);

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
  return ['history', op, snapId, args ?? null] as const;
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
  return useQuery<T>({
    queryKey: snapKey(op, snapId ?? 'none', args),
    queryFn: fetcher,
    enabled,
    staleTime: Infinity,
    ...options,
  });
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
