import type { Page } from '../../gateway/client';
import type { ContextReadResult } from '../../gateway/client';
import type { ContextEvent, SpanEventRow, SpanRow } from '../../gateway/types';
import type { Ticket } from '../../gateway/types';

export const PAGE_LIMIT = 200;

export interface DrainedContextEvents {
  items: ContextEvent[];
  boundary_seq: number;
  has_more: boolean;
  next_cursor?: string;
}

export interface DrainedTrace {
  items: SpanRow[];
  events: SpanEventRow[];
  has_more: boolean;
  next_cursor?: string;
}

export interface DrainedList<T> {
  items: T[];
  has_more: boolean;
  next_cursor?: string;
}

export type ContextReadPage = (cursor: string | undefined) => Promise<ContextReadResult>;
export type TraceQueryPage = (
  cursor: string | undefined,
) => Promise<Page<SpanRow> & { events: SpanEventRow[] }>;
export type PageFetcher<T> = (cursor: string | undefined) => Promise<Page<T>>;

function requireNextCursor(
  hasMore: boolean,
  nextCursor: string | undefined,
  section: string,
): void {
  if (hasMore && !nextCursor) {
    throw new Error(
      `${section}: has_more=true but next_cursor is unrecorded; cannot drain pagination`,
    );
  }
}

/**
 * Drain every page of a context.read stream, accumulating events in seq order.
 * `boundary_seq` is taken from the recorded page value; it is never inferred.
 */
export async function drainContextEvents(readPage: ContextReadPage): Promise<DrainedContextEvents> {
  let cursor: string | undefined;
  const items: ContextEvent[] = [];
  let boundary_seq = 0;
  let boundaryRecorded = false;
  let has_more = false;
  let next_cursor: string | undefined;
  do {
    const page = await readPage(cursor);
    items.push(...page.items);
    if (typeof page.boundary_seq === 'number') {
      boundary_seq = boundaryRecorded
        ? Math.max(boundary_seq, page.boundary_seq)
        : page.boundary_seq;
      boundaryRecorded = true;
    }
    has_more = page.has_more;
    next_cursor = page.next_cursor;
    requireNextCursor(has_more, next_cursor, 'context.read');
    cursor = has_more ? next_cursor : undefined;
  } while (has_more);
  items.sort((a, b) => a.seq - b.seq);
  return { items, boundary_seq, has_more, next_cursor };
}

/** Drain every trace.query page, accumulating span `items` + matching `events`. */
export async function drainTraceQuery(readPage: TraceQueryPage): Promise<DrainedTrace> {
  let cursor: string | undefined;
  const items: SpanRow[] = [];
  const events: SpanEventRow[] = [];
  let has_more = false;
  let next_cursor: string | undefined;
  do {
    const page = await readPage(cursor);
    items.push(...page.items);
    events.push(...page.events);
    has_more = page.has_more;
    next_cursor = page.next_cursor;
    requireNextCursor(has_more, next_cursor, 'trace.query');
    cursor = has_more ? next_cursor : undefined;
  } while (has_more);
  items.sort((a, b) => a.start_time_ns - b.start_time_ns || a.span_id.localeCompare(b.span_id));
  events.sort((a, b) => a.event_id - b.event_id);
  return { items, events, has_more, next_cursor };
}

/** Drain every page of a `{items,has_more,next_cursor}` list endpoint. */
export async function drainPagedList<T>(
  readPage: PageFetcher<T>,
  section: string,
): Promise<DrainedList<T>> {
  let cursor: string | undefined;
  const items: T[] = [];
  let has_more = false;
  let next_cursor: string | undefined;
  do {
    const page = await readPage(cursor);
    items.push(...page.items);
    has_more = page.has_more;
    next_cursor = page.next_cursor;
    requireNextCursor(has_more, next_cursor, section);
    cursor = has_more ? next_cursor : undefined;
  } while (has_more);
  return { items, has_more, next_cursor };
}

export async function drainApprovalList(
  readPage: PageFetcher<Ticket>,
): Promise<DrainedList<Ticket>> {
  return drainPagedList(readPage, 'approval.list');
}
