/**
 * D. Approvals — `frontend.md` §7 (highest-value surface).
 *
 * Targets the real `app/src/routes/session/ApprovalCards.tsx`:
 *   - `ApprovalCard` renders one ticket or a same-tier batch (checklist);
 *   - `DestructiveApprovalDialog` is the *different shape* for tier 3 (§7.2),
 *     with a typed confirmation and a deliberately inert Enter key.
 *
 * Assertions are safety properties: exact rendered text, exact disabled state,
 * exact RPC payloads, exact call counts. The gateway is injected at the
 * `useGateway` seam (`gatewayHolder`), so the component's real timers, state
 * machine and error handling all execute.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createHarness, makeTicket, resetFixtureCounters, type Harness, type Ticket } from '../test-utils/mockGateway';
import { gatewayHolder } from '../test-utils/appGatewayMock';

// The seam. Read lazily at call time, so hoisting is safe.
vi.mock('@/state/gateway', async () => {
  const actual = await vi.importActual<Record<string, unknown>>('@/state/gateway');
  return {
    ...actual,
    useGateway: () => gatewayHolder.client,
    useGatewayMode: () => 'mock' as const,
  };
});

import { ApprovalCard, DestructiveApprovalDialog } from '@/routes/session/ApprovalCards';
import { tierOf, isAlwaysAsking } from '@/routes/session/approvalRules';
import { renderWithGateway } from '../test-utils/render';

/**
 * Button accessible names.
 *
 * Every action button carries a `<kbd>` shortcut glyph as a child ("Allow ↵",
 * "Deny X"), so an exact `/^allow$/` never matches. These patterns assert the
 * label word is present and correctly distinguished from "Allow for turn".
 */
const ALLOW = /^allow\s*↵?$/i;
const DENY = /^deny(\s*x)?$/i;

/* ------------------------------------------------------------------ */
/* Helpers                                                             */
/* ------------------------------------------------------------------ */

function decideCalls(h: Harness) {
  return h.callsTo('approval.decide');
}

function mountCard(ticketOver: Partial<Ticket>, over: { latencyMs?: number; batch?: boolean; tickets?: Partial<Ticket>[] } = {}) {
  resetFixtureCounters();
  const tickets = (over.tickets ?? [ticketOver]).map((t) => makeTicket(t));
  const harness = createHarness({ seed: { tickets }, latencyMs: over.latencyMs ?? 0 });
  gatewayHolder.client = harness.client;
  const view = renderWithGateway(<ApprovalCard tickets={tickets} batch={over.batch} />, harness.client);
  return { harness, tickets, view, user: userEvent.setup() };
}

function mountDialog(ticketOver: Partial<Ticket>, over: { latencyMs?: number } = {}) {
  resetFixtureCounters();
  const ticket = makeTicket(ticketOver);
  const harness = createHarness({ seed: { tickets: [ticket] }, latencyMs: over.latencyMs ?? 0 });
  gatewayHolder.client = harness.client;
  const onClose = vi.fn();
  const view = renderWithGateway(
    <DestructiveApprovalDialog ticket={ticket} onClose={onClose} onResolved={vi.fn()} />,
    harness.client,
  );
  return { harness, ticket, view, user: userEvent.setup(), onClose };
}

beforeEach(() => {
  vi.useRealTimers();
});

/* ================================================================== */
/* §7.1 Card anatomy                                                  */
/* ================================================================== */

describe('§7.1 card anatomy', () => {
  it('renders the rewritten concrete command verbatim in a $ prompt block', () => {
    const { tickets } = mountCard({
      op: 'fs_rm_r',
      args_human: 'fs_rm_r project_name/fs_1/dist',
      intent: 'remove the previous build output',
      tier: 2,
    });

    const command = screen.getByLabelText('exact command');
    // The command is the contract: byte-identical to `args_human`.
    expect(command.tagName).toBe('PRE');
    expect(command.textContent).toBe(`$ ${tickets[0]!.args_human}`);
  });

  it('places the command above both action buttons in DOM order', () => {
    mountCard({ args_human: 'fs_sed path=a.go', tier: 1 });
    const command = screen.getByLabelText('exact command');
    const deny = screen.getByRole('button', { name: DENY });
    const allow = screen.getByRole('button', { name: ALLOW });

    // §7.1 "shown in full above the buttons" — an ordering guarantee.
    expect(command.compareDocumentPosition(deny) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    expect(command.compareDocumentPosition(allow) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
  });

  it('never truncates the command: no ellipsis class, no details fold', () => {
    const longCommand = `fs_sed path=internal/wal/segment.go --find "${'x'.repeat(400)}" --replace y`;
    mountCard({ args_human: longCommand, tier: 1 });

    const command = screen.getByLabelText('exact command');
    expect(command.textContent!.length).toBeGreaterThan(400);
    expect(command.className).not.toMatch(/truncate|ellipsis/);
    expect(command.closest('details')).toBeNull();
  });

  it('labels the tier so the two shapes are never confusable', () => {
    mountCard({ tier: 1, op: 'fs_sed' });
    expect(screen.getByText('write')).toBeInTheDocument();
    expect(screen.queryByText('destructive')).toBeNull();
  });

  it('marks a Class-2 boxfile op as "write · always asks" and withholds allow-for-turn', () => {
    mountCard({ tier: 1, op: 'boxfile.run_probe', args_human: 'boxfile.run_probe go test ./...' });
    expect(screen.getByText('write · always asks')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /allow for turn/i })).toBeNull();
  });

  it('surfaces the taint chip when the session is tainted', () => {
    mountCard({ tier: 1, tainted_private: 1 });
    expect(screen.getByText(/Private \(tainted\)/i)).toBeInTheDocument();
  });

  it('shows the args hash prefix and the narrowed scopes', () => {
    mountCard({ tier: 1, args_sha256: 'abcdef0123456789', wp_scopes: ['repo/dist', 'repo/tmp'] });
    const meta = screen.getByText(/sha abcdef012345/);
    expect(meta).toBeInTheDocument();
    expect(screen.getByText(/repo\/dist, repo\/tmp/)).toBeInTheDocument();
  });
});

/* ================================================================== */
/* §7.1 Countdown expires to DENY                                     */
/* ================================================================== */

describe('§7.1 countdown expires to DENY', () => {
  it('renders a live countdown and switches to the deny notice on expiry', async () => {
    const { harness, user } = mountCard({ tier: 1, expires_at_ms: Date.now() + 900 });

    expect(screen.getByText(/expires in 00:0/)).toBeInTheDocument();
    await waitFor(() => expect(screen.getByText(/resolves to deny/i)).toBeInTheDocument(), { timeout: 3_000 });

    const allow = screen.getByRole('button', { name: ALLOW });
    const deny = screen.getByRole('button', { name: DENY });
    expect(allow).toBeDisabled();
    expect(deny).toBeDisabled();

    // Clicking disabled controls must not reach the gateway.
    await user.click(allow);
    await user.click(deny);
    expect(decideCalls(harness)).toHaveLength(0);
  });

  it('the expiry copy says denial, never approval', async () => {
    mountCard({ tier: 1, expires_at_ms: Date.now() + 500 });
    await waitFor(() => expect(screen.getByText(/resolves to deny/i)).toBeInTheDocument(), { timeout: 3_000 });
    expect(screen.queryByText(/resolves to allow/i)).toBeNull();
  });

  it('an already-expired ticket mounts in the expired state', () => {
    mountCard({ tier: 1, expires_at_ms: Date.now() - 1_000 });
    expect(screen.getByText(/resolves to deny/i)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: ALLOW })).toBeDisabled();
  });

  it('the countdown hairline is a progressbar whose value is a bounded percentage', async () => {
    mountCard({ tier: 1, expires_at_ms: Date.now() + 5_000 });
    const bar = screen.getByRole('progressbar');
    const value = Number(bar.getAttribute('aria-valuenow'));
    // Pinned ratio domain: a percentage, not a raw second count.
    expect(value).toBeGreaterThanOrEqual(0);
    expect(value).toBeLessThanOrEqual(100);
    // The visible countdown is the authoritative "time left" reading.
    expect(screen.getByText(/expires in 00:0/)).toBeInTheDocument();
  });

  it('the gateway refuses the allow with ErrTicketExpired, matching the UI', async () => {
    const { harness } = mountCard({ tier: 1, expires_at_ms: Date.now() - 1 });
    const err = await harness.client['approval.decide']({ ticket_id: harness.world.tickets[0]!.ticket_id, decision: 'allow_once' }).catch((e) => e);
    expect(err.code).toBe('ErrTicketExpired');
  });
});

/* ================================================================== */
/* §7.1 Intermediate states block double submit                       */
/* ================================================================== */

describe('§7.1 in-place intermediate states block double submit', () => {
  it('shows "Approving…", disables both buttons, and sends exactly one RPC', async () => {
    const { harness, user } = mountCard({ tier: 1, ticket_id: 'tkt_w1' }, { latencyMs: 60 });

    await user.click(screen.getByRole('button', { name: ALLOW }));

    const approving = await screen.findByRole('button', { name: /approving/i });
    expect(approving).toBeDisabled();
    expect(screen.getByRole('button', { name: DENY })).toBeDisabled();

    // A second click while in flight must be inert.
    await user.click(screen.getByRole('button', { name: DENY }));

    await waitFor(() => expect(decideCalls(harness)).toHaveLength(1));
    expect(decideCalls(harness)[0]!.params).toEqual({ ticket_id: 'tkt_w1', decision: 'allow_once' });
  });

  it('shows "Rejecting…" and sends decision="deny" with no typed_confirmation', async () => {
    const { harness, user } = mountCard({ tier: 1, ticket_id: 'tkt_d1' }, { latencyMs: 60 });

    await user.click(screen.getByRole('button', { name: DENY }));
    expect(await screen.findByRole('button', { name: /rejecting/i })).toBeInTheDocument();

    await waitFor(() => expect(decideCalls(harness)).toHaveLength(1));
    expect(decideCalls(harness)[0]!.params).toEqual({ ticket_id: 'tkt_d1', decision: 'deny' });
  });

  it('offers "Allow for turn" on a plain write and sends allow_for_turn', async () => {
    const { harness, user } = mountCard({ tier: 1, op: 'fs_sed', ticket_id: 'tkt_turn' });
    await user.click(screen.getByRole('button', { name: /allow for turn/i }));
    await waitFor(() => expect(decideCalls(harness)).toHaveLength(1));
    expect(decideCalls(harness)[0]!.params).toEqual({ ticket_id: 'tkt_turn', decision: 'allow_for_turn' });
  });

  it('an audit row is pushed for the decision (approvals stay in the narrative)', async () => {
    const { useViewStore } = await import('@/state/stores');
    mountCard({ tier: 1, ticket_id: 'tkt_audit', op: 'fs_sed' });
    const user = userEvent.setup();
    await waitFor(() => expect(screen.getByRole('button', { name: DENY })).toBeInTheDocument());
    await user.click(screen.getByRole('button', { name: DENY }));

    await waitFor(() => expect(useViewStore.getState().audit.length).toBeGreaterThan(0));
    // Copy: "<decision> <count> × <op>" — one line, no toast.
    expect(useViewStore.getState().audit[0]!.text).toBe('denied 1 × Edit');
    expect(useViewStore.getState().audit[0]!.tone).toBe('deny');
  });
});

/* ================================================================== */
/* §7.2 Destructive tier                                              */
/* ================================================================== */

describe('§7.2 destructive tier', () => {
  const destructive = {
    ticket_id: 'tkt_destr',
    tier: 3 as const,
    is_reversible: 0 as const,
    op: 'fs_rm_r',
    args_human: 'fs_rm_r project_name/fs_1/tmp/bench',
    intent: 'free 1.4 GiB of probe artefacts',
  };

  it('renders as a modal dialog with the irreversible marker', () => {
    mountDialog(destructive);
    const dialog = screen.getByRole('dialog');
    expect(dialog).toHaveAttribute('aria-modal', 'true');
    expect(dialog).toHaveTextContent('Irreversible operation');
    expect(dialog).toHaveTextContent('is_reversible = 0');
    // The command is still shown in full inside the dialog.
    expect(screen.getByText(/fs_rm_r project_name\/fs_1\/tmp\/bench/)).toBeInTheDocument();
  });

  it('has no allow-for-turn and no inline allow: only "Allow once" behind the token', () => {
    mountDialog(destructive);
    expect(screen.queryByRole('button', { name: /allow for turn/i })).toBeNull();
    expect(screen.queryByRole('button', { name: ALLOW })).toBeNull();
    expect(screen.getByRole('button', { name: /allow once/i })).toBeDisabled();
  });

  it('plain Enter does not approve', async () => {
    const { harness, user } = mountDialog(destructive);
    const input = screen.getByRole('textbox', { name: /to confirm/i });
    await user.click(input);
    await user.keyboard('{Enter}');
    await user.keyboard('{Enter}');

    await new Promise((r) => setTimeout(r, 40));
    expect(decideCalls(harness)).toHaveLength(0);
    expect(screen.getByRole('button', { name: /allow once/i })).toBeDisabled();
  });

  it('a near-miss token keeps Allow disabled and sends nothing', async () => {
    const { harness, user } = mountDialog(destructive);
    const input = screen.getByRole('textbox', { name: /to confirm/i });
    const allow = screen.getByRole('button', { name: /allow once/i });

    expect(input).toHaveAttribute('placeholder', 'fs_rm_r');

    await user.type(input, 'fs_rm');
    expect(allow).toBeDisabled();
    expect(screen.getByText(/echo: fs_rm ✗/)).toBeInTheDocument();

    await user.click(allow);
    expect(decideCalls(harness)).toHaveLength(0);
  });

  it('the exact token enables Allow once and the RPC carries typed_confirmation', async () => {
    const { harness, user, onClose } = mountDialog(destructive);
    await user.type(screen.getByRole('textbox', { name: /to confirm/i }), 'fs_rm_r');
    expect(screen.getByText(/echo: fs_rm_r ✓/)).toBeInTheDocument();

    const allow = screen.getByRole('button', { name: /allow once/i });
    expect(allow).toBeEnabled();
    await user.click(allow);

    await waitFor(() => expect(decideCalls(harness)).toHaveLength(1));
    expect(decideCalls(harness)[0]!.params).toEqual({
      ticket_id: 'tkt_destr',
      decision: 'allow_once',
      typed_confirmation: 'fs_rm_r',
    });
    await waitFor(() => expect(onClose).toHaveBeenCalled());
  });

  it('a whitespace-padded token is trimmed before matching', async () => {
    const { harness, user } = mountDialog(destructive);
    await user.type(screen.getByRole('textbox', { name: /to confirm/i }), '  fs_rm_r  ');
    expect(screen.getByRole('button', { name: /allow once/i })).toBeEnabled();
    await user.click(screen.getByRole('button', { name: /allow once/i }));
    await waitFor(() => expect(decideCalls(harness)).toHaveLength(1));
    expect(decideCalls(harness)[0]!.params.typed_confirmation).toBe('fs_rm_r');
  });

  it('the gateway itself refuses a destructive allow without the token', async () => {
    const { harness } = mountDialog(destructive);
    const err = await harness.client['approval.decide']({ ticket_id: 'tkt_destr', decision: 'allow_once' }).catch((e) => e);
    expect(err.code).toBe('ErrConfirmationMismatch');
  });

  it('deny is available without typing, and closes the dialog', async () => {
    const { harness, user, onClose } = mountDialog(destructive);
    await user.click(screen.getByRole('button', { name: DENY }));
    await waitFor(() => expect(decideCalls(harness)).toHaveLength(1));
    expect(decideCalls(harness)[0]!.params).toEqual({ ticket_id: 'tkt_destr', decision: 'deny' });
    await waitFor(() => expect(onClose).toHaveBeenCalled());
  });

  it('Escape closes without deciding', async () => {
    const { harness, user, onClose } = mountDialog(destructive);
    await user.keyboard('{Escape}');
    await waitFor(() => expect(onClose).toHaveBeenCalled());
    expect(decideCalls(harness)).toHaveLength(0);
  });
});

/* ================================================================== */
/* §7.3 Egress widening                                              */
/* ================================================================== */

describe('§7.3 typed egress', () => {
  const egress = {
    ticket_id: 'tkt_egress01',
    tier: 3 as const,
    is_reversible: 0 as const,
    op: 'pkg_registry',
    args_human: 'pkg_registry fetch compress@v1.17.10 --proxy proxy.golang.org',
    tainted_private: 1 as const,
    egress: {
      hosts: ['proxy.golang.org'],
      access_mode: 'mutating',
      typed_token: 'proxy.golang.org',
      invariant: 'Tainted session may not egress to public_only endpoint',
      payload_class: 'public_only',
    },
  };

  it('states the invariant verbatim and shows the payload facts', () => {
    mountDialog(egress);
    const dialog = screen.getByRole('dialog');
    expect(dialog).toHaveTextContent('Tainted session may not egress to public_only endpoint');
    expect(dialog).toHaveTextContent('public_only');
    expect(dialog).toHaveTextContent('proxy.golang.org');
    expect(dialog).toHaveTextContent('mutating');
  });

  it('requires the endpoint name, not the op name', async () => {
    const { harness, user } = mountDialog(egress);
    const input = screen.getByRole('textbox', { name: /to confirm/i });
    expect(input).toHaveAttribute('placeholder', 'proxy.golang.org');

    // Typing the op is a near-miss: a habitual keypress must not clear a taint gate.
    await user.type(input, 'pkg_registry');
    expect(screen.getByRole('button', { name: /allow once/i })).toBeDisabled();

    await user.clear(input);
    await user.type(input, 'proxy.golang.org');
    expect(screen.getByRole('button', { name: /allow once/i })).toBeEnabled();

    await user.click(screen.getByRole('button', { name: /allow once/i }));
    await waitFor(() => expect(decideCalls(harness)).toHaveLength(1));
    expect(decideCalls(harness)[0]!.params.typed_confirmation).toBe('proxy.golang.org');
  });

  it('the gateway rejects the op name as a confirmation token', async () => {
    const { harness } = mountDialog(egress);
    await expect(
      harness.client['approval.decide']({ ticket_id: 'tkt_egress01', decision: 'allow_once', typed_confirmation: 'pkg_registry' }),
    ).rejects.toMatchObject({ code: 'ErrConfirmationMismatch' });
  });
});

/* ================================================================== */
/* §7.2 Batch checklist                                              */
/* ================================================================== */

describe('§7.2 batch review', () => {
  const writes: Partial<Ticket>[] = [
    { ticket_id: 't1', tier: 1, op: 'fs_sed', args_human: 'fs_sed a.go' },
    { ticket_id: 't2', tier: 1, op: 'fs_tee', args_human: 'fs_tee b.go' },
    { ticket_id: 't3', tier: 1, op: 'fs_mv', args_human: 'fs_mv c.go d.go' },
  ];

  it('renders one checked row per ticket, in ticket order', () => {
    mountCard(writes[0]!, { batch: true, tickets: writes });
    const boxes = screen.getAllByRole('checkbox') as HTMLInputElement[];
    expect(boxes).toHaveLength(3);
    expect(boxes.every((b) => b.checked)).toBe(true);

    // Each row shows its op and its full command, so a reviewer sees exactly what
    // they are batching. `getAllByText` because the op also appears inside
    // `fs_sed a.go` (the command starts with the op name).
    const rows = document.querySelectorAll('.approval-batch-row');
    expect(rows).toHaveLength(3);
    expect(rows[0]!.textContent).toContain('fs_sed');
    expect(rows[0]!.textContent).toContain('fs_sed a.go');
    expect(rows[1]!.textContent).toContain('fs_tee b.go');
    expect(rows[2]!.textContent).toContain('fs_mv c.go d.go');
  });

  it('an excluded row is never sent in the decide loop', async () => {
    const { harness, user } = mountCard(writes[0]!, { batch: true, tickets: writes });

    const boxes = screen.getAllByRole('checkbox') as HTMLInputElement[];
    await user.click(boxes[1]!);
    expect((screen.getAllByRole('checkbox') as HTMLInputElement[])[1]!.checked).toBe(false);

    await user.click(screen.getByRole('button', { name: ALLOW }));
    await waitFor(() => expect(decideCalls(harness)).toHaveLength(2));
    expect(decideCalls(harness).map((c) => c.params.ticket_id)).toEqual(['t1', 't3']);
  });

  it('a batch approves one ticket at a time (one RPC per included row)', async () => {
    const { harness, user } = mountCard(writes[0]!, { batch: true, tickets: writes.slice(0, 2) });
    await user.click(screen.getByRole('button', { name: ALLOW }));
    await waitFor(() => expect(decideCalls(harness)).toHaveLength(2));
    expect(decideCalls(harness).map((c) => c.params.ticket_id)).toEqual(['t1', 't2']);
  });

  it('a single ticket is not rendered as a checklist even with batch=true', () => {
    mountCard(writes[0]!, { batch: true, tickets: [writes[0]!] });
    expect(screen.queryAllByRole('checkbox')).toHaveLength(0);
  });

  it('the tier partition keeps destructives out of the batchable set', () => {
    // `tierOf` is what the route-level grouping depends on, so assert it directly:
    // a destructive ticket must never be classified into the batchable set.
    const write = makeTicket({ tier: 1, is_reversible: 1 });
    const class2 = makeTicket({ tier: 2, is_reversible: 1, op: 'boxfile.run_probe' });
    const destructiveByTier = makeTicket({ tier: 3, is_reversible: 1 });
    const destructiveByReversibility = makeTicket({ tier: 1, is_reversible: 0 });

    expect(tierOf(write)).toBe('write');
    expect(tierOf(class2)).toBe('write');
    expect(tierOf(destructiveByTier)).toBe('destructive');
    // `is_reversible = 0` alone is enough to upgrade, whatever the tier number says.
    expect(tierOf(destructiveByReversibility)).toBe('destructive');
    // Class 2 always asks, so it never gets an "allow for turn".
    expect(isAlwaysAsking(class2)).toBe(true);
    expect(isAlwaysAsking(write)).toBe(false);
  });
});