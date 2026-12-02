/**
 * Approval *batch* gate behavior — `frontend.md` §7.2 (revised),
 * `spec/ui/ApprovalGate.tla`.
 *
 * The correction that matters: `Approve all visible` is **disabled**
 * — not merely guarded — while any destructive ticket is in view. A live button
 * behind a check is what TLA+ config `ApprovalGate_FlatBatch` catches as
 * `DestructiveOnlyViaTyped` violating.
 *
 * Also covered: a tainted-session batch requires the typed token, and the token
 * is the session id (so it cannot be satisfied by habit).
 *
 * These drive the pure rules module *and* the rendered control, because a
 * correct predicate wired to an always-enabled button is still a bypass.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createHarness, makeTicket, resetFixtureCounters, type Ticket } from '../test-utils/mockGateway';
import { gatewayHolder } from '../test-utils/appGatewayMock';

vi.mock('@/state/gateway', async () => {
  const actual = await vi.importActual<Record<string, unknown>>('@/state/gateway');
  return { ...actual, useGateway: () => gatewayHolder.client, useGatewayMode: () => 'mock' as const };
});

import {
  batchConfirmationToken,
  batchNeedsTypedConfirmation,
  canApproveAllVisible,
  isBatchable,
  isDestructive,
  partitionTickets,
  tierOf,
} from '@/routes/session/approvalRules';
import { ApprovalsRoute } from '@/routes/approvals/ApprovalsRoute';
import { renderWithGateway } from '../test-utils/render';

beforeEach(async () => {
  vi.useRealTimers();
  const { useViewStore } = await import('@/state/stores');
  useViewStore.setState({ audit: [] });
});

const write = (over: Partial<Ticket> = {}) => makeTicket({ tier: 1, is_reversible: 1, ...over });
const destructive = (over: Partial<Ticket> = {}) =>
  makeTicket({ tier: 3, is_reversible: 0, op: 'git.push', args_human: 'git push origin main', ...over });

/* ================================================================== */
/* The rule, as predicates                                            */
/* ================================================================== */

describe('§7.2 the batch rule is structurally enforced', () => {
  it('a destructive ticket is never batchable, whatever its tier number says', () => {
    resetFixtureCounters();
    const byTier = destructive({ ticket_id: 'a', tier: 3, is_reversible: 1 });
    const byReversibility = destructive({ ticket_id: 'b', tier: 2, is_reversible: 0 });

    for (const t of [byTier, byReversibility]) {
      expect(isDestructive(t)).toBe(true);
      expect(tierOf(t)).toBe('destructive');
      expect(isBatchable(t)).toBe(false);
    }
  });

  it('a Class-2 boxfile op is non-destructive but never batched (it always asks)', () => {
    const class2 = makeTicket({ tier: 2, is_reversible: 1, op: 'boxfile.run_probe' });
    expect(isDestructive(class2)).toBe(false);
    // Batchable requires "not always-asking" as well as "not destructive".
    expect(isBatchable(class2)).toBe(false);
  });

  it('partition puts destructive in its own bucket and batchable in the checklist', () => {
    resetFixtureCounters();
    const tickets = [
      write({ ticket_id: 'w1', op: 'fs_sed' }),
      write({ ticket_id: 'w2', op: 'fs_tee' }),
      makeTicket({ ticket_id: 'c2', tier: 2, op: 'boxfile.run_probe' }),
      destructive({ ticket_id: 'd1' }),
    ];
    const p = partitionTickets(tickets);

    expect(p.batchable.map((t) => t.ticket_id)).toEqual(['w1', 'w2']);
    expect(p.singles.map((t) => t.ticket_id)).toEqual(['c2']);
    expect(p.destructive.map((t) => t.ticket_id)).toEqual(['d1']);
    // Every ticket lands in exactly one bucket.
    expect(p.batchable.length + p.singles.length + p.destructive.length).toBe(tickets.length);
  });

  it('canApproveAllVisible is false while any destructive ticket is in view', () => {
    resetFixtureCounters();
    const writes = [write({ ticket_id: 'w1' }), write({ ticket_id: 'w2' })];
    expect(canApproveAllVisible(writes)).toBe(true);

    // One destructive ticket appearing anywhere in view disables the control,
    // even though it is not in the batchable selection.
    expect(canApproveAllVisible([...writes, destructive({ ticket_id: 'd1' })])).toBe(false);
  });

  it('canApproveAllVisible is false with nothing batchable, even without destructives', () => {
    resetFixtureCounters();
    expect(canApproveAllVisible([])).toBe(false);
    expect(canApproveAllVisible([makeTicket({ tier: 2, is_reversible: 1, op: 'boxfile.run_probe' })])).toBe(false);
  });

  it('a tainted batch needs the typed token, and the token is the session id', () => {
    resetFixtureCounters();
    const tainted = [write({ ticket_id: 'w1', tainted_private: 1, session_id: 's_42' })];
    expect(batchNeedsTypedConfirmation(tainted)).toBe(true);
    expect(batchConfirmationToken(tainted)).toBe('s_42');

    const clean = [write({ ticket_id: 'w2', tainted_private: 0, session_id: 's_42' })];
    expect(batchNeedsTypedConfirmation(clean)).toBe(false);
  });
});

/* ================================================================== */
/* The rendered control                                              */
/* ================================================================== */

describe('§7.2 `Approve all visible` is DISABLED, not guarded', () => {
  async function mountRoute(tickets: Ticket[]) {
    resetFixtureCounters();
    const harness = createHarness({ seed: { tickets, sessions: [] } });
    gatewayHolder.client = harness.client;
    const { useCursorStore } = await import('@/state/stores');
    useCursorStore.setState({ wp_id: 'wp_test', branch_id: 'br_main' });
    renderWithGateway(<ApprovalsRoute />, harness.client);
    return { harness, user: userEvent.setup() };
  }

  it('is enabled with two batchable writes and sends one decide per row', async () => {
    const tickets = [
      write({ ticket_id: 'w1', op: 'fs_sed', args_human: 'fs_sed a.go', session_id: 's_01' }),
      write({ ticket_id: 'w2', op: 'fs_tee', args_human: 'fs_tee b.go', session_id: 's_01' }),
    ];
    const { harness, user } = await mountRoute(tickets);

    const button = await screen.findByRole('button', { name: /approve all visible/i });
    expect(button).toBeEnabled();
    expect(button).toHaveTextContent('Approve all visible (2)');

    await user.click(button);
    await waitFor(() => expect(harness.callsTo('approval.decide')).toHaveLength(2));
    expect(harness.callsTo('approval.decide').map((c) => c.params.ticket_id)).toEqual(['w1', 'w2']);
    // No typed token for an untainted batch.
    for (const call of harness.callsTo('approval.decide')) {
      expect(call.params.typed_confirmation).toBeUndefined();
    }
  });

  it('is DISABLED when a destructive ticket is in view, and the reason is stated', async () => {
    const tickets = [
      write({ ticket_id: 'w1', op: 'fs_sed', args_human: 'fs_sed a.go', session_id: 's_01' }),
      destructive({ ticket_id: 'd1', session_id: 's_01' }),
    ];
    const { harness, user } = await mountRoute(tickets);

    const button = await screen.findByRole('button', { name: /approve all visible/i });
    expect(button).toBeDisabled();
    expect(button).toHaveAttribute(
      'title',
      'Disabled while a destructive ticket is in view: no batch path may include an is_reversible = 0 op',
    );

    // Clicking does nothing at all — no RPC for any ticket, including the write.
    await user.click(button);
    expect(harness.callsTo('approval.decide')).toHaveLength(0);
  });

  it('the batch selection never contains the destructive ticket', async () => {
    const tickets = [
      write({ ticket_id: 'w1', op: 'fs_sed', args_human: 'fs_sed a.go', session_id: 's_01' }),
      write({ ticket_id: 'w2', op: 'fs_tee', args_human: 'fs_tee b.go', session_id: 's_01' }),
      destructive({ ticket_id: 'd1', args_human: 'git push origin main', session_id: 's_01' }),
    ];
    await mountRoute(tickets);

    const button = await screen.findByRole('button', { name: /approve all visible/i });
    // The count reflects the batchable subset only, never the destructive one.
    expect(button).toHaveTextContent('Approve all visible (2)');
    expect(button).not.toHaveTextContent('(3)');
  });

  it('a tainted batch renders the typed field and stays disabled until the token matches', async () => {
    const tickets = [
      write({ ticket_id: 'w1', op: 'fs_sed', args_human: 'fs_sed a.go', session_id: 's_77', tainted_private: 1 }),
      write({ ticket_id: 'w2', op: 'fs_tee', args_human: 'fs_tee b.go', session_id: 's_77', tainted_private: 1 }),
    ];
    const { harness, user } = await mountRoute(tickets);

    const input = await screen.findByLabelText('typed confirmation for tainted batch');
    expect(input).toHaveAttribute('placeholder', 'type s_77');

    const button = screen.getByRole('button', { name: /approve all visible/i });
    // Present in the selection, but the taint gate keeps it disabled.
    expect(button).toBeDisabled();

    await user.type(input, 's_7');
    expect(button).toBeDisabled();
    // Nothing was sent while the token was wrong.
    expect(harness.callsTo('approval.decide')).toHaveLength(0);

    await user.clear(input);
    await user.type(input, 's_77');
    expect(button).toBeEnabled();

    await user.click(button);
    await waitFor(() => expect(harness.callsTo('approval.decide')).toHaveLength(2));
    // The typed token travels with every row of the batch.
    for (const call of harness.callsTo('approval.decide')) {
      expect(call.params.typed_confirmation).toBe('s_77');
    }
  });

  it('a tainted batch containing a destructive ticket stays disabled (taint cannot unlock it)', async () => {
    const tickets = [
      write({ ticket_id: 'w1', op: 'fs_sed', session_id: 's_77', tainted_private: 1 }),
      destructive({ ticket_id: 'd1', session_id: 's_77', tainted_private: 1 }),
    ];
    const { harness, user } = await mountRoute(tickets);

    const input = await screen.findByLabelText('typed confirmation for tainted batch');
    await user.type(input, 's_77');

    const button = screen.getByRole('button', { name: /approve all visible/i });
    // Even with a correct token, the destructive presence keeps it disabled.
    expect(button).toBeDisabled();

    await user.click(button);
    expect(harness.callsTo('approval.decide')).toHaveLength(0);
  });

  it('an irreversible row is marked "never batched" and offers only a review affordance', async () => {
    const tickets = [destructive({ ticket_id: 'd1', session_id: 's_01' })];
    await mountRoute(tickets);

    expect(await screen.findByText('destructive · never batched')).toBeInTheDocument();
    // No batch control exists at all when nothing is batchable.
    expect(screen.queryByRole('button', { name: /approve all visible/i })).toBeNull();
    // The destructive row can still be opened for a typed decision.
    expect(screen.getByRole('button', { name: /review|deny|allow once/i })).toBeInTheDocument();
  });
});
