/**
 * Time Tree layout (`docs/frontend.md` §6.2).
 *
 * **X = real time** from `hlc_wall_ms` (`hlc_counter` breaks ties), never
 * `tx_seq`: gaps from other workspaces would compress lanes and misrepresent
 * concurrency. **Y = lanes**, one band per `branch_id`, ordered so a fork always
 * sits below its parent.
 *
 * dagre does crossing minimization on the y axis only, with x pinned by time.
 * The layout is a pure `(graph) -> positions` function, so it can move to a Web
 * Worker without touching the canvas (the hook below already runs it in a
 * `useMemo`, which is the seam).
 */

import dagre from 'dagre';
import type { BranchRow, TxLogRow } from '../../gateway/types';
import { tokens } from '../../theme/tokens';

export interface TreeNode {
  id: string;
  kind: 'tx';
  row: TxLogRow;
  branch_index: number;
  lane_color_index: number;
  x: number;
  y: number;
  is_head: boolean;
  /** `null` for reversible rows; the hard-fill cap is derived from this. */
  descriptor: { kind?: string; note?: string } | null;
}

export interface ForkGateNode {
  id: string;
  kind: 'fork';
  branch_id: string;
  parent_branch_id: string;
  x: number;
  y: number;
  lane_color_index: number;
  source_snap_id: string;
}

export interface Edge {
  id: string;
  source: string;
  target: string;
  kind: 'chain' | 'fork';
  lane_color_index: number;
}

export interface TimeTreeGraph {
  nodes: TreeNode[];
  forks: ForkGateNode[];
  edges: Edge[];
  lanes: LaneInfo[];
  /** HLC domain actually materialised, for the minimap + ghost hatching. */
  domain: { from: number; to: number };
}

export interface LaneInfo {
  branch_id: string;
  label: string;
  index: number;
  y: number;
  color_index: number;
  head_snap_id: string;
  tx_count: number;
  has_irreversible: boolean;
}

/** Geometry from the design language (§4 Global Time Tree). */
export const LANE_BAND = tokens.tree.laneBand;
export const NODE_GLYPH = tokens.tree.nodeGlyph;
export const LANE_GAP = 28;
export const TIME_PAD_MS = 60_000;

/** Space reserved left of the HLC domain for lane bands and their labels. */
export const LANE_GUTTER_PX = 160;

/**
 * Target canvas width for the whole HLC domain.
 *
 * X is real time (§6.2), so the horizontal scale cannot be a fixed px/ms: a
 * 40-minute history and a 40-day history would render 1000× apart and one of them
 * would be unreadable. Instead the domain is mapped onto this budget, which keeps
 * the default `fitView` near zoom 1 and leaves zoom for the reader to choose.
 */
export const CANVAS_WIDTH_PX = 1500;

/** Pixels per millisecond for a given domain, clamped so tiny spans stay sane. */
export function pxPerMsFor(fromMs: number, toMs: number): number {
  const span = Math.max(1, toMs - fromMs);
  return CANVAS_WIDTH_PX / span;
}

/** A ribbon bucket fills most of its own minute, leaving a hairline gap between. */
export const RIBBON_BUCKET_FILL = 0.75;

/**
 * Lane order: roots first, then children ordered by the HLC of their fork point
 * so a fork is always drawn below its parent lane.
 */
export function orderLanes(branches: BranchRow[], rows: TxLogRow[]): BranchRow[] {
  const byId = new Map(branches.map((b) => [b.branch_id, b]));
  const forkX = new Map<string, number>();
  for (const branch of branches) {
    if (!branch.fork_snap_id) {
      forkX.set(branch.branch_id, -Infinity);
      continue;
    }
    const row = rows.find((r) => r.new_snap_id === branch.fork_snap_id);
    forkX.set(branch.branch_id, row ? row.hlc_wall_ms : -Infinity);
  }

  const roots = branches.filter((b) => !b.parent_branch_id);
  const children = branches
    .filter((b) => b.parent_branch_id)
    .sort((a, b) => (forkX.get(a.branch_id) ?? 0) - (forkX.get(b.branch_id) ?? 0));

  // Depth-first so a fork is directly beneath its parent's lane.
  const ordered: BranchRow[] = [];
  const visit = (branch: BranchRow) => {
    ordered.push(branch);
    for (const child of children.filter((c) => c.parent_branch_id === branch.branch_id)) {
      visit(child);
    }
  };
  for (const root of roots) visit(root);
  for (const branch of byId.values()) if (!ordered.includes(branch)) ordered.push(branch);
  return ordered;
}

export function buildTimeTree(branches: BranchRow[], rows: TxLogRow[]): TimeTreeGraph {
  const ordered = orderLanes(branches, rows);
  const laneIndex = new Map(ordered.map((b, i) => [b.branch_id, i]));

  if (rows.length === 0) {
    return {
      nodes: [],
      forks: [],
      edges: [],
      lanes: ordered.map((b, i) => ({
        branch_id: b.branch_id,
        label: b.label ?? b.branch_id,
        index: i,
        y: i * (LANE_BAND + LANE_GAP),
        color_index: i,
        head_snap_id: b.head_snap_id,
        tx_count: 0,
        has_irreversible: false,
      })),
      domain: { from: 0, to: 1 },
    };
  }

  const minHlc = Math.min(...rows.map((r) => r.hlc_wall_ms));
  const maxHlc = Math.max(...rows.map((r) => r.hlc_wall_ms));
  const from = minHlc - TIME_PAD_MS;
  const to = maxHlc + TIME_PAD_MS;
  const pxPerMs = pxPerMsFor(from, to);

  // dagre runs for crossing minimisation on y; x is overwritten by time below.
  const g = new dagre.graphlib.Graph();
  g.setGraph({ rankdir: 'LR', nodesep: 8, ranksep: 40, marginx: 0, marginy: 0 });
  g.setDefaultEdgeLabel(() => ({}));
  for (const row of rows) {
    g.setNode(`tx_${row.tx_seq}`, { width: NODE_GLYPH + 6, height: NODE_GLYPH + 6 });
  }
  for (const row of rows) {
    if (row.is_reversible === 1 && row.base_snap_id !== row.new_snap_id) {
      const parent = rows.find((r) => r.new_snap_id === row.base_snap_id);
      if (parent) g.setEdge(`tx_${parent.tx_seq}`, `tx_${row.tx_seq}`);
    }
  }
  dagre.layout(g);

  const nodes: TreeNode[] = rows.map((row) => {
    const index = laneIndex.get(row.branch_id) ?? 0;
    const branch = ordered[index];
    let descriptor: TreeNode['descriptor'] = null;
    if (row.is_reversible === 0 && row.descriptor_json) {
      try {
        descriptor = JSON.parse(row.descriptor_json) as TreeNode['descriptor'];
      } catch {
        descriptor = { kind: 'external_effect' };
      }
    }
    return {
      id: `tx_${row.tx_seq}`,
      kind: 'tx',
      row,
      branch_index: index,
      lane_color_index: index,
      x: (row.hlc_wall_ms - from) * pxPerMs,
      y: index * (LANE_BAND + LANE_GAP) + LANE_BAND / 2,
      is_head: branch?.head_snap_id === row.new_snap_id,
      descriptor,
    };
  });

  // Chain edges: base snapshot -> new snapshot within the same lane.
  const edges: Edge[] = [];
  const byBranch = new Map<string, TreeNode[]>();
  for (const node of nodes) {
    const list = byBranch.get(node.row.branch_id) ?? [];
    list.push(node);
    byBranch.set(node.row.branch_id, list);
  }
  for (const list of byBranch.values()) {
    list.sort((a, b) => a.x - b.x);
    for (let i = 1; i < list.length; i++) {
      edges.push({
        id: `e_${list[i - 1].id}_${list[i].id}`,
        source: list[i - 1].id,
        target: list[i].id,
        kind: 'chain',
        lane_color_index: list[i].lane_color_index,
      });
    }
  }

  // Fork gates + dashed fork edges from the fork snapshot to the child's first node.
  const forks: ForkGateNode[] = [];
  for (const branch of ordered) {
    if (!branch.parent_branch_id || !branch.fork_snap_id) continue;
    const index = laneIndex.get(branch.branch_id) ?? 0;
    const forkRow = rows.find((r) => r.new_snap_id === branch.fork_snap_id);
    if (!forkRow) continue;
    const forkNode: ForkGateNode = {
      id: `fork_${branch.branch_id}`,
      kind: 'fork',
      branch_id: branch.branch_id,
      parent_branch_id: branch.parent_branch_id,
      x: (forkRow.hlc_wall_ms - from) * pxPerMs,
      y: index * (LANE_BAND + LANE_GAP) + LANE_BAND / 2,
      lane_color_index: index,
      source_snap_id: branch.fork_snap_id,
    };
    forks.push(forkNode);

    const parentNode = nodes.find((n) => n.row.new_snap_id === branch.fork_snap_id);
    const childFirst = nodes.find((n) => n.row.branch_id === branch.branch_id);
    if (parentNode) {
      edges.push({
        id: `forkedge_${branch.branch_id}`,
        source: parentNode.id,
        target: forkNode.id,
        kind: 'fork',
        lane_color_index: index,
      });
    }
    if (childFirst) {
      edges.push({
        id: `forkhead_${branch.branch_id}`,
        source: forkNode.id,
        target: childFirst.id,
        kind: 'fork',
        lane_color_index: index,
      });
    }
  }

  const lanes: LaneInfo[] = ordered.map((branch, i) => {
    const laneNodes = nodes.filter((n) => n.branch_index === i);
    return {
      branch_id: branch.branch_id,
      label: branch.label ?? branch.branch_id,
      index: i,
      y: i * (LANE_BAND + LANE_GAP),
      color_index: i,
      head_snap_id: branch.head_snap_id,
      tx_count: laneNodes.length,
      has_irreversible: laneNodes.some((n) => n.row.is_reversible === 0),
    };
  });

  return { nodes, forks, edges, lanes, domain: { from, to } };
}

/**
 * Density ribbon buckets (§6.2): below 0.35 zoom each lane-minute becomes a 4px
 * bar whose opacity is proportional to the tx count in that bucket.
 */
export interface RibbonBucket {
  lane: number;
  from_ms: number;
  to_ms: number;
  count: number;
  irreversible: number;
}

export function buildDensityRibbon(graph: TimeTreeGraph, bucketMs = 60_000): RibbonBucket[] {
  const buckets = new Map<string, RibbonBucket>();
  for (const node of graph.nodes) {
    const bucketStart = Math.floor(node.row.hlc_wall_ms / bucketMs) * bucketMs;
    const key = `${node.branch_index}:${bucketStart}`;
    const existing = buckets.get(key);
    if (existing) {
      existing.count += 1;
      if (node.row.is_reversible === 0) existing.irreversible += 1;
    } else {
      buckets.set(key, {
        lane: node.branch_index,
        from_ms: bucketStart,
        to_ms: bucketStart + bucketMs,
        count: 1,
        irreversible: node.row.is_reversible === 0 ? 1 : 0,
      });
    }
  }
  return [...buckets.values()].sort((a, b) => a.from_ms - b.from_ms || a.lane - b.lane);
}

/** Shared-ancestor walk for A/B selection (§6.4). */
export function sharedAncestorPath(
  rows: TxLogRow[],
  aSnap: string | null,
  bSnap: string | null,
): TxLogRow[] {
  if (!aSnap || !bSnap) return [];
  const ancestorsOf = (snapId: string): TxLogRow[] => {
    const chain: TxLogRow[] = [];
    let cursor: string | null = snapId;
    const guard = new Set<string>();
    while (cursor && !guard.has(cursor)) {
      guard.add(cursor);
      const row = rows.find((r) => r.new_snap_id === cursor);
      if (!row) break;
      chain.push(row);
      cursor = row.base_snap_id === row.new_snap_id ? null : row.base_snap_id;
    }
    return chain.reverse();
  };
  const a = ancestorsOf(aSnap);
  const bSet = new Set(ancestorsOf(bSnap).map((r) => r.tx_seq));
  return a.filter((row) => bSet.has(row.tx_seq));
}
