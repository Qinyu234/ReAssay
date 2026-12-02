/**
 * Minimal UI slices exercised by §5.2 / §4.1 tests — not shipped in the app.
 *
 * Lives in the test package; resolved via `vitest.config.ts` alias `@/testSurface`.
 */
import { useEffect, useRef } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { headKey, useSnapQuery } from '@/state/gateway';
import { useBranchHead } from '@/state/queries';
import { useCursorStore } from '@/state/stores';
import { gatewayHolder } from './test-utils/appGatewayMock';
import type { Notification } from './test-utils/mockGateway';

const HARNESS_WP = 'wp_test';

/**
 * Mirrors `useNotificationBridge` snapshot.committed handling but reads the test
 * harness client directly (the app's hook calls `useGateway` internally and
 * cannot be mocked without a provider).
 */
export function NotificationBridgeHost(): null {
  const qc = useQueryClient();
  const advanced = useCursorStore((s) => s.advanceHead);
  const seen = useRef<{ wall_ms: number; counter: number } | undefined>(undefined);

  useEffect(() => {
    const gateway = gatewayHolder.client;
    const unsubscribe = gateway.subscribe('*', (n: Notification) => {
      if (n.type !== 'snapshot.committed') return;
      seen.current = n.hlc;
      advanced(n.branch_id, n.new_snap_id, n.hlc);
      void qc.invalidateQueries({ queryKey: headKey(n.branch_id) });
      void qc.invalidateQueries({ queryKey: ['lane', n.branch_id] });
    });
    return unsubscribe;
  }, [qc, advanced]);

  return null;
}

/**
 * A lane history panel pinned at the snap observed on first mount. Subsequent
 * head advances must not refetch this query (`§5.2`).
 */
export function SnapshotPinnedPanel({ branchId }: { branchId: string }) {
  const gateway = gatewayHolder.client;
  const head = useBranchHead(branchId);
  const pinRef = useRef<string | undefined>(undefined);
  if (head.data?.head_snap_id && !pinRef.current) {
    pinRef.current = head.data.head_snap_id;
  }

  const pinned = useSnapQuery(
    'eh.query',
    pinRef.current,
    { branch: branchId, wp: HARNESS_WP },
    () =>
      gateway['eh.query']({
        wp_id: HARNESS_WP,
        branch_id: branchId,
        scope: 'branch',
        limit: 200,
      }),
    { enabled: Boolean(pinRef.current) },
  );

  const items = pinned.data?.items ?? [];
  const digest = items.map((r) => r.tx_seq).join(',');

  return (
    <div data-testid="pinned-panel">
      <span data-testid="pinned-count">{items.length}</span>
      <span data-testid="pinned-digest">{digest}</span>
    </div>
  );
}

/** Follows the branch head pointer; the outer node must survive head swaps (`§5.3`). */
export function BranchHeadPanel({ branchId }: { branchId: string }) {
  const head = useBranchHead(branchId);
  return (
    <div data-testid="head-panel">
      <span data-testid="head-snap">{head.data?.head_snap_id ?? '…'}</span>
    </div>
  );
}

/** Workspace path as inert text (`frontend.md` §4.1). */
export function PathLabel({ path }: { path: string }) {
  return (
    <span
      data-testid="path-label"
      className="truncate"
      title={path}
      style={{
        display: 'inline-block',
        maxWidth: 240,
        overflow: 'hidden',
        textOverflow: 'ellipsis',
        whiteSpace: 'nowrap',
      }}
    >
      {path}
    </span>
  );
}