/**
 * Shape of one seeded session transcript.
 *
 * A `SessionSeed` is the fixture author's view of a `context_events` append
 * sequence plus the spans each tool call opened. `buildSessions` materialises it
 * into `ContextEvent[]` + `SpanRow[]`, and the Session view reconstructs the
 * first-person story from exactly those two projections.
 */

import type { Block, ContextEvent, SessionRow } from '../types';

export interface ToolChildSpan {
  name: string;
  duration_ms: number;
  kind?: 'INTERNAL' | 'CLIENT' | 'SERVER';
  attributes?: Record<string, unknown>;
}

export interface ToolSeed {
  name: string;
  args: Record<string, unknown>;
  /** Omit to leave the span open — the card then ticks (`running · 12s`). */
  duration_ms?: number;
  status?: 'OK' | 'ERROR' | 'UNSET';
  output_snap_id?: string;
  attributes?: Record<string, unknown>;
  /** Nested spans, laid end to end inside the parent for the waterfall. */
  children?: ToolChildSpan[];
}

export interface EventSeed {
  role: ContextEvent['role'];
  turn_id: string;
  blocks: Block[];
  input_snap_id?: string;
  output_snap_id?: string;
  /** Seconds after the previous event in this stream. */
  gap_s?: number;
  /** The span opened by the first `tool_call` block of this event. */
  tool?: ToolSeed;
}

export interface SpanEventSeed {
  /** Which event in the stream the milestone is attached to. */
  on: 'first' | 'last';
  name: string;
  attributes?: Record<string, unknown>;
}

export interface SessionSeed {
  session: SessionRow;
  events: EventSeed[];
  spanEvents?: SpanEventSeed[];
}
