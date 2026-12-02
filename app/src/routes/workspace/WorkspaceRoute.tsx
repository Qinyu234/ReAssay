/**
 * Page 1 — Workspace route (`frontend.md` §3, §4.1; build phase F1 + F2).
 *
 * Owns exactly: `{cursor, selectedPath, mode, scrub position, density}`. Every
 * value rendered by the panels below is a derived query at `snap_id`.
 *
 * URL contract: `/w/files?at=<snap_id|hlc>&path=<mount/relative>`. `?at=` is a
 * shareable address (§0), and an HLC pin is shown as such in the status bar even
 * though the resolved pin is a snapshot id.
 */

import { useQuery } from '@tanstack/react-query';
import { useCallback, useEffect, useMemo, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import type { TxLogRow } from '../../gateway/types';
import { PanelDock, type PanelSpec } from '../../shell/PanelDock';
import { StatusBar } from '../../shell/StatusBar';
import { useGateway } from '../../state/gateway';
import { useBranches, useBranchHead, useLaneHistory, useWorkspaceRoots } from '../../state/queries';
import { useCursorStore, useViewStore, formatHlc } from '../../state/stores';
import { ChangedFilesPanel } from './ChangedFilesPanel';
import { WorkspaceContext, type WorkspaceContextValue } from './context';
import { DiffPanel } from './DiffPanel';
import { DiffTimelineStrip } from './DiffTimelineStrip';
import { FileViewPanel } from './FileViewPanel';
import { DriftBanner } from './DriftBanner';
import { MountTreePanel } from './MountTreePanel';

const PANELS: PanelSpec[] = [
  { id: 'mounts', title: 'Files', component: 'mounts', group: 'left', initialWidth: 280 },
  { id: 'changes', title: 'Changes', component: 'changes', group: 'left', initialWidth: 280 },
  { id: 'file', title: 'File', component: 'file', group: 'center' },
  {
    id: 'diff',
    title: 'Analysis',
    component: 'diff',
    group: 'right',
    initialWidth: 420,
  },
  {
    id: 'timeline',
    title: 'Time',
    component: 'timeline',
    group: 'bottom',
    initialHeight: 112,
  },
];

const COMPONENTS = {
  mounts: MountTreePanel,
  changes: ChangedFilesPanel,
  timeline: DiffTimelineStrip,
  file: FileViewPanel,
  diff: DiffPanel,
};

export function WorkspaceRoute() {
  const [params, setParams] = useSearchParams();
  const gateway = useGateway();
  const cursor = useCursorStore();
  const { fileMode, setFileMode } = useViewStore();
  const [density, setDensity] = useState<'comfortable' | 'compact'>('comfortable');

  // ---- boot: resolve the default cursor once -------------------------------
  const boot = useQuery({
    queryKey: ['default-context'],
    queryFn: () => gateway.defaultContext(),
    staleTime: Infinity,
  });

  useEffect(() => {
    if (!boot.data) return;
    const at = params.get('at');
    if (at) {
      // `?at=` may be a snapshot id or an HLC pair (`<hex>.<hex>`).
      if (at.includes('.')) {
        const [wallHex, counterHex] = at.split('.');
        const hlc = { wall_ms: parseInt(wallHex, 16), counter: parseInt(counterHex, 16) };
        if (Number.isFinite(hlc.wall_ms) && Number.isFinite(hlc.counter)) {
          cursor.pinTo(boot.data.snap_id, hlc, boot.data.branch_id);
          return;
        }
      }
      cursor.pinTo(at, cursor.hlc, boot.data.branch_id);
      return;
    }
    if (cursor.wp_id !== boot.data.wp_id) {
      cursor.setWp(boot.data.wp_id);
      cursor.follow(boot.data.branch_id, boot.data.snap_id, boot.data.hlc);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [boot.data, params]);

  // ---- head pointer: the only mutable read --------------------------------
  const head = useBranchHead(cursor.branch_id || undefined);
  useEffect(() => {
    if (!head.data) return;
    cursor.advanceHead(head.data.branch_id, head.data.head_snap_id, head.data.hlc);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [head.data]);

  // ---- lane window: one query shared by SCM + timeline --------------------
  const lane = useLaneHistory(cursor.branch_id || undefined, 200);
  const laneRows: TxLogRow[] = lane.data?.items ?? [];

  const scrubTxSeq = useMemo(() => {
    const raw = params.get('tx');
    if (!raw) return null;
    const n = Number(raw);
    return Number.isFinite(n) ? n : null;
  }, [params]);

  // Resolve the scrub position to a snapshot pair (base → compare).
  const snapForTx = useCallback(
    (txSeq: number): string | null => laneRows.find((r) => r.tx_seq === txSeq)?.new_snap_id ?? null,
    [laneRows],
  );

  const compareSnapId = useMemo(() => {
    if (scrubTxSeq === null) return cursor.snap_id;
    return snapForTx(scrubTxSeq) ?? cursor.snap_id;
  }, [scrubTxSeq, snapForTx, cursor.snap_id]);

  const baseSnapId = useMemo(() => {
    if (laneRows.length === 0) return null;
    // Base = the parent of the compare commit: its `base_snap_id`.
    const compareRow = laneRows.find((r) => r.new_snap_id === compareSnapId);
    if (compareRow && compareRow.base_snap_id !== compareRow.new_snap_id) {
      return compareRow.base_snap_id;
    }
    const idx = laneRows.findIndex((r) => r.new_snap_id === compareSnapId);
    if (idx > 0) return laneRows[idx - 1].new_snap_id;
    return laneRows[0].base_snap_id;
  }, [laneRows, compareSnapId]);

  // ---- URL pin write-through ---------------------------------------------
  const setScrubTxSeq = useCallback(
    (txSeq: number | null) => {
      const next = new URLSearchParams(params);
      if (txSeq === null) {
        next.delete('tx');
        next.delete('at');
        cursor.follow(
          cursor.branch_id,
          head.data?.head_snap_id ?? cursor.snap_id,
          head.data?.hlc ?? cursor.hlc,
        );
      } else {
        next.set('tx', String(txSeq));
        const snap = snapForTx(txSeq);
        const row = laneRows.find((r) => r.tx_seq === txSeq);
        if (snap && row) {
          next.set('at', snap);
          cursor.pinTo(
            snap,
            { wall_ms: row.hlc_wall_ms, counter: row.hlc_counter },
            cursor.branch_id,
          );
        }
      }
      setParams(next, { replace: true });
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [params, setParams, snapForTx, laneRows, head.data],
  );

  const selectedPath = params.get('path');
  const selectPath = useCallback(
    (path: string | null) => {
      const next = new URLSearchParams(params);
      if (path) next.set('path', path);
      else next.delete('path');
      setParams(next, { replace: true });
    },
    [params, setParams],
  );

  const roots = useWorkspaceRoots(cursor.wp_id);
  const branches = useBranches(cursor.wp_id);
  const branchLabel =
    branches.data?.branches.find((b) => b.branch_id === cursor.branch_id)?.label ??
    cursor.branch_id;

  const value: WorkspaceContextValue = {
    wp_id: cursor.wp_id,
    branch_id: cursor.branch_id,
    snap_id: compareSnapId,
    hlc: cursor.hlc,
    mode: scrubTxSeq === null ? cursor.mode : 'pinned',
    atParam: params.get('at'),
    selectedPath: selectedPath ?? null,
    selectPath,
    fileMode,
    setFileMode,
    scrubTxSeq,
    setScrubTxSeq,
    compareSnapId,
    baseSnapId,
    density,
    setDensity,
    laneRows,
    snapForTx,
  };

  /**
   * The status-bar detail must agree with the lock icon. `?at=` pins the cursor
   * even when no scrub position is set, so "following" would be a lie there.
   */
  const pinnedLabel =
    scrubTxSeq !== null
      ? `pinned at tx #${scrubTxSeq} · ${formatHlc(cursor.hlc)}`
      : params.get('at')
        ? `pinned at ${compareSnapId} · ${formatHlc(cursor.hlc)}`
        : `following ${branchLabel}`;

  return (
    <WorkspaceContext.Provider value={value}>
      <div style={{ display: 'flex', flexDirection: 'column', height: '100%', minHeight: 0 }}>
        <DriftBanner />
        <PanelDock
          layoutKey="reassay.layout.workspace.v2"
          panels={PANELS}
          components={COMPONENTS}
          toolbar={<WorkspaceToolbar mounts={roots.data?.roots.length ?? 0} />}
        />
        <StatusBar detail={`${pinnedLabel} · ${roots.data?.roots.length ?? 0} mounts`} />
      </div>
    </WorkspaceContext.Provider>
  );
}

function WorkspaceToolbar({ mounts }: { mounts: number }) {
  const branches = useBranches(useCursorStore((s) => s.wp_id));
  const cursor = useCursorStore();
  return (
    <div className="route-toolbar">
      <span className="codicon codicon-folder-opened" aria-hidden />
      <span className="mono">harbor</span>
      <span className="dim">·</span>
      <span className="mono dim">{mounts} mounts</span>
      <span className="dim">·</span>
      <select
        className="route-toolbar__select mono"
        value={cursor.branch_id}
        onChange={(e) => {
          const branch = branches.data?.branches.find((b) => b.branch_id === e.target.value);
          cursor.setBranch(e.target.value);
          if (branch?.head_hlc)
            cursor.follow(branch.branch_id, branch.head_snap_id, branch.head_hlc);
        }}
        aria-label="Branch"
      >
        {(branches.data?.branches ?? []).map((branch) => (
          <option key={branch.branch_id} value={branch.branch_id}>
            {branch.label ?? branch.branch_id}
          </option>
        ))}
      </select>
      <span style={{ marginLeft: 'auto' }} className="mono dim">
        snapshot-pinned reads · never invalidated
      </span>
    </div>
  );
}
