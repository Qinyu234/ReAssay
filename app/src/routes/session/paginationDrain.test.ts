import { describe, expect, it } from 'vitest';
import type { ContextEvent, SpanEventRow, SpanRow, Ticket } from '../../gateway/types';
import type { ContextReadResult } from '../../gateway/client';
import {
  drainApprovalList,
  drainContextEvents,
  drainTraceQuery,
  PAGE_LIMIT,
} from './paginationDrain';

function event(seq: number): ContextEvent {
  return {
    seq,
    role: 'user',
    blocks: [{ kind: 'text', text: `event ${seq}` }],
    turn_id: `t${seq}`,
  };
}

function span(i: number): SpanRow {
  return {
    trace_id: `trace_${i}`,
    span_id: `span_${i}`,
    name: `span ${i}`,
    kind: 'INTERNAL',
    start_time_ns: i,
    hlc_wall_ms: i,
    hlc_counter: i,
    tainted_private: 0,
    status_code: 'OK',
  };
}

function spanEvent(i: number, span_id: string): SpanEventRow {
  return { event_id: i, span_id, name: `event ${i}`, time_ns: i, hlc_wall_ms: i, hlc_counter: i };
}

function ticket(i: number): Ticket {
  return {
    ticket_id: `tk_${i}`,
    session_id: 's_01',
    op: 'fs_cat',
    args_human: `read ${i}`,
    args_sha256: `sha_${i}`,
    tier: 0,
    is_reversible: 1,
    tainted_private: 0,
    wp_scopes: ['/workspace'],
    expires_at_ms: i,
    args_json: null,
  };
}

function chunks<T>(rows: T[], size = PAGE_LIMIT): T[][] {
  const pages: T[][] = [];
  for (let i = 0; i < rows.length; i += size) pages.push(rows.slice(i, i + size));
  return pages;
}

describe('pagination draining', () => {
  it('PAGE_LIMIT stays at the checked 200 maximum', () => {
    expect(PAGE_LIMIT).toBe(200);
  });

  it('drains context reads beyond 200, accumulates seq order, and preserves boundary_seq', async () => {
    const source = Array.from({ length: 450 }, (_, i) => event(i + 1)).reverse();
    const sourcePages = chunks(source);
    const calls: Array<string | undefined> = [];
    let nextCursor = 0;
    const result = await drainContextEvents(async (cursor): Promise<ContextReadResult> => {
      calls.push(cursor);
      const pageIndex = cursor ? Number(cursor) : 0;
      const items = sourcePages[pageIndex] ?? [];
      const has_more = pageIndex + 1 < sourcePages.length;
      const response: ContextReadResult = { items, boundary_seq: 450, has_more };
      if (has_more) response.next_cursor = String(++nextCursor);
      return response;
    });

    expect(result.items).toHaveLength(450);
    expect(result.items.map((e) => e.seq)).toEqual(Array.from({ length: 450 }, (_, i) => i + 1));
    expect(result.boundary_seq).toBe(450);
    expect(result.has_more).toBe(false);
    expect(result.next_cursor).toBeUndefined();
    expect(calls).toEqual([undefined, '1', '2']);
  });

  it('drains trace query pages beyond 200, accumulating items + matching events', async () => {
    const spans = Array.from({ length: 450 }, (_, i) => span(i + 1));
    const spanPages = chunks(spans);
    const calls: Array<string | undefined> = [];
    const result = await drainTraceQuery(async (cursor) => {
      calls.push(cursor);
      const pageIndex = cursor ? Number(cursor.slice(1)) : 0;
      const items = spanPages[pageIndex] ?? [];
      const has_more = pageIndex + 1 < spanPages.length;
      const response = {
        items,
        events: items.flatMap((s) => [spanEvent(Number(s.span_id.slice(5)) * 2, s.span_id)]),
        has_more,
      };
      if (has_more) return { ...response, next_cursor: `p${pageIndex + 1}` };
      return response;
    });

    expect(result.items).toHaveLength(450);
    expect(result.events).toHaveLength(450);
    expect(result.events.map((e) => e.event_id)).toEqual(
      Array.from({ length: 450 }, (_, i) => (i + 1) * 2),
    );
    expect(result.has_more).toBe(false);
    expect(result.next_cursor).toBeUndefined();
    expect(calls).toEqual([undefined, 'p1', 'p2']);
  });

  it('drains paged approval lists beyond 200 without changing decision fields', async () => {
    const rows = Array.from({ length: 450 }, (_, i) => ticket(i + 1));
    const pages = chunks(rows);
    const result = await drainApprovalList(async (cursor) => {
      const pageIndex = cursor ? Number(cursor) : 0;
      const has_more = pageIndex + 1 < pages.length;
      const response = { items: pages[pageIndex] ?? [], has_more };
      if (has_more) return { ...response, next_cursor: String(pageIndex + 1) };
      return response;
    });
    expect(result.items).toHaveLength(450);
    expect(result.items[0]?.ticket_id).toBe('tk_1');
    expect(result.items[449]?.ticket_id).toBe('tk_450');
    expect(result.items[0]?.args_json).toBeNull();
  });

  it('fails loudly instead of silently stopping when has_more lacks next_cursor', async () => {
    await expect(
      drainContextEvents(async () => ({ items: [], boundary_seq: 0, has_more: true })),
    ).rejects.toThrow(/has_more=true but next_cursor is unrecorded/);
    await expect(
      drainTraceQuery(async () => ({ items: [], events: [], has_more: true })),
    ).rejects.toThrow(/has_more=true but next_cursor is unrecorded/);
  });

  it('propagates known read failures to callers for per-section unavailable rendering', async () => {
    await expect(
      drainContextEvents(async () => {
        throw new Error('context read failed');
      }),
    ).rejects.toThrow('context read failed');
    await expect(
      drainTraceQuery(async () => {
        throw new Error('trace read failed');
      }),
    ).rejects.toThrow('trace read failed');
  });
});
