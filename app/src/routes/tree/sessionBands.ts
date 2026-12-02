/**
 * SessionBand + ApprovalMark geometry (`frontend.md` §6.1).
 *
 * SessionBand = sessions row as turn spans from top-level `trace_span_starts`
 * (parent-less spans). ApprovalMark = `trace_span_events` named
 * `state.waiting_human` on the owning lane. Pure layout so the canvas stays thin.
 */

import type { SessionRow, SpanEventRow, SpanRow } from '../../gateway/types';
import { LANE_BAND, LANE_GAP, type TimeTreeGraph } from './layout';

export interface SessionBandGeom {
  id: string;
  session_id: string;
  label: string;
  wait_state: SessionRow['wait_state'];
  x: number;
  y: number;
  width: number;
  height: number;
  lane_color_index: number;
}

export interface ApprovalMarkGeom {
  id: string;
  session_id: string;
  x: number;
  y: number;
  lane_color_index: number;
}

export function buildSessionBandGeometry(args: {
  graph: TimeTreeGraph;
  sessions: SessionRow[];
  spans: SpanRow[];
  spanEvents: SpanEventRow[];
  pxPerMs: number;
}): { bands: SessionBandGeom[]; marks: ApprovalMarkGeom[] } {
  const { graph, sessions, spans, spanEvents, pxPerMs } = args;
  if (graph.domain.to <= graph.domain.from) return { bands: [], marks: [] };

  const laneByBranch = new Map(graph.lanes.map((lane) => [lane.branch_id, lane]));
  const bands: SessionBandGeom[] = [];

  for (const session of sessions) {
    const lane = laneByBranch.get(session.branch_id);
    if (!lane) continue;

    const turns = spans.filter(
      (span) => span.session_id === session.session_id && !span.parent_span_id,
    );

    if (turns.length === 0) {
      const start =
        session.first_hlc?.wall_ms ??
        graph.domain.from + (graph.domain.to - graph.domain.from) * 0.1;
      const end = Math.min(graph.domain.to, start + 60_000);
      bands.push(
        bandGeom(session, lane.index, lane.color_index, start, end, graph.domain.from, pxPerMs),
      );
      continue;
    }

    for (const turn of turns) {
      const start = turn.hlc_wall_ms;
      const endMs =
        turn.end_time_ns !== undefined
          ? Math.max(start + 1, Math.floor(turn.end_time_ns / 1_000_000))
          : Math.min(graph.domain.to, start + 90_000);
      bands.push(
        bandGeom(
          session,
          lane.index,
          lane.color_index,
          start,
          endMs,
          graph.domain.from,
          pxPerMs,
          turn.span_id,
        ),
      );
    }
  }

  const marks: ApprovalMarkGeom[] = [];
  for (const event of spanEvents) {
    if (event.name !== 'state.waiting_human') continue;
    const owner = spans.find((span) => span.span_id === event.span_id);
    if (!owner?.session_id || !owner.branch_id) continue;
    const lane = laneByBranch.get(owner.branch_id);
    if (!lane) continue;
    marks.push({
      id: `approval_${event.event_id}_${event.span_id}`,
      session_id: owner.session_id,
      x: (event.hlc_wall_ms - graph.domain.from) * pxPerMs,
      y: lane.index * (LANE_BAND + LANE_GAP) + LANE_BAND / 2,
      lane_color_index: lane.color_index,
    });
  }

  return { bands, marks };
}

function bandGeom(
  session: SessionRow,
  laneIndex: number,
  colorIndex: number,
  startMs: number,
  endMs: number,
  domainFrom: number,
  pxPerMs: number,
  turnId?: string,
): SessionBandGeom {
  const height = Math.max(10, LANE_BAND - 18);
  return {
    id: `session_${session.session_id}_${turnId ?? 'seed'}`,
    session_id: session.session_id,
    label: `${session.session_id} · ${session.wait_state}`,
    wait_state: session.wait_state,
    x: (startMs - domainFrom) * pxPerMs,
    y: laneIndex * (LANE_BAND + LANE_GAP) + (LANE_BAND - height) / 2,
    width: Math.max(8, (endMs - startMs) * pxPerMs),
    height,
    lane_color_index: colorIndex,
  };
}
