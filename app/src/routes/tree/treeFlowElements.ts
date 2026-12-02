/**
 * Time Tree → React Flow element mapping (`frontend.md` §6.2).
 *
 * A pure function so the canvas component stays a thin render and the mapping can
 * be reasoned about (or tested) without mounting React Flow. Geometry constants
 * come from the layout module and the theme, never inline.
 */

import type { Edge, Node } from '@xyflow/react';
import type { TxLogRow } from '../../gateway/types';
import { css } from '../../theme/css';
import { tokens } from '../../theme/tokens';
import { LANE_BAND, LANE_GAP, LANE_GUTTER_PX, NODE_GLYPH, RIBBON_BUCKET_FILL } from './layout';
import type {
  ApprovalMarkData,
  GlyphData,
  LaneBandData,
  RibbonData,
  SessionBandData,
} from './TreeNodes';
import type { RibbonBucket, TimeTreeGraph, TreeNode } from './layout';
import type { ApprovalMarkGeom, SessionBandGeom } from './sessionBands';

export interface FlowElementsArgs {
  graph: TimeTreeGraph;
  visibleNodes: TreeNode[];
  selected: string[];
  showRibbon: boolean;
  ribbons: RibbonBucket[];
  ancestorPath: TxLogRow[];
  pxPerMs: number;
  collapsedLanes: Set<string>;
  sessionBands?: SessionBandGeom[];
  approvalMarks?: ApprovalMarkGeom[];
}

export function buildFlowElements({
  graph,
  visibleNodes,
  selected,
  showRibbon,
  ribbons,
  ancestorPath,
  pxPerMs,
  collapsedLanes,
  sessionBands = [],
  approvalMarks = [],
}: FlowElementsArgs): { nodes: Node[]; edges: Edge[] } {
  const nodes: Node[] = [...laneBands(graph)];

  if (sessionBands.length > 0) {
    nodes.push(...sessionBandNodes(sessionBands));
  }
  if (approvalMarks.length > 0) {
    nodes.push(...approvalMarkNodes(approvalMarks));
  }

  if (showRibbon) {
    nodes.push(...ribbonNodes(ribbons, graph, pxPerMs));
  } else {
    nodes.push(...glyphNodes(visibleNodes, selected));
    nodes.push(...forkGates(graph, collapsedLanes));
  }

  return { nodes, edges: flowEdges(graph, nodes, ancestorPath) };
}

function sessionBandNodes(bands: SessionBandGeom[]): Node[] {
  return bands.map((band) => ({
    id: band.id,
    type: 'session',
    position: { x: band.x, y: band.y },
    data: {
      label: band.label,
      color: css.lane(band.lane_color_index),
      width: band.width,
      height: band.height,
      waitState: band.wait_state,
    } satisfies SessionBandData,
    draggable: false,
    selectable: false,
    zIndex: 1,
    style: { pointerEvents: 'none' },
  }));
}

function approvalMarkNodes(marks: ApprovalMarkGeom[]): Node[] {
  return marks.map((mark) => ({
    id: mark.id,
    type: 'approval',
    position: { x: mark.x - 5, y: mark.y - 5 },
    data: {
      label: `WaitingHuman · ${mark.session_id}`,
      color: css.lane(mark.lane_color_index),
    } satisfies ApprovalMarkData,
    draggable: false,
    selectable: false,
    zIndex: 3,
    style: { pointerEvents: 'none' },
  }));
}

function laneBands(graph: TimeTreeGraph): Node[] {
  return graph.lanes.map((lane) => ({
    id: `lane_${lane.branch_id}`,
    type: 'lane',
    position: { x: -LANE_GUTTER_PX, y: lane.y },
    data: {
      label: lane.label,
      color: css.lane(lane.color_index),
      count: lane.tx_count,
      hasIrreversible: lane.has_irreversible,
      width: LANE_GUTTER_PX - 8,
    } satisfies LaneBandData,
    draggable: false,
    selectable: false,
    zIndex: 0,
    style: { pointerEvents: 'all' },
  }));
}

function ribbonNodes(ribbons: RibbonBucket[], graph: TimeTreeGraph, pxPerMs: number): Node[] {
  const max = Math.max(1, ...ribbons.map((bucket) => bucket.count));
  return ribbons.map((bucket) => ({
    id: `ribbon_${bucket.lane}_${bucket.from_ms}`,
    type: 'ribbon',
    position: {
      x: (bucket.from_ms - graph.domain.from) * pxPerMs,
      y: bucket.lane * (LANE_BAND + LANE_GAP) + LANE_BAND / 2 - tokens.tree.densityRibbon / 2,
    },
    data: {
      color: css.lane(bucket.lane),
      width: Math.max(
        tokens.tree.densityRibbon,
        (bucket.to_ms - bucket.from_ms) * pxPerMs * RIBBON_BUCKET_FILL,
      ),
      opacity: 0.25 + (bucket.count / max) * 0.7,
      irreversible: bucket.irreversible > 0,
      label: `${bucket.count} tx in this minute`,
    } satisfies RibbonData,
    draggable: false,
    selectable: false,
    zIndex: 1,
  }));
}

function glyphNodes(visibleNodes: TreeNode[], selected: string[]): Node[] {
  return visibleNodes.map((node) => {
    const index = selected.indexOf(node.id);
    return {
      id: node.id,
      type: 'tx',
      position: { x: node.x, y: node.y - NODE_GLYPH / 2 },
      data: {
        label: String(node.row.tx_seq),
        laneColor: css.lane(node.lane_color_index),
        irreversible: node.row.is_reversible === 0,
        isHead: node.is_head,
        selectionIndex: index === 0 ? 0 : index === 1 ? 1 : -1,
        txSeq: node.row.tx_seq,
      } satisfies GlyphData,
      draggable: false,
      zIndex: 3,
    };
  });
}

function forkGates(graph: TimeTreeGraph, collapsedLanes: Set<string>): Node[] {
  return graph.forks
    .filter(
      (fork) =>
        collapsedLanes.size === 0 || graph.lanes.some((lane) => lane.branch_id === fork.branch_id),
    )
    .map((fork) => ({
      id: fork.id,
      type: 'fork',
      position: { x: fork.x - 5, y: fork.y - 5 },
      data: {
        label: fork.branch_id,
        laneColor: css.lane(fork.lane_color_index),
        irreversible: false,
        isHead: false,
        selectionIndex: -1,
        txSeq: -1,
      } satisfies GlyphData,
      draggable: false,
      zIndex: 2,
    }));
}

function flowEdges(graph: TimeTreeGraph, nodes: Node[], ancestorPath: TxLogRow[]): Edge[] {
  const present = new Set(nodes.map((node) => node.id));
  const edges: Edge[] = graph.edges
    .filter((edge) => present.has(edge.source) && present.has(edge.target))
    .map((edge) => ({
      id: edge.id,
      source: edge.source,
      target: edge.target,
      style: {
        stroke: css.lane(edge.lane_color_index),
        strokeWidth: edge.kind === 'fork' ? tokens.tree.forkEdgeWidth : 1,
        strokeDasharray: edge.kind === 'fork' ? '4 3' : undefined,
        opacity: edge.kind === 'fork' ? 0.85 : 0.45,
      },
    }));

  // Shared-ancestor trace: a 2px accent edge over the chain (§6.4).
  for (let i = 1; i < ancestorPath.length; i++) {
    edges.push({
      id: `anc_${ancestorPath[i].tx_seq}`,
      source: `tx_${ancestorPath[i - 1].tx_seq}`,
      target: `tx_${ancestorPath[i].tx_seq}`,
      style: { stroke: css.accent, strokeWidth: 2, opacity: 0.9 },
    });
  }

  return edges;
}
