import { expect, test, type Page } from '@playwright/test';
import { readFileSync } from 'node:fs';
import { renderToStaticMarkup } from 'react-dom/server';
import type { Block, ContextEvent, SpanEventRow, SpanRow } from '../src/gateway/types';
import { EventRows } from '../src/routes/session/Inspection';
import { displayToolName } from '../src/routes/session/toolDisplay';

const appCss = readFileSync(new URL('../src/styles/app.css', import.meta.url), 'utf8');
const UNRECORDED = 'unrecorded';
const contextId = 'ctx_full_visibility';
const longText = `${'full-line '.repeat(1000)}\nsecond line ${'x'.repeat(5000)} tail-marker`;
const longArgs = JSON.stringify({
  path: 'a'.repeat(5000),
  query: 'needle',
  nested: { keep: true },
});

function span(overrides: Partial<SpanRow> = {}): SpanRow {
  return {
    trace_id: 'trace_1',
    span_id: 'span_1',
    name: 'tool.call',
    kind: 'CLIENT',
    start_time_ns: 1_000_000,
    hlc_wall_ms: 10,
    hlc_counter: 3,
    session_id: 's_01',
    branch_id: 'br_main',
    context_id: contextId,
    context_seq: 7,
    tainted_private: 0,
    status_code: 'OK',
    end_time_ns: 2_000_000,
    attributes: { call_id: 'call_1', full: 'y'.repeat(2000), nested: { retained: true } },
    ...overrides,
  };
}

function spanEvent(overrides: Partial<SpanEventRow> = {}): SpanEventRow {
  return {
    event_id: 99,
    span_id: 'span_1',
    name: 'tool.completed',
    time_ns: 1_500_000,
    hlc_wall_ms: 11,
    hlc_counter: 4,
    attributes: { full_event_value: 'z'.repeat(2000) },
    ...overrides,
  };
}

function event(role: ContextEvent['role'], blocks: Block[], seq = 7): ContextEvent {
  return { seq, role, blocks, turn_id: `turn_${seq}` };
}

function renderEvents(
  entries: ContextEvent[],
  spans: SpanRow[] = [],
  spanEvents: SpanEventRow[] = [],
  passedContextId: string | undefined = contextId,
): string {
  return renderToStaticMarkup(
    <div className="transcript-body">
      {entries.map((entry) => (
        <EventRows
          key={entry.seq}
          event={entry}
          spans={spans}
          spanEvents={spanEvents}
          contextId={passedContextId}
        />
      ))}
    </div>,
  );
}

async function show(page: Page, html: string): Promise<void> {
  await page.setContent(`<html><head><style>${appCss}</style></head><body>${html}</body></html>`);
}

test('full content + event/block + matching span/event fields + raw canonical JSON + keyboard + responsive + no truncation', async ({
  page,
}) => {
  const fullEvent = event('assistant', [{ kind: 'text', text: longText }]);
  fullEvent.input_snap_id = 'snap_in';
  fullEvent.output_snap_id = 'snap_out';
  fullEvent.hlc = { wall_ms: 123, counter: 4 };
  await show(page, renderEvents([fullEvent], [span()], [spanEvent()]));
  await page.setViewportSize({ width: 480, height: 800 });

  const eventDetails = page.locator('details.inspection--event').first();
  await eventDetails.locator('summary').focus();
  await page.keyboard.press('Enter');
  await expect(eventDetails).toHaveJSProperty('open', true);

  const fullRenderedText = await page.locator('.block-text').first().textContent();
  expect(fullRenderedText).toBe(longText);
  expect(fullRenderedText).not.toContain('…');
  expect(fullRenderedText).not.toContain('truncated');

  const blockDetails = page.locator('details.inspection--block').first();
  await blockDetails.locator('summary').focus();
  await page.keyboard.press('Enter');
  await expect(blockDetails).toHaveJSProperty('open', true);
  expect(await blockDetails.locator('.raw-json').textContent()).toContain('tail-marker');

  const eventText = (await eventDetails.textContent()) ?? '';
  for (const field of [
    'context_id',
    'seq',
    'role',
    'turn_id',
    'input_snap_id',
    'output_snap_id',
    'hlc',
    'hlc.wall_ms',
    'hlc.counter',
    'blocks',
    'provenance',
    'model',
    'preset',
    'auth_correlation',
    'raw canonical JSON',
    'matching spans',
    contextId,
    'snap_in',
    'snap_out',
    '123',
    '4',
    UNRECORDED,
  ]) {
    expect(eventText).toContain(field);
  }
  const eventRaw = (await eventDetails.locator('.raw-json').last().textContent()) ?? '';
  const eventRawJson = JSON.parse(eventRaw) as {
    blocks: Array<{ text: string }>;
    input_snap_id: string;
    output_snap_id: string;
  };
  expect(eventRawJson.blocks[0]?.text).toBe(longText);
  expect(eventRawJson.input_snap_id).toBe('snap_in');
  expect(eventRawJson.output_snap_id).toBe('snap_out');

  const matching = eventDetails.locator('.inspection-span').first();
  const matchingText = (await matching.textContent()) ?? '';
  for (const field of [
    'trace_id',
    'span_id',
    'parent_span_id',
    'name',
    'kind',
    'start_time_ns',
    'hlc_wall_ms',
    'hlc_counter',
    'session_id',
    'branch_id',
    'context_id',
    'context_seq',
    'tx_seq',
    'input_snap_id',
    'tainted_private',
    'status_code',
    'end_time_ns',
    'output_snap_id',
    'attributes',
    'span_1',
    'trace_1',
    'tool.call',
    'CLIENT',
    UNRECORDED,
  ]) {
    expect(matchingText).toContain(field);
  }
  expect(await matching.locator('.raw-json').first().textContent()).toContain('y'.repeat(2000));

  const matchingEvent = matching.locator('.inspection-span-event').first();
  const matchingEventText = (await matchingEvent.textContent()) ?? '';
  for (const field of [
    'event_id',
    'span_id',
    'name',
    'time_ns',
    'hlc_wall_ms',
    'hlc_counter',
    'attributes',
    '99',
    'tool.completed',
    'z'.repeat(2000),
  ]) {
    expect(matchingEventText).toContain(field);
  }

  const transcriptHidden = await page.locator('.transcript-row').evaluateAll((rows) =>
    rows.flatMap((row) => {
      const style = getComputedStyle(row);
      return [style.overflow, style.overflowX, style.overflowY].filter(
        (value) => value === 'hidden' || value === 'clip',
      );
    }),
  );
  expect(transcriptHidden).toEqual([]);

  const preStyles = await page
    .locator('.block-text, .block-pre, .inspection-pre')
    .evaluateAll((nodes) =>
      nodes.map((node) => {
        const style = getComputedStyle(node);
        return {
          overflow: style.overflow,
          overflowX: style.overflowX,
          overflowY: style.overflowY,
          maxHeight: style.maxHeight,
          textOverflow: style.textOverflow,
          webkitLineClamp: style.webkitLineClamp,
        };
      }),
    );
  expect(preStyles.length).toBeGreaterThan(0);
  for (const style of preStyles) {
    expect(style.overflow).not.toBe('hidden');
    expect(style.overflowX).not.toBe('hidden');
    expect(style.overflowY).not.toBe('hidden');
    expect(style.maxHeight === 'none' || style.maxHeight === '').toBe(true);
    expect(style.textOverflow).not.toBe('ellipsis');
    expect(style.webkitLineClamp).toBe('none');
  }
});

test('tool_call raw name + display name + full args_json + block_index + context_id', async ({
  page,
}) => {
  const block: Block = {
    kind: 'tool_call',
    call_id: 'call_1',
    name: 'fs_cat',
    args_json: longArgs,
  };
  await show(page, renderEvents([event('assistant', [block])], [span()], [spanEvent()]));

  const blockDetails = page.locator('details.inspection--block', { hasText: 'fs_cat' }).last();
  const toolRow = blockDetails.locator('..');
  await expect(toolRow).toHaveClass(/role-tool/);
  await expect(toolRow).toHaveClass(/\btool\b/);
  await expect(toolRow).toContainText('fs_cat');
  await expect(toolRow).toContainText(displayToolName('fs_cat').label);
  expect(await page.locator('.block-pre').first().textContent()).toBe(longArgs);

  await blockDetails.locator('summary').focus();
  await page.keyboard.press('Enter');
  const text = (await blockDetails.textContent()) ?? '';
  for (const field of [
    'name',
    'fs_cat',
    'display_name',
    displayToolName('fs_cat').label,
    'args_json',
    'a'.repeat(5000),
    'call_1',
    'block_index',
    '0',
    'context_id',
    contextId,
    'matching spans',
  ]) {
    expect(text).toContain(field);
  }
  expect(await blockDetails.locator('.args-json').textContent()).toBe(longArgs);
  expect(await blockDetails.locator('.args-json').textContent()).not.toContain('…');
});

test('tool_result explicit output unavailable + truncated known states + output_ref is not output', async ({
  page,
}) => {
  for (const truncated of [true, false]) {
    const block: Block = {
      kind: 'tool_result',
      call_id: 'call_1',
      output_ref: `output_ref_${truncated}`,
      truncated,
    };
    await show(page, renderEvents([event('tool', [block])], [span()], [spanEvent()]));
    const resultDetails = page
      .locator('details.inspection--block', { hasText: `output_ref_${truncated}` })
      .last();
    const resultBlockRow = resultDetails.locator('..');
    await expect(resultBlockRow).toContainText(`output_ref_${truncated}`);
    await expect(resultBlockRow).toContainText('unavailable in current projection');
    await resultDetails.locator('summary').focus();
    await page.keyboard.press('Enter');
    const text = (await resultDetails.textContent()) ?? '';
    for (const field of [
      'call_id',
      'call_1',
      'output_ref',
      `output_ref_${truncated}`,
      'truncated',
      String(truncated),
    ]) {
      expect(text).toContain(field);
    }
    expect(text).toContain('unavailable in current projection');
    expect(text).toContain('output_ref is not output');
    expect(text).toContain('output_recoverability');
    expect(text).toContain('unrecorded');
    if (truncated) {
      expect(text).toContain('source output marked truncated; recoverability unrecorded');
      await expect(resultBlockRow).toContainText('truncated');
      await expect(resultBlockRow).toContainText(
        'source output marked truncated; recoverability unrecorded',
      );
    } else {
      expect(text).not.toContain('source output marked truncated; recoverability unrecorded');
    }
  }

  const malformed = { kind: 'tool_result', call_id: 'call_x', output_ref: 'opaque_ref' } as Block;
  await show(page, renderEvents([event('tool', [malformed])]));
  const resultDetails = page.locator('details.inspection--block', { hasText: 'opaque_ref' }).last();
  await resultDetails.locator('summary').click();
  const text = (await resultDetails.textContent()) ?? '';
  expect(text).toContain('unavailable in current projection');
  expect(text).toContain('source truncation unrecorded');
  expect(text).toContain('unrecorded');
});

test('opaque blocks show tag/byte_len + unrecorded/unavailable, no invented reasoning', async ({
  page,
}) => {
  const block: Block = { kind: 'opaque', opaque_origin_tag: 'provider_x', byte_len: 12345 };
  await show(page, renderEvents([event('assistant', [block])]));
  const details = page.locator('details.inspection--block', { hasText: 'provider_x' }).last();
  await expect(details.locator('..')).toContainText('provider_x');
  await expect(details.locator('..')).toContainText('12345 bytes');
  await expect(details.locator('..')).toContainText('unrecorded');
  await expect(details.locator('..')).toContainText('unavailable');
  await details.locator('summary').click();
  const text = (await details.textContent()) ?? '';
  for (const field of [
    'opaque_origin_tag',
    'byte_len',
    'provider_x',
    '12345',
    'unrecorded',
    'unavailable',
  ]) {
    expect(text).toContain(field);
  }
  expect(text).not.toContain('chain-of-thought');
  expect(text).not.toContain('invented reasoning'); // harness check; production says not invented reasoning
});

test('event order/content preserved; system_summary maps to model lane; tool events + blocks are centered top-level tool rows', async ({
  page,
}) => {
  const events: ContextEvent[] = [
    event('user', [{ kind: 'text', text: 'human one' }], 1),
    event('assistant', [{ kind: 'text', text: 'model one' }], 2),
    event(
      'assistant',
      [{ kind: 'tool_call', call_id: 'call_1', name: 'fs_cat', args_json: '{}' }],
      3,
    ),
    event(
      'tool',
      [{ kind: 'tool_result', call_id: 'call_1', output_ref: 'o', truncated: false }],
      4,
    ),
    event('system_summary', [{ kind: 'text', text: 'summary one' }], 5),
    event('user', [{ kind: 'text', text: 'human two' }], 6),
  ];
  await show(page, renderEvents(events));
  const body = page.locator('.transcript-body');
  const renderedText = (await body.textContent()) ?? '';
  let last = -1;
  for (const needle of [
    'human one',
    'model one',
    'tool_call',
    'tool_result',
    'summary one',
    'human two',
  ]) {
    const next = renderedText.indexOf(needle);
    expect(next).toBeGreaterThan(last);
    last = next;
  }
  expect(await page.locator('.role-system_summary').count()).toBe(0);
  expect(
    await body
      .locator('.transcript-row.role-assistant .block-text', { hasText: 'summary one' })
      .count(),
  ).toBe(1);

  const selector = ':scope > .transcript-row.role-tool, :scope > .transcript-row.tool';
  expect((await body.locator(selector).all()).length).toBeGreaterThanOrEqual(3);
  for (const row of await body.locator(selector).all()) {
    expect(await row.evaluate((node) => getComputedStyle(node).alignSelf)).toBe('center');
  }
});

test('missing optional event fields + matching span fields render unrecorded; no span remains distinct', async ({
  page,
}) => {
  await show(
    page,
    renderEvents([event('assistant', [{ kind: 'text', text: 'x' }])], [], [], undefined),
  );
  const details = page.locator('details.inspection--event').first();
  await details.locator('summary').click();
  const text = (await details.textContent()) ?? '';
  expect(text).toContain('unrecorded');
  expect(text).toContain('no span');
  expect(text).toContain('input_snap_id');
  expect(text).toContain('output_snap_id');
  expect(text).toContain('hlc');
  expect(text).toContain('context_id');
});
