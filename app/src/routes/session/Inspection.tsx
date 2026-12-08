import type { Block, ContextEvent, ContextRole, SpanEventRow, SpanRow } from '../../gateway/types';
import { displayToolName } from './toolDisplay';

export const UNRECORDED = 'unrecorded';
export const UNAVAILABLE = 'unavailable';
export const NO_SPAN = 'no span';
export const OUTPUT_UNAVAILABLE = 'unavailable in current projection';
export const SOURCE_TRUNCATED = 'source output marked truncated; recoverability unrecorded';
export const SOURCE_TRUNCATION_UNRECORDED = 'source truncation unrecorded';

export type LaneClass = 'role-user' | 'role-assistant' | 'role-tool';

export function transcriptLaneForRole(role: ContextRole): LaneClass {
  if (role === 'user') return 'role-user';
  if (role === 'tool') return 'role-tool';
  // system_summary shares the existing model lane; no fourth layout is added.
  return 'role-assistant';
}

export function shown(value: string | number | boolean | null | undefined): string {
  return value === undefined || value === null ? UNRECORDED : String(value);
}

export function canonicalJson(value: unknown): string {
  return JSON.stringify(canonicalize(value), null, 2) ?? UNRECORDED;
}

function canonicalize(value: unknown): unknown {
  if (Array.isArray(value)) return value.map((entry) => canonicalize(entry));
  if (value && typeof value === 'object') {
    const source = value as Record<string, unknown>;
    const out: Record<string, unknown> = {};
    for (const key of Object.keys(source).sort()) {
      out[key] = canonicalize(source[key]);
    }
    return out;
  }
  return value;
}

function Field({
  name,
  value,
}: {
  name: string;
  value: string | number | boolean | null | undefined;
}) {
  return (
    <div className="inspection-field">
      <span className="inspection-key">{name}</span>
      <span className="inspection-value">{shown(value)}</span>
    </div>
  );
}

function JsonField({ name, value, recorded }: { name: string; value: unknown; recorded: boolean }) {
  return (
    <div className="inspection-field inspection-field--json">
      <span className="inspection-key">{name}</span>
      {recorded ? (
        <pre className="inspection-pre">{canonicalJson(value)}</pre>
      ) : (
        <span className="inspection-value">{UNRECORDED}</span>
      )}
    </div>
  );
}

function RawJson({ name, value }: { name: string; value: unknown }) {
  return (
    <div className="inspection-field inspection-field--json">
      <span className="inspection-key">{name}</span>
      <pre className="inspection-pre raw-json">{canonicalJson(value)}</pre>
    </div>
  );
}

function attrCallId(span: SpanRow): string | undefined {
  const attributes = span.attributes;
  if (!attributes || typeof attributes !== 'object') return undefined;
  const callId = (attributes as Record<string, unknown>).call_id;
  return typeof callId === 'string' ? callId : undefined;
}

export function matchingSpansByCallId(spans: SpanRow[], callId: string): SpanRow[] {
  return spans.filter((span) => attrCallId(span) === callId);
}

export function matchingSpansForBlock(block: Block, spans: SpanRow[]): SpanRow[] {
  if (block.kind === 'tool_call' || block.kind === 'tool_result') {
    return matchingSpansByCallId(spans, block.call_id);
  }
  return [];
}

export function matchingSpansForEvent(
  event: ContextEvent,
  spans: SpanRow[],
  contextId: string | undefined,
): SpanRow[] {
  const callIds = new Set<string>();
  for (const block of event.blocks) {
    if (block.kind === 'tool_call' || block.kind === 'tool_result') callIds.add(block.call_id);
  }
  const matched = spans.filter((span) => {
    if (callIds.has(attrCallId(span) ?? '')) return true;
    if (contextId && span.context_id === contextId && span.context_seq === event.seq) return true;
    return false;
  });
  const seen = new Set<string>();
  return matched.filter((span) => {
    if (seen.has(span.span_id)) return false;
    seen.add(span.span_id);
    return true;
  });
}

export function matchingSpanEvents(spans: SpanRow[], spanEvents: SpanEventRow[]): SpanEventRow[] {
  const ids = new Set(spans.map((span) => span.span_id));
  return spanEvents.filter((event) => ids.has(event.span_id));
}

export function SpanInspection({
  span,
  spanEvents,
}: {
  span: SpanRow;
  spanEvents: SpanEventRow[];
}) {
  const events = spanEvents.filter((event) => event.span_id === span.span_id);
  return (
    <div className="inspection-span">
      <RawJson name="raw canonical JSON" value={span} />
      <Field name="trace_id" value={span.trace_id} />
      <Field name="span_id" value={span.span_id} />
      <Field name="parent_span_id" value={span.parent_span_id} />
      <Field name="name" value={span.name} />
      <Field name="kind" value={span.kind} />
      <Field name="start_time_ns" value={span.start_time_ns} />
      <Field name="hlc_wall_ms" value={span.hlc_wall_ms} />
      <Field name="hlc_counter" value={span.hlc_counter} />
      <Field name="session_id" value={span.session_id} />
      <Field name="branch_id" value={span.branch_id} />
      <Field name="context_id" value={span.context_id} />
      <Field name="context_seq" value={span.context_seq} />
      <Field name="tx_seq" value={span.tx_seq} />
      <Field name="input_snap_id" value={span.input_snap_id} />
      <Field name="tainted_private" value={span.tainted_private} />
      <Field name="status_code" value={span.status_code} />
      <Field name="end_time_ns" value={span.end_time_ns} />
      <Field name="output_snap_id" value={span.output_snap_id} />
      <JsonField
        name="attributes"
        value={span.attributes}
        recorded={span.attributes !== undefined}
      />
      <Field name="provenance" value={undefined} />
      <Field name="model" value={undefined} />
      <Field name="preset" value={undefined} />
      <Field name="auth_correlation" value={undefined} />
      {events.length === 0 ? (
        <div className="inspection-value">no span events</div>
      ) : (
        events.map((event) => <SpanEventInspection key={event.event_id} event={event} />)
      )}
    </div>
  );
}

export function SpanEventInspection({ event }: { event: SpanEventRow }) {
  return (
    <div className="inspection-span-event">
      <RawJson name="raw canonical JSON" value={event} />
      <Field name="event_id" value={event.event_id} />
      <Field name="span_id" value={event.span_id} />
      <Field name="name" value={event.name} />
      <Field name="time_ns" value={event.time_ns} />
      <Field name="hlc_wall_ms" value={event.hlc_wall_ms} />
      <Field name="hlc_counter" value={event.hlc_counter} />
      <JsonField
        name="attributes"
        value={event.attributes}
        recorded={event.attributes !== undefined}
      />
      <Field name="provenance" value={undefined} />
      <Field name="model" value={undefined} />
      <Field name="preset" value={undefined} />
      <Field name="auth_correlation" value={undefined} />
    </div>
  );
}

function SpanList({
  title,
  spans,
  spanEvents,
}: {
  title: string;
  spans: SpanRow[];
  spanEvents: SpanEventRow[];
}) {
  if (spans.length === 0)
    return (
      <div className="inspection-value">
        {title}: {NO_SPAN}
      </div>
    );
  return (
    <div className="inspection-spans">
      <div className="inspection-key">{title}</div>
      {spans.map((span) => (
        <SpanInspection key={span.span_id} span={span} spanEvents={spanEvents} />
      ))}
    </div>
  );
}

export function BlockInspection({
  event,
  block,
  block_index,
  spans,
  spanEvents,
  contextId,
}: {
  event: ContextEvent;
  block: Block;
  block_index: number;
  spans: SpanRow[];
  spanEvents: SpanEventRow[];
  contextId: string | undefined;
}) {
  void event;
  const matchedSpans = matchingSpansForBlock(block, spans);
  return (
    <details className="inspection inspection--block">
      <summary>Inspect block</summary>
      <Field name="context_id" value={contextId} />
      <Field name="kind" value={block.kind} />
      <Field name="block_index" value={block_index} />
      {block.kind === 'text' ? <Field name="text" value={block.text} /> : null}
      {block.kind === 'tool_call' ? (
        <>
          <Field name="call_id" value={block.call_id} />
          <Field name="name" value={block.name} />
          <Field name="display_name" value={displayToolName(block.name).label} />
          <Field name="args_json" value={block.args_json} />
          <pre className="inspection-pre args-json">{block.args_json}</pre>
        </>
      ) : null}
      {block.kind === 'tool_result' ? (
        <>
          <Field name="call_id" value={block.call_id} />
          <Field name="output_ref" value={block.output_ref} />
          <Field name="truncated" value={block.truncated} />
          <Field name="output_ref_is_output" value="output_ref is not output" />
          <Field name="output_content" value={OUTPUT_UNAVAILABLE} />
          <Field name="output_content_status" value={UNAVAILABLE} />
          <Field name="output_recoverability" value={UNRECORDED} />
          {block.truncated ? <Field name="truncated_detail" value={SOURCE_TRUNCATED} /> : null}
          {typeof block.truncated !== 'boolean' ? (
            <Field name="truncation_detail" value={SOURCE_TRUNCATION_UNRECORDED} />
          ) : null}
        </>
      ) : null}
      {block.kind === 'opaque' ? (
        <>
          <Field name="opaque_origin_tag" value={block.opaque_origin_tag} />
          <Field name="byte_len" value={block.byte_len} />
          <Field name="content" value={UNAVAILABLE} />
          <Field name="reason" value={UNRECORDED} />
          <Field name="recoverability" value={UNRECORDED} />
          <Field name="original_content" value={UNRECORDED} />
        </>
      ) : null}
      <Field name="provenance" value={undefined} />
      <Field name="model" value={undefined} />
      <Field name="preset" value={undefined} />
      <Field name="auth_correlation" value={undefined} />
      <SpanList title="matching spans" spans={matchedSpans} spanEvents={spanEvents} />
      <RawJson name="raw canonical JSON" value={block} />
    </details>
  );
}

export function EventInspection({
  event,
  block_count,
  spans,
  spanEvents,
  contextId,
}: {
  event: ContextEvent;
  block_count: number;
  spans: SpanRow[];
  spanEvents: SpanEventRow[];
  contextId: string | undefined;
}) {
  return (
    <details className="inspection inspection--event">
      <summary>Inspect event</summary>
      <Field name="context_id" value={contextId} />
      <Field name="seq" value={event.seq} />
      <Field name="role" value={event.role} />
      <Field name="turn_id" value={event.turn_id} />
      <Field name="input_snap_id" value={event.input_snap_id} />
      <Field name="output_snap_id" value={event.output_snap_id} />
      <Field name="hlc" value={event.hlc ? canonicalJson(event.hlc) : undefined} />
      <Field name="hlc.wall_ms" value={event.hlc?.wall_ms} />
      <Field name="hlc.counter" value={event.hlc?.counter} />
      <Field name="blocks" value={block_count} />
      <Field name="provenance" value={undefined} />
      <Field name="model" value={undefined} />
      <Field name="preset" value={undefined} />
      <Field name="auth_correlation" value={undefined} />
      <SpanList title="matching spans" spans={spans} spanEvents={spanEvents} />
      <RawJson name="raw canonical JSON" value={event} />
    </details>
  );
}

export function EventRows({
  event,
  spans,
  spanEvents,
  contextId,
}: {
  event: ContextEvent;
  spans: SpanRow[];
  spanEvents: SpanEventRow[];
  contextId: string | undefined;
}) {
  const lane = transcriptLaneForRole(event.role);
  const eventSpans = matchingSpansForEvent(event, spans, contextId);
  const eventSpanEvents = matchingSpanEvents(eventSpans, spanEvents);
  const eventClass = `card transcript-row ${lane}${event.role === 'tool' ? ' tool' : ''}`;
  return (
    <>
      <div className={eventClass}>
        <div className="card-head">
          <span className="badge">{event.role}</span>
          <span className="muted mono small">
            #{event.seq} {event.turn_id}
          </span>
        </div>
        <div className="muted mono small">context_id {shown(contextId)}</div>
        <EventInspection
          event={event}
          block_count={event.blocks.length}
          spans={eventSpans}
          spanEvents={eventSpanEvents}
          contextId={contextId}
        />
      </div>
      {event.blocks.map((block, block_index) => (
        <BlockRow
          key={`${event.seq}:${block_index}`}
          event={event}
          block={block}
          block_index={block_index}
          lane={transcriptLaneForRole(event.role)}
          spans={spans}
          spanEvents={spanEvents}
          contextId={contextId}
        />
      ))}
    </>
  );
}

function BlockRow({
  event,
  block,
  block_index,
  lane,
  spans,
  spanEvents,
  contextId,
}: {
  event: ContextEvent;
  block: Block;
  block_index: number;
  lane: LaneClass;
  spans: SpanRow[];
  spanEvents: SpanEventRow[];
  contextId: string | undefined;
}) {
  const isToolBlock = block.kind === 'tool_call' || block.kind === 'tool_result';
  const rowLane: LaneClass = isToolBlock ? 'role-tool' : lane;
  return (
    <div className={`card transcript-row ${rowLane}${isToolBlock ? ' tool' : ''}`}>
      <BlockView block={block} spans={spans} />
      <BlockInspection
        event={event}
        block={block}
        block_index={block_index}
        spans={spans}
        spanEvents={spanEvents}
        contextId={contextId}
      />
    </div>
  );
}

export function BlockView({ block, spans }: { block: Block; spans: SpanRow[] }) {
  switch (block.kind) {
    case 'text':
      return <p className="block-text">{block.text}</p>;
    case 'tool_call': {
      const matched = matchingSpansByCallId(spans, block.call_id);
      const span = matched[0];
      const displayName = displayToolName(block.name);
      return (
        <>
          <div className="card-head">
            <span>
              <span className="badge">tool_call</span>{' '}
              <span className="mono">{displayName.label}</span>{' '}
              <span className="muted mono small">raw {block.name}</span>
            </span>
            <span className="mono tool-duration" title={span ? span.span_id : NO_SPAN}>
              {span ? duration(span) : NO_SPAN}
            </span>
          </div>
          <div className="muted mono small">call_id {shown(block.call_id)}</div>
          <pre className="mono block-pre">{block.args_json}</pre>
        </>
      );
    }
    case 'tool_result': {
      const matched = matchingSpansByCallId(spans, block.call_id);
      const span = matched[0];
      const truncatedKnown = typeof block.truncated === 'boolean';
      return (
        <>
          <div className="card-head">
            <span>
              <span className="badge">tool_result</span>{' '}
              <span className="mono">{block.output_ref}</span>
              {block.truncated ? <span className="muted"> truncated</span> : null}
            </span>
            <span className="mono tool-duration">{span ? duration(span) : NO_SPAN}</span>
          </div>
          <div className="muted mono small">call_id {shown(block.call_id)}</div>
          <div className="muted mono small">
            output_ref {shown(block.output_ref)}; {OUTPUT_UNAVAILABLE}
          </div>
          {block.truncated ? <div className="muted small">{SOURCE_TRUNCATED}</div> : null}
          {!truncatedKnown ? (
            <div className="muted small">{SOURCE_TRUNCATION_UNRECORDED}</div>
          ) : null}
        </>
      );
    }
    case 'opaque':
      return (
        <>
          <span className="badge">opaque</span>{' '}
          <span className="muted mono">
            {block.opaque_origin_tag} ({block.byte_len} bytes)
          </span>
          <div className="muted small">
            content {UNAVAILABLE}; reason {UNRECORDED}
          </div>
        </>
      );
  }
}

export function duration(span: SpanRow): string {
  if (span.end_time_ns === undefined) return 'running';
  const ms = (span.end_time_ns - span.start_time_ns) / 1_000_000;
  return ms >= 1000 ? `${(ms / 1000).toFixed(2)}s` : `${Math.max(1, Math.round(ms))}ms`;
}
