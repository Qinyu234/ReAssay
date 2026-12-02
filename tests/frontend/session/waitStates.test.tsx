/**
 * C. Session / wait states — `frontend.md` §4.2, §7.3, §8.
 *
 * `WaitStateSurface` is the switchboard: each of the four `sessions.wait_state`
 * values renders a *distinct* surface with distinct affordances. The tests below
 * assert what a human can actually do in each state, because "the pill changed
 * colour" is not a behavior.
 *
 * Also covered here: `ToolCallCard`'s mandatory duration (§4.2) — the field whose
 * absence makes a 40 s tool call read as the model thinking.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import {
  createHarness,
  makeSession,
  makeTicket,
  resetFixtureCounters,
  type SessionRow,
  type SpanRow,
  type Ticket,
} from '../test-utils/mockGateway';
import { gatewayHolder } from '../test-utils/appGatewayMock';

vi.mock('@/state/gateway', async () => {
  const actual = await vi.importActual<Record<string, unknown>>('@/state/gateway');
  return { ...actual, useGateway: () => gatewayHolder.client, useGatewayMode: () => 'mock' as const };
});

import { WaitStateSurface } from '@/routes/session/WaitStateSurface';
import { ToolCallCard, mergeOccurrences, type ToolOccurrence } from '@/routes/session/ToolCallCard';
import { renderWithGateway } from '../test-utils/render';

beforeEach(() => {
  vi.useRealTimers();
  // Reset the view store between tests: wait-overrides and audit rows persist in
  // module state and would leak across cases.
  return import('@/state/stores').then(({ useViewStore }) => {
    useViewStore.setState({ waitOverrides: {}, audit: [], followLive: true });
  });
});

/* ------------------------------------------------------------------ */
/* The four wait states                                                */
/* ------------------------------------------------------------------ */

describe('§4.2 the four wait states render distinct surfaces', () => {
  function mount(session: SessionRow, spans: SpanRow[] = [], tickets: Ticket[] = []) {
    resetFixtureCounters();
    const harness = createHarness({ seed: { sessions: [session], spans, tickets } });
    gatewayHolder.client = harness.client;
    const onResolved = vi.fn();
    renderWithGateway(<WaitStateSurface session={session} spans={spans} onResolved={onResolved} />, harness.client);
    return { harness, onResolved, user: userEvent.setup() };
  }

  it('Ready shows the turn, model and context — and offers no decision', () => {
    mount(makeSession({ wait_state: 'Ready', active_turn_id: 'turn_7', tainted_private: 1 }));

    expect(screen.getByText('Ready')).toBeInTheDocument();
    expect(screen.getByText(/turn_7/)).toBeInTheDocument();
    expect(screen.getByText(/deepseek-chat/)).toBeInTheDocument();
    expect(screen.getByText(/ctx_01/)).toBeInTheDocument();
    // Taint is visible on the ready strip (§7.3: taint must never be invisible).
    expect(screen.getByText('tainted_private')).toBeInTheDocument();

    // Nothing approvable, nothing to resume.
    expect(screen.queryByRole('button', { name: /allow|deny|resume/i })).toBeNull();
  });

  it('WaitingTool shows a persistent strip with a detach affordance and elapsed time', async () => {
    const spy: SpanRow = {
      span_id: 'sp_1',
      session_id: 's_01',
      name: 'boxfile.run_probe',
      kind: 'INTERNAL',
      start_time_ns: 1_000_000,
      attributes: {},
      // No end_time_ns ⇒ the span is open.
    };
    const { user } = mount(
      makeSession({ wait_state: 'WaitingTool', wait_reason_json: { argv: ['go', 'test', './...'], slot: 'slot_3' } }),
      [spy],
    );

    expect(screen.getByText('boxfile.run_probe')).toBeInTheDocument();
    expect(screen.getByText(/go test \.\/\.\.\./)).toBeInTheDocument();
    // The elapsed label is present (never a spinner with no number).
    expect(document.querySelector('.wait-strip__elapsed')?.textContent).toMatch(/\d/);

    const detach = screen.getByRole('button', { name: /detach/i });
    await user.click(detach);
    // Detaching removes the detail row; the strip itself stays put.
    expect(screen.getByRole('button', { name: /re-attach/i })).toBeInTheDocument();
    expect(document.querySelector('.wait-strip__detail')).toBeNull();
    // And the tool name is still on screen: the panel never blocks.
    expect(screen.getByText('boxfile.run_probe')).toBeInTheDocument();
  });

  it('WaitingTool surfaces the stale_verification chip when the head moved', () => {
    const spy: SpanRow = {
      span_id: 'sp_1',
      session_id: 's_01',
      name: 'boxfile.run_probe',
      kind: 'INTERNAL',
      start_time_ns: 1,
      attributes: {},
    };
    mount(makeSession({ wait_state: 'WaitingTool', wait_reason_json: { stale_verification: true } }), [spy]);
    expect(screen.getByText('stale_verification')).toBeInTheDocument();
  });

  it('WaitingHuman renders approval cards and separates destructives from writes', async () => {
    const tickets = [
      makeTicket({ ticket_id: 'w1', tier: 1, session_id: 's_01', op: 'fs_sed', args_human: 'fs_sed a.go' }),
      makeTicket({ ticket_id: 'd1', tier: 3, is_reversible: 0, session_id: 's_01', op: 'git.push', args_human: 'git push origin main' }),
    ];
    mount(makeSession({ wait_state: 'WaitingHuman' }), [], tickets);

    // The header counts each bucket: batchable writes, always-ask singles, destructives.
    await waitFor(() => expect(screen.getByText(/1 write · 0 always-ask · 1 destructive/)).toBeInTheDocument());

    // The write is an inline card with real buttons…
    expect(screen.getByText('fs_sed a.go')).toBeInTheDocument();
    // Exact name: the button's text node is "Allow" plus a kbd shortcut glyph.
    expect(screen.getByRole('button', { name: /^allow\s*↵?$/i })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /^deny/i })).toBeInTheDocument();

    // …the destructive is a stub that only opens the typed dialog.
    expect(screen.getByText('destructive · never batched')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /review/i })).toBeInTheDocument();

    // Opening it produces the different shape.
    await userEvent.setup().click(screen.getByRole('button', { name: /review/i }));
    const dialog = await screen.findByRole('dialog');
    expect(within(dialog).getByText('Irreversible operation')).toBeInTheDocument();
    expect(within(dialog).getByRole('button', { name: /allow once/i })).toBeDisabled();
  });

  it('WaitingHuman with nothing pending says so, and never auto-approves', async () => {
    mount(makeSession({ wait_state: 'WaitingHuman' }));
    await waitFor(() =>
      expect(screen.getByText(/no pending tickets/i)).toBeInTheDocument(),
    );
    expect(screen.getByText(/Nothing here is\s+auto-approved/i)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /^allow$/i })).toBeNull();
  });

  it('Stopped shows the reason, the linked span, and a Resume gated on acknowledgement', async () => {
    const halted: SpanRow = {
      span_id: 'sp_err',
      session_id: 's_01',
      name: 'fs_sed',
      kind: 'INTERNAL',
      start_time_ns: 1,
      end_time_ns: 2,
      status_code: 'ERROR',
      attributes: {},
    };
    const { harness, user } = mount(
      makeSession({
        wait_state: 'Stopped',
        wait_reason_json: {
          kind: 'conflict.scoped_halt',
          branch_id: 'br_main',
          base_snap_id: 'snap_10',
          head_snap_id: 'snap_11',
          detail: 'the branch head moved under an in-flight write',
        },
      }),
      [halted],
    );

    expect(screen.getByText('Stopped')).toBeInTheDocument();
    expect(screen.getByText(/conflict\.scoped_halt/)).toBeInTheDocument();
    expect(screen.getByText(/snap_11/)).toBeInTheDocument();
    // The linked span is named, so the human can open it.
    expect(screen.getByText(/sp_err/)).toBeInTheDocument();

    const resume = screen.getByRole('button', { name: /resume session/i });
    expect(resume).toBeDisabled();

    await user.click(screen.getByRole('checkbox'));
    expect(resume).toBeEnabled();

    // Resuming is an explicit human action; it flips the view override to Ready.
    await user.click(resume);
    expect(await screen.findByText('Ready')).toBeInTheDocument();
    // And it does NOT call the gateway: no auto-resume RPC exists.
    expect(harness.callsTo('session.get')).toHaveLength(0);
  });

  it('Stopped never auto-resumes on its own', async () => {
    mount(makeSession({ wait_state: 'Stopped', wait_reason_json: { kind: 'halt' } }));
    // Wait past a plausible auto-resume delay.
    await new Promise((r) => setTimeout(r, 120));
    expect(screen.getByText('Stopped')).toBeInTheDocument();
    expect(screen.queryByText('Ready')).toBeNull();
  });
});

/* ------------------------------------------------------------------ */
/* ToolCallCard duration                                              */
/* ------------------------------------------------------------------ */

describe('§4.2 ToolCallCard duration is mandatory', () => {
  const occ = (over: Partial<ToolOccurrence> = {}): ToolOccurrence => ({
    callId: 'call_1',
    name: 'boxfile.run_probe',
    args: { cmd: 'go test ./...' },
    span: { span_id: 'sp_1', name: 'boxfile.run_probe', kind: 'INTERNAL', start_time_ns: 0, end_time_ns: 40_000_000_000, attributes: {} },
    seq: 1,
    ...over,
  });

  function mount(occurrences: ToolOccurrence[]) {
    resetFixtureCounters();
    const harness = createHarness();
    gatewayHolder.client = harness.client;
    renderWithGateway(<ToolCallCard occurrences={occurrences} />, harness.client);
    return { harness, user: userEvent.setup() };
  }

  it('renders the completed span duration, not a placeholder', () => {
    mount([occ()]);
    const duration = document.querySelector('.tool-card__duration');
    // 40 s span ⇒ a real time reading.
    expect(duration?.textContent).toMatch(/40(\.0)?s|00:40/);
    expect(duration?.getAttribute('title')).toBe('span.end_time_ns − span.start_time_ns');
  });

  it('an open span renders "running" plus a ticking elapsed value', () => {
    mount([
      occ({
        span: {
          span_id: 'sp_1',
          name: 'boxfile.run_probe',
          kind: 'INTERNAL',
          start_time_ns: performance.now() * 1e6 - 5_000 * 1e6,
          attributes: {},
        },
      }),
    ]);
    expect(screen.getByText('running')).toBeInTheDocument();
    // Duration is still present while open — that is the whole point of §4.2.
    expect(document.querySelector('.tool-card__duration')?.textContent).toMatch(/\d/);
  });

  it('the duration element exists even for a zero-length span', () => {
    mount([
      occ({ span: { span_id: 'sp_1', name: 'fs_cat', kind: 'INTERNAL', start_time_ns: 5, end_time_ns: 5, attributes: {} } }),
    ]);
    expect(document.querySelector('.tool-card__duration')).not.toBeNull();
    expect(document.querySelector('.tool-card__duration')!.textContent).toMatch(/\d/);
  });

  it('merges consecutive identical calls and shows ×N', () => {
    mount([occ({ callId: 'a', seq: 1 }), occ({ callId: 'b', seq: 2 }), occ({ callId: 'c', seq: 3 })]);
    expect(screen.getByText('×3')).toBeInTheDocument();
    // Only the merged summary is shown until expanded.
    expect(screen.queryByText('seq 1')).toBeNull();
  });

  it('expanding a merged card lists each occurrence with its own duration', async () => {
    const { user } = mount([
      occ({ callId: 'a', seq: 1 }),
      occ({ callId: 'b', seq: 2, span: { span_id: 'sp_2', name: 'x', start_time_ns: 0, end_time_ns: 2_000_000_000 } }),
    ]);
    await user.click(screen.getByText('×2'));
    expect(screen.getByText('seq 1')).toBeInTheDocument();
    expect(screen.getByText('seq 2')).toBeInTheDocument();
    const rows = document.querySelectorAll('.tool-card__occurrence');
    expect(rows).toHaveLength(2);
    // Each occurrence carries a duration reading.
    for (const row of rows) expect(row.textContent).toMatch(/\d/);
  });

  it('show the full input, not a summary', () => {
    mount([occ({ args: { path: 'internal/wal/segment.go', start_line: 120, end_line: 200 } })]);
    expect(screen.getByText(/internal\/wal\/segment\.go/)).toBeInTheDocument();
    expect(screen.getByText(/120/)).toBeInTheDocument();
  });

  it('mergeOccurrences only merges maximal runs of the same (name, args)', () => {
    const mk = (callId: string, name: string, args: Record<string, unknown>): ToolOccurrence => ({
      callId,
      name,
      args,
      span: null,
      seq: Number(callId.replace(/\D/g, '')) || 0,
    });
    const groups = mergeOccurrences([
      mk('c1', 'fs_cat', { path: 'a' }),
      mk('c2', 'fs_cat', { path: 'a' }),
      mk('c3', 'fs_cat', { path: 'b' }), // different args ⇒ breaks the run
      mk('c4', 'fs_cat', { path: 'a' }), // same as c1 but not adjacent ⇒ new group
    ]);
    expect(groups.map((g) => g.length)).toEqual([2, 1, 1]);
    expect(groups.flat().map((o) => o.callId)).toEqual(['c1', 'c2', 'c3', 'c4']);
  });
});
