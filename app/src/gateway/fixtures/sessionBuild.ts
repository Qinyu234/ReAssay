/**
 * Session materialisation: `SessionSeed[]` → `context_events` + `trace_span_*`.
 *
 * Each tool call appears twice, as the real store has it: once as a `tool_call`
 * block inside an assistant event, once as a `trace_span_starts` row. The mock
 * joins them by `call_id`, which is exactly how the Session view reconstructs
 * `issued → running → done` from append-only tables.
 */

import type { Block, ContextEvent, SessionRow, SpanEventRow, SpanRow } from '../types';
import { HLC_COUNTER_MODULUS, MS_PER_SECOND, NS_PER_MS, BASE_WALL_MS } from './clock';
import { S_MAIN, WP_ID } from './ids';
import { fakeSha } from './tree';
import { MODEL_SPEC } from './blocks';
import { MAIN_EVENTS } from './sessionMain';
import { APPROVE_SESSION, PROBE_SESSION, STOPPED_SESSION, TOOL_SESSION } from './sessionOthers';
import type { SessionSeed } from './sessionTypes';

export interface SessionBundle {
  sessions: SessionRow[];
  /** `context_id` → ordered events. */
  events: Map<string, ContextEvent[]>;
  spans: SpanRow[];
  spanEvents: SpanEventRow[];
}

const SEEDS: SessionSeed[] = [
  {
    session: {
      session_id: S_MAIN,
      wp_id: WP_ID,
      branch_id: 'br_harbor_main',
      active_context_id: 'ctx_s01_b',
      wait_state: 'Ready',
      tainted_private: 1,
      model_spec: MODEL_SPEC,
      first_hlc: { wall_ms: BASE_WALL_MS, counter: 0 },
      active_turn_id: 't_02',
    },
    events: MAIN_EVENTS,
  },
  PROBE_SESSION,
  STOPPED_SESSION,
  APPROVE_SESSION,
  TOOL_SESSION,
];

/** Build every fixture session. Pure: no clock reads, no I/O. */
export function buildSessions(): SessionBundle {
  const sessions: SessionRow[] = [];
  const events = new Map<string, ContextEvent[]>();
  const spans: SpanRow[] = [];
  const spanEvents: SpanEventRow[] = [];
  let spanSeq = 0;

  for (const seed of SEEDS) {
    sessions.push({ ...seed.session, wp_id: seed.session.wp_id || WP_ID });
    const ordered = materialiseEvents(seed);
    events.set(seed.session.active_context_id, ordered);

    for (const event of ordered) {
      const toolSeed = seed.events[event.seq - 1]?.tool;
      if (!toolSeed) continue;
      const callBlocks = toolCallsOf(event);
      if (callBlocks.length === 0) continue;
      spanSeq += 1;
      const { parent, children } = buildSpan(seed, event, toolSeed, callBlocks[0].call_id, spanSeq);
      spans.push(parent, ...children);
    }

    spanEvents.push(...buildSpanEvents(seed, ordered, spans));
  }

  return { sessions, events, spans, spanEvents };
}

function materialiseEvents(seed: SessionSeed): ContextEvent[] {
  let wall = seed.session.first_hlc?.wall_ms ?? BASE_WALL_MS;
  let counter = seed.session.first_hlc?.counter ?? 0;

  return seed.events.map((event, index) => {
    wall += Math.round((event.gap_s ?? 0) * MS_PER_SECOND);
    counter = (counter + 1) % HLC_COUNTER_MODULUS;
    return {
      seq: index + 1,
      role: event.role,
      blocks: event.blocks,
      input_snap_id: event.input_snap_id,
      output_snap_id: event.output_snap_id,
      turn_id: event.turn_id,
      hlc: { wall_ms: wall, counter },
    };
  });
}

function toolCallsOf(event: ContextEvent): Extract<Block, { kind: 'tool_call' }>[] {
  return event.blocks.filter((block): block is Extract<Block, { kind: 'tool_call' }> => {
    return block.kind === 'tool_call';
  });
}

function buildSpan(
  seed: SessionSeed,
  event: ContextEvent,
  tool: NonNullable<SessionSeed['events'][number]['tool']>,
  callId: string,
  spanSeq: number,
): { parent: SpanRow; children: SpanRow[] } {
  const spanId = `sp_${seed.session.session_id.slice(-2)}${String(spanSeq).padStart(3, '0')}`;
  const gapMs = (seed.events[event.seq - 1]?.gap_s ?? 0) * MS_PER_SECOND;
  const startNs =
    (event.hlc!.wall_ms - gapMs) * NS_PER_MS + (event.hlc!.counter * NS_PER_MS) / 1_000;
  const endNs = tool.duration_ms === undefined ? undefined : startNs + tool.duration_ms * NS_PER_MS;
  const traceId = fakeSha(`${seed.session.session_id}:${event.turn_id}`, 32);

  const parent: SpanRow = {
    trace_id: traceId,
    span_id: spanId,
    name: tool.name,
    kind: 'INTERNAL',
    start_time_ns: startNs,
    hlc_wall_ms: event.hlc!.wall_ms,
    hlc_counter: event.hlc!.counter,
    session_id: seed.session.session_id,
    branch_id: seed.session.branch_id,
    context_id: seed.session.active_context_id,
    context_seq: event.seq,
    input_snap_id: event.input_snap_id,
    tainted_private: 1,
    status_code: tool.status ?? 'UNSET',
    end_time_ns: endNs,
    output_snap_id: tool.output_snap_id,
    attributes: {
      ...tool.attributes,
      call_id: callId,
      args_sha256: fakeSha(JSON.stringify(tool.args), 16),
      args: tool.args,
    },
  };

  // Nested spans laid end to end inside the parent, in declaration order.
  let cursor = startNs;
  const children: SpanRow[] = (tool.children ?? []).map((child, index) => {
    const childSpanId = `${spanId}_${index + 1}`;
    const childEnd = cursor + child.duration_ms * NS_PER_MS;
    const span: SpanRow = {
      trace_id: traceId,
      span_id: childSpanId,
      parent_span_id: spanId,
      name: child.name,
      kind: child.kind ?? 'INTERNAL',
      start_time_ns: cursor,
      hlc_wall_ms: event.hlc!.wall_ms,
      hlc_counter: event.hlc!.counter,
      session_id: seed.session.session_id,
      branch_id: seed.session.branch_id,
      context_id: seed.session.active_context_id,
      context_seq: event.seq,
      tainted_private: 1,
      status_code: 'OK',
      end_time_ns: childEnd,
      attributes: child.attributes,
    };
    cursor = childEnd + NS_PER_MS * 0.4;
    return span;
  });

  return { parent, children };
}

function buildSpanEvents(
  seed: SessionSeed,
  ordered: ContextEvent[],
  spans: SpanRow[],
): SpanEventRow[] {
  return (seed.spanEvents ?? []).flatMap((seedEvent) => {
    const target = seedEvent.on === 'last' ? ordered[ordered.length - 1] : ordered[0];
    if (!target) return [];
    const owner = spans.find(
      (span) =>
        span.session_id === seed.session.session_id &&
        span.context_seq === target.seq &&
        !span.parent_span_id,
    );
    if (!owner) return [];
    return [
      {
        event_id: 0, // renumbered below
        span_id: owner.span_id,
        name: seedEvent.name,
        time_ns: (owner.end_time_ns ?? owner.start_time_ns) + NS_PER_MS,
        hlc_wall_ms: target.hlc?.wall_ms ?? 0,
        hlc_counter: target.hlc?.counter ?? 0,
        attributes: seedEvent.attributes,
      },
    ];
  });
}
