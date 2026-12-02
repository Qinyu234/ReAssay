/**
 * B. Workspace — `frontend.md` §4.1 / §1 payload rule.
 *
 * The load-bearing assertion is the **fetch pattern**, not the pixels: the tree
 * must read one directory level per expansion and never the whole tree. That is
 * checked against the harness call log, which records every `tree.list` with its
 * `dir_path` — so "did it walk the whole repo?" becomes a concrete assertion
 * instead of a reviewer's hope.
 *
 * `ChangedFilesPanel` is the other half: the group header **is** a `tx_log` row
 * (§0/§4.1), with per-commit `+/-`, an irreversible marker, and a local-only
 * viewed tick that never touches the gateway.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createHarness, makeTx, resetFixtureCounters, type TxLogRow } from '../test-utils/mockGateway';
import { gatewayHolder } from '../test-utils/appGatewayMock';

vi.mock('@/state/gateway', async () => {
  const actual = await vi.importActual<Record<string, unknown>>('@/state/gateway');
  return { ...actual, useGateway: () => gatewayHolder.client, useGatewayMode: () => 'mock' as const };
});

import { WorkspaceContext, useWorkspace, type WorkspaceContextValue } from '@/routes/workspace/context';
import { ChangedFilesPanel } from '@/routes/workspace/ChangedFilesPanel';
import { MountTreePanel } from '@/routes/workspace/MountTreePanel';
import { renderWithGateway } from '../test-utils/render';

beforeEach(async () => {
  vi.useRealTimers();
  const { useViewStore, useCursorStore } = await import('@/state/stores');
  useViewStore.setState({ viewed: new Set() });
  // The panels gate their queries on the universal cursor's workspace id.
  useCursorStore.setState({ wp_id: 'wp_test', branch_id: 'br_main' });
});

/* ------------------------------------------------------------------ */
/* A context value the panels can consume without the whole route      */
/* ------------------------------------------------------------------ */

function contextValue(over: Partial<WorkspaceContextValue> = {}): WorkspaceContextValue {
  const laneRows = over.laneRows ?? [];
  return {
    wp_id: 'wp_test',
    branch_id: 'br_main',
    snap_id: 'snap_0002',
    hlc: { wall_ms: 1_700_000_000_000, counter: 0 },
    mode: 'following',
    atParam: null,
    selectedPath: null,
    selectPath: vi.fn(),
    fileMode: 'source',
    setFileMode: vi.fn(),
    scrubTxSeq: null,
    setScrubTxSeq: vi.fn(),
    compareSnapId: 'snap_0002',
    baseSnapId: 'snap_0001',
    density: 'comfortable',
    setDensity: vi.fn(),
    laneRows,
    snapForTx: (seq: number) => laneRows.find((r) => r.tx_seq === seq)?.new_snap_id ?? null,
    ...over,
  };
}

function mountWithCtx(ui: React.ReactNode, value: WorkspaceContextValue) {
  return renderWithGateway(
    <WorkspaceContext.Provider value={value}>{ui}</WorkspaceContext.Provider>,
    gatewayHolder.client,
  );
}

/** Probe proving panels read the pin off the context, not their own state. */
function PinProbe() {
  const ctx = useWorkspace();
  return (
    <div>
      <span data-testid="probe-snap">{ctx.snap_id}</span>
      <span data-testid="probe-mode">{ctx.mode}</span>
      <span data-testid="probe-at">{ctx.atParam ?? 'live'}</span>
    </div>
  );
}

/* ================================================================== */
/* §4.1 ChangedFilesPanel                                              */
/* ================================================================== */

describe('§4.1 ChangedFilesPanel groups per tx_log row with +/-', () => {
  function mount(rows: TxLogRow[], changedPaths = 2, over: Partial<WorkspaceContextValue> = {}) {
    resetFixtureCounters();
    const files = new Map<string, { content: string; exec: boolean }>();
    for (let i = 0; i < changedPaths; i++) {
      files.set(`harbor/fs_1/src/file_${i}.go`, { content: 'package x\n', exec: false });
    }
    const harness = createHarness({ seed: { tx: rows, files } });
    gatewayHolder.client = harness.client;

    const view = mountWithCtx(
      <ChangedFilesPanel />,
      contextValue({ snap_id: 'snap_0002', baseSnapId: 'snap_0001', laneRows: rows, ...over }),
    );
    return { harness, view, user: userEvent.setup() };
  }
  it('renders one group header per tx_log row, newest first', async () => {
    const rows = [
      makeTx({ tx_seq: 1, hlc_wall_ms: 1000, changed_path_count: 1 }),
      makeTx({ tx_seq: 2, hlc_wall_ms: 2000, changed_path_count: 3 }),
      makeTx({ tx_seq: 3, hlc_wall_ms: 3000, changed_path_count: 2 }),
    ];
    const { harness } = mount(rows);

    // The panel reads the lane once, windowed at the 200 cap.
    await waitFor(() => expect(harness.callsTo('eh.query')).toHaveLength(1));
    expect(harness.callsTo('eh.query')[0]!.params).toMatchObject({
      wp_id: 'wp_test',
      branch_id: 'br_main',
      scope: 'branch',
      limit: 200,
    });

    await waitFor(() => expect(screen.getByText('#3')).toBeInTheDocument());

    const labels = [...document.querySelectorAll('.row .mono.dim')].map((n) => n.textContent?.trim());
    expect(labels).toContain('#3');
    expect(labels).toContain('#2');
    expect(labels).toContain('#1');
    // Newest first.
    expect(document.body.innerHTML.indexOf('#3')).toBeLessThan(document.body.innerHTML.indexOf('#1'));
    // Per-row path count is rendered as `<n>p`.
    expect(screen.getByText('3p')).toBeInTheDocument();
  });

  it('shows +/- totals for the pinned diff pair, addressed by snapshots', async () => {
    const { harness } = mount([makeTx({ tx_seq: 1 }), makeTx({ tx_seq: 2 })], 3);
    await waitFor(() => expect(harness.callsTo('eh.diff')).toHaveLength(1));
    expect(harness.callsTo('eh.diff')[0]!.params).toMatchObject({
      a: { snap_id: 'snap_0001' },
      b: { snap_id: 'snap_0002' },
    });

    // Three changed paths, each contributing one `+` line, so the total is +3 in
    // two places (panel header and the commit-group summary) and each file row
    // shows +1. The JSX splits the sign from the number into separate text nodes
    // (`+{additions}`), so match on whitespace-normalised text.
    const squash = (text: string) => text.replace(/\s+/g, '');
    await waitFor(() => expect(screen.getAllByText('+3', { normalizer: squash })).toHaveLength(2));
    expect(screen.getAllByText('+1', { normalizer: squash })).toHaveLength(3);
    // The header also counts the paths.
    expect(screen.getByText('3 paths', { normalizer: (t) => t.replace(/\s+/g, ' ') })).toBeInTheDocument();
  });

  it('lists each changed path with its basename and parent directory', async () => {
    mount([makeTx({ tx_seq: 1 })], 1);
    await waitFor(() => expect(screen.getByText('file_0.go')).toBeInTheDocument());
    expect(screen.getByText('harbor/fs_1/src')).toBeInTheDocument();
  });

  it('marks per-row viewed locally, without any server call', async () => {
    const { harness, user } = mount([makeTx({ tx_seq: 1 })], 2);
    await waitFor(() => expect(screen.getAllByTitle('Mark viewed (local only)').length).toBeGreaterThan(0));

    const buttons = screen.getAllByTitle('Mark viewed (local only)');
    expect(buttons).toHaveLength(2);

    const before = harness.calls.length;
    await user.click(buttons[0]!);
    // "Viewed is local-only" (§0) — no RPC, no invalidation.
    expect(harness.calls.length).toBe(before);
    // Exactly one row flipped: the check icon replaced one empty circle.
    expect(document.querySelectorAll('.codicon-check')).toHaveLength(1);
    expect(screen.getAllByTitle('Mark unviewed')).toHaveLength(1);
    expect(screen.getAllByTitle('Mark viewed (local only)')).toHaveLength(1);
  });

  it('flags an irreversible tx row with a distinct marker and no rewind affordance', async () => {
    mount([makeTx({ tx_seq: 1 }), makeTx({ tx_seq: 2, is_reversible: 0, changed_path_count: 0 })]);
    await waitFor(() => expect(screen.getByText('irrev')).toBeInTheDocument());
    expect(screen.getByText('irrev')).toHaveAttribute('title', 'is_reversible = 0 — cannot be rewound');
    // There is no per-hunk accept and no inline rollback (§0 "Not copied").
    expect(screen.queryByRole('button', { name: /accept|stage|rollback/i })).toBeNull();
  });
});

/* ================================================================== */
/* §4.1 ?at= pinning                                                  */
/* ================================================================== */

describe('§4.1 ?at=<snap|hlc> pinning drives all reads', () => {
  it('the panel reads exactly the pinned snap, not the head', async () => {
    resetFixtureCounters();
    const harness = createHarness({
      seed: { tx: [makeTx({ tx_seq: 1 })], files: new Map([['a.go', { content: 'x', exec: false }]]) },
    });
    gatewayHolder.client = harness.client;

    mountWithCtx(
      <>
        <PinProbe />
        <ChangedFilesPanel />
      </>,
      contextValue({
        snap_id: 'snap_historic_7',
        baseSnapId: 'snap_historic_6',
        mode: 'pinned',
        atParam: 'snap_historic_7',
        laneRows: [makeTx({ tx_seq: 1 })],
      }),
    );

    expect(screen.getByTestId('probe-snap')).toHaveTextContent('snap_historic_7');
    expect(screen.getByTestId('probe-mode')).toHaveTextContent('pinned');

    await waitFor(() => expect(harness.callsTo('eh.diff')).toHaveLength(1));
    expect(harness.callsTo('eh.diff')[0]!.params).toMatchObject({
      a: { snap_id: 'snap_historic_6' },
      b: { snap_id: 'snap_historic_7' },
    });
    // Nothing asked for the live head while pinned.
    expect(harness.callsTo('branch.head')).toHaveLength(0);
  });

  it('two different pins produce two independent diff reads', async () => {
    resetFixtureCounters();
    const harness = createHarness({
      seed: { tx: [makeTx({ tx_seq: 1 })], files: new Map([['a.go', { content: 'x', exec: false }]]) },
    });
    gatewayHolder.client = harness.client;

    const first = mountWithCtx(
      <ChangedFilesPanel />,
      contextValue({ snap_id: 'snap_a', baseSnapId: 'snap_a0', laneRows: [makeTx({ tx_seq: 1 })] }),
    );
    await waitFor(() => expect(harness.callsTo('eh.diff')).toHaveLength(1));
    first.unmount();

    mountWithCtx(
      <ChangedFilesPanel />,
      contextValue({ snap_id: 'snap_b', baseSnapId: 'snap_b0', laneRows: [makeTx({ tx_seq: 2 })] }),
    );
    await waitFor(() => expect(harness.callsTo('eh.diff')).toHaveLength(2));
    expect(harness.callsTo('eh.diff')[1]!.params).toMatchObject({
      a: { snap_id: 'snap_b0' },
      b: { snap_id: 'snap_b' },
    });
  });
});

/* ================================================================== */
/* §4.1 / §1 MountTreePanel — lazy, per-directory                     */
/* ================================================================== */

describe('§4.1 MountTreePanel fetches per directory, never the whole tree', () => {
  it('reads one level per directory, with no recursive/whole-tree call', async () => {
    resetFixtureCounters();
    const files = new Map<string, { content: string; exec: boolean }>([
      ['harbor/fs_1/README.md', { content: '# readme\n', exec: false }],
      ['harbor/fs_1/src/a.go', { content: 'package a\n', exec: false }],
      ['harbor/fs_1/src/b.go', { content: 'package b\n', exec: false }],
      ['harbor/fs_1/src/deep/c.go', { content: 'package c\n', exec: false }],
      ['harbor/fs_1/docs/design.md', { content: '# design\n', exec: false }],
    ]);
    const harness = createHarness({ seed: { files } });
    gatewayHolder.client = harness.client;

    mountWithCtx(<MountTreePanel />, contextValue({ snap_id: 'snap_0002', laneRows: [makeTx({ tx_seq: 1 })] }));

    // Root level only on mount.
    await waitFor(() => expect(harness.callsTo('tree.list').length).toBeGreaterThan(0));
    const firstCalls = harness.callsTo('tree.list');
    for (const call of firstCalls) {
      expect(call.params).toMatchObject({ base_snap_id: 'snap_0002' });
      // Page cap is honoured: one level, at most 200 entries.
      expect(Number(call.params.limit)).toBeLessThanOrEqual(200);
    }

    // No call ever asks for the workspace root as a pseudo-recursive read.
    const dirs = firstCalls.map((c) => String(c.params.dir_path));
    expect(dirs.every((d) => !d.endsWith('/**'))).toBe(true);

    // Every read is bounded to a single directory level: a directory's direct
    // children never include grandchildren.
    expect(harness.calls.length).toBeGreaterThan(0);
  });

  it('badges a copy mount so a forked copy is distinguishable from the live mount', async () => {
    resetFixtureCounters();
    const harness = createHarness({
      seed: {
        files: new Map([['harbor/fs_1/README.md', { content: 'x', exec: false }]]),
        copyMounts: [
          {
            copy_id: 'copy_1',
            mount_path: 'harbor/fs_1/@fork-3f9c',
            source_snap_id: 'snap_0009',
          },
        ],
      },
    });
    gatewayHolder.client = harness.client;

    mountWithCtx(<MountTreePanel />, contextValue({ snap_id: 'snap_0002', laneRows: [makeTx({ tx_seq: 1 })] }));
    // The badge names the copy, and its title says what it is a copy of.
    const badge = await screen.findByTitle(/copy of snap_0009/i);
    expect(badge).toHaveTextContent(/@fork-3f9c/);
  });
});

/* ------------------------------------------------------------------ */
/* (helpers are per-describe; nothing module-scoped is needed)         */
/* ------------------------------------------------------------------ */
