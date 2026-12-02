/**
 * Page 3 — Global Time Tree (`frontend.md` §6; phases F7 + F8).
 *
 * `@xyflow/react` renders the plane and `dagre` computes positions
 * (`layout.ts`). X is real time from `hlc_wall_ms`, never `tx_seq`; Y is lanes.
 * Nodes are custom glyphs (`TreeNodes.tsx`), never cards.
 *
 * Interaction: click = inspect, shift-click = set B (shared ancestor traced in
 * accent), `F` = fork, `R` = rollback (head lane only), zoom < 0.35 swaps glyphs
 * for the per-lane-minute density ribbon.
 */

import { MiniMap, ReactFlow, ReactFlowProvider, useReactFlow, type Node } from '@xyflow/react';
import { useQuery } from '@tanstack/react-query';
import { useCallback, useEffect, useMemo, useState } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import type { BranchRow, SpanEventRow, SpanRow, TxLogRow } from '../../gateway/types';
import { StatusBar } from '../../shell/StatusBar';
import { useGateway } from '../../state/gateway';
import { useBranches, useSessions } from '../../state/queries';
import { useCursorStore } from '../../state/stores';
import { css } from '../../theme/css';
import { tokens } from '../../theme/tokens';
import { ForkDialog, RollbackDialog } from './TreeDialogs';
import { TreeInspector } from './TreeInspector';
import { TreeCanvasChrome, TreeToolbar } from './TreeChrome';
import { SessionBandOverlay } from './SessionBandOverlay';
import { buildSessionBandGeometry } from './sessionBands';
import { TREE_NODE_TYPES } from './TreeNodes';
import { buildFlowElements } from './treeFlowElements';
import {
  buildDensityRibbon,
  buildTimeTree,
  pxPerMsFor,
  sharedAncestorPath,
  type TimeTreeGraph,
} from './layout';

/** Below this zoom, individual glyphs become the density ribbon (§6.2). */
const ZOOM_RIBBON_THRESHOLD = 0.35;

export function TimeTreeRoute() {
  return (
    <ReactFlowProvider>
      <TimeTreeInner />
    </ReactFlowProvider>
  );
}

function TimeTreeInner() {
  const gateway = useGateway();
  const navigate = useNavigate();
  const [, setParams] = useSearchParams();
  const wpId = useCursorStore((s) => s.wp_id);
  const cursor = useCursorStore();
  const branches = useBranches(wpId);
  const sessions = useSessions(wpId);
  const flow = useReactFlow();

  const [zoom, setZoom] = useState(1);
  const [selected, setSelected] = useState<string[]>([]);
  const [dialog, setDialog] = useState<'fork' | 'rollback' | null>(null);
  const [collapsedLanes, setCollapsedLanes] = useState<Set<string>>(new Set());
  const [irreversibleOnly, setIrreversibleOnly] = useState(false);
  const [sessionBandsOn, setSessionBandsOn] = useState(false);

  // Windowed fetch: one page of the workspace's `tx_log`, ordered by HLC.
  const windowQuery = useQuery({
    queryKey: ['tree-window', wpId],
    queryFn: () => gateway['eh.query']({ wp_id: wpId, scope: 'workspace', limit: 200 }),
    enabled: Boolean(wpId),
    staleTime: 2_000,
  });

  const traceQuery = useQuery({
    queryKey: ['tree-session-bands', wpId],
    queryFn: () => gateway['trace.query']({ limit: 500 }),
    enabled: Boolean(wpId) && sessionBandsOn,
    staleTime: 3_000,
  });

  const rows: TxLogRow[] = windowQuery.data?.items ?? [];
  const branchRows: BranchRow[] = branches.data?.branches ?? [];
  const spanRows: SpanRow[] = traceQuery.data?.items ?? [];
  const spanEvents: SpanEventRow[] = traceQuery.data?.events ?? [];

  const graph: TimeTreeGraph = useMemo(() => {
    const full = buildTimeTree(branchRows, rows);
    if (collapsedLanes.size === 0) return full;
    const kept = full.nodes.filter(
      (node) =>
        !collapsedLanes.has(node.row.branch_id) || node.is_head || node.row.is_reversible === 0,
    );
    const ids = new Set(kept.map((node) => node.id));
    return {
      ...full,
      nodes: kept,
      edges: full.edges.filter((edge) => ids.has(edge.source) && ids.has(edge.target)),
      lanes: full.lanes.filter((lane) => !collapsedLanes.has(lane.branch_id)),
    };
  }, [branchRows, rows, collapsedLanes]);

  const visibleNodes = useMemo(
    () =>
      irreversibleOnly ? graph.nodes.filter((node) => node.row.is_reversible === 0) : graph.nodes,
    [graph.nodes, irreversibleOnly],
  );

  const showRibbon = zoom < ZOOM_RIBBON_THRESHOLD;
  const ribbons = useMemo(() => buildDensityRibbon(graph), [graph]);
  const pxPerMs = pxPerMsFor(graph.domain.from, graph.domain.to);

  const sessionGeom = useMemo(() => {
    if (!sessionBandsOn) return { bands: [], marks: [] };
    return buildSessionBandGeometry({
      graph,
      sessions: sessions.data?.items ?? [],
      spans: spanRows,
      spanEvents,
      pxPerMs,
    });
  }, [sessionBandsOn, graph, sessions.data?.items, spanRows, spanEvents, pxPerMs]);

  const selectedRows = useMemo(
    () =>
      selected
        .map((id) => visibleNodes.find((node) => node.id === id)?.row)
        .filter(Boolean) as TxLogRow[],
    [selected, visibleNodes],
  );
  const [anchor, compare] = selectedRows;

  const ancestorPath = useMemo(
    () => sharedAncestorPath(rows, anchor?.new_snap_id ?? null, compare?.new_snap_id ?? null),
    [rows, anchor, compare],
  );

  const preview = useQuery({
    queryKey: ['tree-ab-diff', anchor?.new_snap_id, compare?.new_snap_id],
    queryFn: () =>
      gateway['eh.diff']({
        object: { kind: 'workspace', ref: wpId },
        a: { snap_id: anchor!.new_snap_id },
        b: { snap_id: compare!.new_snap_id },
      }),
    enabled: Boolean(
      anchor?.new_snap_id && compare?.new_snap_id && anchor.new_snap_id !== compare.new_snap_id,
    ),
    staleTime: Infinity,
    retry: 0,
  });

  const { nodes, edges } = useMemo(
    () =>
      buildFlowElements({
        graph,
        visibleNodes,
        selected,
        showRibbon,
        ribbons,
        ancestorPath,
        pxPerMs,
        collapsedLanes,
        sessionBands: sessionGeom.bands,
        approvalMarks: sessionGeom.marks,
      }),
    [
      graph,
      visibleNodes,
      selected,
      showRibbon,
      ribbons,
      ancestorPath,
      pxPerMs,
      collapsedLanes,
      sessionGeom,
    ],
  );

  const onNodeClick = useCallback((event: React.MouseEvent, node: Node) => {
    if (!node.id.startsWith('tx_')) return;
    setSelected((prev) => {
      if (!event.shiftKey) return prev[0] === node.id ? [] : [node.id];
      if (prev.includes(node.id)) return prev.filter((id) => id !== node.id);
      return [...prev, node.id].slice(-2);
    });
  }, []);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      const target = event.target as HTMLElement | null;
      if (target && /input|textarea|select/i.test(target.tagName)) return;
      if ((event.key === 'f' || event.key === 'F') && selectedRows[0]) setDialog('fork');
      if ((event.key === 'r' || event.key === 'R') && selectedRows[0]) setDialog('rollback');
      if (event.key === 'Escape') setSelected([]);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [selectedRows]);

  const rollbackAllowed = Boolean(anchor) && anchor?.branch_id === cursor.branch_id;
  const headLane = graph.lanes.find((lane) => lane.branch_id === cursor.branch_id);

  const focusView = (nextZoom: number) => {
    setZoom(nextZoom);
    void flow.zoomTo(nextZoom, { duration: tokens.motion.lane });
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', minHeight: 0 }}>
      <TreeToolbar
        visibleTx={visibleNodes.length}
        laneCount={graph.lanes.length}
        ribbon={showRibbon}
        irreversibleOnly={irreversibleOnly}
        sessionBands={sessionBandsOn}
        onFocusNodes={() => focusView(1)}
        onFocusRibbon={() => focusView(0.25)}
        onToggleIrreversible={() => setIrreversibleOnly((value) => !value)}
        onToggleSessionBands={() => setSessionBandsOn((value) => !value)}
        onReset={() => {
          setSelected([]);
          setCollapsedLanes(new Set());
          setZoom(1);
          void flow.fitView({ duration: tokens.motion.lane, padding: 0.15 });
        }}
      />

      <div className="tree-body">
        <div className="tree-canvas-wrap">
          <ReactFlow
            nodes={nodes}
            edges={edges}
            nodeTypes={TREE_NODE_TYPES}
            onNodeClick={onNodeClick}
            onMove={(_, viewport) => setZoom(viewport.zoom)}
            minZoom={0.08}
            maxZoom={2.5}
            fitView
            fitViewOptions={{ padding: 0.2 }}
            proOptions={{ hideAttribution: true }}
            nodesDraggable={false}
            nodesConnectable={false}
            elementsSelectable
            panOnScroll
            zoomOnScroll
            zoomOnDoubleClick={false}
            style={{ background: css.bgBase }}
          >
            <TreeCanvasChrome />
            <MiniMap
              pannable
              zoomable
              position="top-right"
              style={{ width: tokens.tree.minimap.width, height: tokens.tree.minimap.height }}
              maskColor="color-mix(in srgb, var(--bg-inset) 82%, transparent)"
              nodeColor={(node) => {
                const data = node.data as { irreversible?: boolean; laneColor?: string };
                return data.irreversible ? css.tierDestructive : (data.laneColor ?? css.fgMuted);
              }}
            />
          </ReactFlow>

          <SessionBandOverlay visible={sessionBandsOn} bands={sessionGeom.bands} />

          {windowQuery.isFetching ? (
            <div className="tree-ghost mono">fetching HLC window…</div>
          ) : null}

          {graph.nodes.length === 0 && !windowQuery.isLoading ? (
            <div
              className="empty-state"
              style={{ position: 'absolute', inset: 0, pointerEvents: 'none' }}
            >
              <div>
                <div className="empty-state__title">No history in this window</div>
                <div className="muted">Clear the filter; the fetch is HLC-windowed.</div>
              </div>
            </div>
          ) : null}
        </div>

        <TreeInspector
          anchor={anchor}
          compare={compare}
          preview={preview.data?.changed_paths ?? []}
          headLaneLabel={headLane?.label}
          rollbackAllowed={rollbackAllowed}
          onFork={() => setDialog('fork')}
          onRollback={() => setDialog('rollback')}
          onOpenWorkspace={() => anchor && navigate(`/w/files?at=${anchor.new_snap_id}`)}
          onClearSelection={() => setSelected([])}
        />
      </div>

      {dialog === 'fork' && anchor ? (
        <ForkDialog
          snapId={anchor.new_snap_id}
          branchId={anchor.branch_id}
          onClose={() => setDialog(null)}
          onCreated={(result) => {
            setDialog(null);
            setParams(new URLSearchParams({ branch: result.branch_id }), { replace: true });
            void windowQuery.refetch();
            void branches.refetch();
          }}
        />
      ) : null}

      {dialog === 'rollback' && anchor ? (
        <RollbackDialog
          anchor={anchor}
          rows={rows}
          branchId={cursor.branch_id}
          onClose={() => setDialog(null)}
          onDone={() => {
            setDialog(null);
            void windowQuery.refetch();
          }}
        />
      ) : null}

      <StatusBar
        detail={
          showRibbon
            ? `ribbon view · ${ribbons.length} buckets · zoom ${zoom.toFixed(2)}`
            : `node view · ${visibleNodes.length} visible · zoom ${zoom.toFixed(2)}`
        }
      />
    </div>
  );
}
