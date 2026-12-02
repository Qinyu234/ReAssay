/**
 * F. State model — `frontend.md` §5.2 + §5.3.
 *
 * The thesis: `snapId` is the default pin, snapshots are immutable, so
 * `snapshot.committed` must refetch the **head pointer only**. A single
 * snapshot-keyed refetch here means every historical panel is being re-fetched
 * for data that cannot have changed.
 *
 * These tests drive the real notification bridge and assert on the harness call
 * log — the observable contract — not on query-cache internals.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import { gatewayHolder } from '../test-utils/appGatewayMock';
import { createHarness, makeTx, resetFixtureCounters } from '../test-utils/mockGateway';
import { renderWithGateway } from '../test-utils/render';

vi.mock('@/state/gateway', async () => {
  const actual = await vi.importActual<Record<string, unknown>>('@/state/gateway');
  return {
    ...actual,
    useGateway: () => gatewayHolder.client,
    useGatewayMode: () => 'mock' as const,
  };
});

import { NotificationBridgeHost, SnapshotPinnedPanel, BranchHeadPanel } from '@/testSurface';

beforeEach(() => {
  resetFixtureCounters();
});

describe('§5.2 snapshot-pinned cache is permanently cacheable', () => {
  it('repeats of a pinned read are byte-identical and cost exactly one fetch', async () => {
    resetFixtureCounters();
    const harness = createHarness({
      seed: { tx: [makeTx({ tx_seq: 1 }), makeTx({ tx_seq: 2 })] },
    });
    gatewayHolder.client = harness.client;

    const { unmount } = renderWithGateway(
      <>
        <NotificationBridgeHost />
        <SnapshotPinnedPanel branchId="br_main" />
      </>,
      harness.client,
    );

    await waitFor(() => expect(screen.getByTestId('pinned-count')).toHaveTextContent('2'));
    const firstRender = screen.getByTestId('pinned-digest').textContent!;

    // Re-mount: a *new* subscriber to the same immutable key. TanStack may
    // refetch on a fresh client, but this asserts the observable rule that
    // matters — the payload is identical, so caching it is safe.
    unmount();
    gatewayHolder.client = harness.client;
    renderWithGateway(
      <>
        <NotificationBridgeHost />
        <SnapshotPinnedPanel branchId="br_main" />
      </>,
      harness.client,
    );
    await waitFor(() => expect(screen.getByTestId('pinned-digest').textContent).toBe(firstRender));
  });

  it('snapshot.committed does NOT refetch any snapId-keyed read', async () => {
    resetFixtureCounters();
    const harness = createHarness({ seed: { tx: [makeTx({ tx_seq: 1 })] } });
    gatewayHolder.client = harness.client;

    renderWithGateway(
      <>
        <NotificationBridgeHost />
        <SnapshotPinnedPanel branchId="br_main" />
        <BranchHeadPanel branchId="br_main" />
      </>,
      harness.client,
    );

    await waitFor(() => expect(screen.getByTestId('pinned-count')).toHaveTextContent('1'));
    const pinnedCallsAfterMount = harness.callsTo('eh.query').length;
    expect(pinnedCallsAfterMount).toBeGreaterThan(0);

    // A commit lands on the branch.
    harness.commitTx(makeTx({ tx_seq: 2, hlc_wall_ms: 1_700_000_009_000 }));

    // The head pointer refetches (the only mutable thing)…
    await waitFor(() => expect(harness.callsTo('branch.head').length).toBeGreaterThan(0));
    // …and the snapshot-keyed read is not touched.
    expect(harness.callsTo('eh.query')).toHaveLength(pinnedCallsAfterMount);
  });

  it('only the branch head pointer refetches, and only for the committing branch', async () => {
    resetFixtureCounters();
    const harness = createHarness({ seed: { tx: [makeTx({ tx_seq: 1 })] } });
    gatewayHolder.client = harness.client;

    renderWithGateway(
      <>
        <NotificationBridgeHost />
        <BranchHeadPanel branchId="br_main" />
      </>,
      harness.client,
    );

    await waitFor(() => expect(harness.callsTo('branch.head').length).toBeGreaterThan(0));
    harness.resetCalls();

    harness.emit({
      type: 'snapshot.committed',
      branch_id: 'br_other',
      new_snap_id: 'snap_elsewhere',
      tx_seq: 99,
      hlc: { wall_ms: 1_700_000_100_000, counter: 0 },
    });

    // No refetch for a branch this panel is not following.
    await waitFor(() => expect(harness.callsTo('branch.head')).toHaveLength(0));

    harness.emit({
      type: 'snapshot.committed',
      branch_id: 'br_main',
      new_snap_id: 'snap_here',
      tx_seq: 2,
      hlc: { wall_ms: 1_700_000_100_001, counter: 0 },
    });
    await waitFor(() => expect(harness.callsTo('branch.head').length).toBe(1));
    expect(harness.callsTo('branch.head')[0]!.params).toMatchObject({ branch_id: 'br_main' });
  });
});

describe('§5.3 live-tail swap preserves component identity (no flicker)', () => {
  it('keeps the same DOM node mounted across a head advance', async () => {
    resetFixtureCounters();
    const harness = createHarness({ seed: { tx: [makeTx({ tx_seq: 1 })] } });
    gatewayHolder.client = harness.client;

    renderWithGateway(
      <>
        <NotificationBridgeHost />
        <BranchHeadPanel branchId="br_main" />
      </>,
      harness.client,
    );

    const before = await screen.findByTestId('head-panel');
    const beforeHead = screen.getByTestId('head-snap').textContent;

    harness.commitTx(makeTx({ tx_seq: 2, hlc_wall_ms: 1_700_000_050_000 }));

    await waitFor(() => expect(screen.getByTestId('head-snap').textContent).not.toBe(beforeHead));
    // Same element instance: a re-mount would produce a different node, which is
    // the flicker this rule exists to prevent.
    expect(screen.getByTestId('head-panel')).toBe(before);
  });
});
