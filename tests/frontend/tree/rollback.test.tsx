/**
 * E. Time Tree — `frontend.md` §6.4: rollback renders as a FORWARD commit.
 *
 * The single most misrepresented thing in a history UI is a rewind. ReAssay's
 * contract is that the tip never draws backward: `eh.rollback_to` returns a
 * `new_snap_id` and the head advances *forward* to it, with a ghost line back to
 * the target. These tests assert:
 *
 *   1. crossed irreversible rows are listed BEFORE confirming (consequence is
 *      visible, not discovered);
 *   2. crossing them requires a typed token, and Enter is inert;
 *   3. another branch's node cannot be rewound ("fork instead");
 *   4. the success state reports the head moving forward, never backward.
 */
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createHarness, makeTx, resetFixtureCounters, type TxLogRow } from '../test-utils/mockGateway';
import { gatewayHolder } from '../test-utils/appGatewayMock';

vi.mock('@/state/gateway', async () => {
  const actual = await vi.importActual<Record<string, unknown>>('@/state/gateway');
  return { ...actual, useGateway: () => gatewayHolder.client, useGatewayMode: () => 'mock' as const };
});

import { RollbackDialog } from '@/routes/tree/TreeDialogs';
import { renderWithGateway } from '../test-utils/render';

beforeEach(() => {
  vi.useRealTimers();
});

function irreversible(over: Partial<TxLogRow> = {}): TxLogRow {
  return makeTx({
    is_reversible: 0,
    changed_path_count: 0,
    descriptor_json: JSON.stringify({ kind: 'external_effect', note: 'pushed to shared remote' }),
    ...over,
  });
}

function mountDialog(anchor: TxLogRow, rows: TxLogRow[], branchId = 'br_main') {
  resetFixtureCounters();
  const harness = createHarness({ seed: { tx: rows } });
  gatewayHolder.client = harness.client;
  const onClose = vi.fn();
  const onDone = vi.fn();
  renderWithGateway(
    <RollbackDialog anchor={anchor} rows={rows} branchId={branchId} onClose={onClose} onDone={onDone} />,
    harness.client,
  );
  return { harness, onClose, onDone, user: userEvent.setup() };
}

describe('§6.4 crossed irreversibles are pre-computed and visible', () => {
  it('lists every irreversible row after the target, before any confirmation', () => {
    const rows = [
      makeTx({ tx_seq: 1, hlc_wall_ms: 1000 }),
      irreversible({ tx_seq: 2, hlc_wall_ms: 2000 }),
      makeTx({ tx_seq: 3, hlc_wall_ms: 3000 }),
      irreversible({ tx_seq: 4, hlc_wall_ms: 4000 }),
    ];
    mountDialog(rows[0]!, rows);

    const crossed = document.querySelectorAll('.rollback-crossed__row');
    expect(crossed).toHaveLength(2);
    expect(screen.getByText(/tx #2/)).toBeInTheDocument();
    expect(screen.getByText(/tx #4/)).toBeInTheDocument();
    // The descriptor note is shown, so the human knows *what* cannot be undone.
    expect(screen.getAllByText(/pushed to shared remote/).length).toBe(2);
  });

  it('says the rewind is fully compensable when nothing irreversible is crossed', () => {
    const rows = [makeTx({ tx_seq: 1, hlc_wall_ms: 1000 }), makeTx({ tx_seq: 2, hlc_wall_ms: 2000 })];
    mountDialog(rows[0]!, rows);
    expect(screen.getByText(/none — this rewind is fully compensable/)).toBeInTheDocument();
    // And no typed confirmation is demanded.
    expect(screen.queryByPlaceholderText(/^[0-9a-f]{4}$/)).toBeNull();
  });

  it('ignores irreversible rows BELOW the target (they are not crossed)', () => {
    const rows = [
      irreversible({ tx_seq: 1, hlc_wall_ms: 1000 }),
      makeTx({ tx_seq: 2, hlc_wall_ms: 2000 }),
      makeTx({ tx_seq: 3, hlc_wall_ms: 3000 }),
    ];
    mountDialog(rows[1]!, rows);
    expect(document.querySelectorAll('.rollback-crossed__row')).toHaveLength(0);
    expect(screen.getByText(/none — this rewind is fully compensable/)).toBeInTheDocument();
  });

  it('ignores irreversible rows on another branch', () => {
    const rows = [
      makeTx({ tx_seq: 1, hlc_wall_ms: 1000, branch_id: 'br_main' }),
      irreversible({ tx_seq: 2, hlc_wall_ms: 2000, branch_id: 'br_probe' }),
      makeTx({ tx_seq: 3, hlc_wall_ms: 3000, branch_id: 'br_main' }),
    ];
    mountDialog(rows[0]!, rows);
    expect(document.querySelectorAll('.rollback-crossed__row')).toHaveLength(0);
  });
});

describe('§6.4 typed confirmation when crossing irreversibles', () => {
  const rows = [
    makeTx({ tx_seq: 1, hlc_wall_ms: 1000, new_snap_id: 'snap_0001' }),
    irreversible({ tx_seq: 2, hlc_wall_ms: 2000 }),
  ];

  it('Rewind is disabled until the short snap id is typed', async () => {
    const { user } = mountDialog(rows[0]!, rows);
    const rewind = screen.getByRole('button', { name: /rewind/i });
    expect(rewind).toBeDisabled();

    const input = document.querySelector('.dialog__confirm input') as HTMLInputElement;
    expect(input).toBeInTheDocument();
    // The expected token is the short snap id shown to the user.
    expect(input.placeholder).toBe('0001');

    await user.type(input, '000');
    expect(screen.getByRole('button', { name: /rewind/i })).toBeDisabled();
    expect(screen.getByText(/echo: 000 ✗/)).toBeInTheDocument();

    await user.type(input, '1');
    expect(screen.getByRole('button', { name: /rewind/i })).toBeEnabled();
    expect(screen.getByText(/echo: 0001 ✓/)).toBeInTheDocument();
  });

  it('plain Enter in the confirmation field does not submit', async () => {
    const { harness, user } = mountDialog(rows[0]!, rows);
    const input = document.querySelector('.dialog__confirm input') as HTMLInputElement;
    await user.click(input);
    await user.type(input, '0001');
    await user.keyboard('{Enter}');

    await new Promise((r) => setTimeout(r, 60));
    // Enter is explicitly preventDefault'd, so the RPC is never issued.
    expect(harness.callsTo('eh.rollback_to')).toHaveLength(0);
  });

  it('a full snap id is accepted as an alternative to the short id', async () => {
    const { harness, user } = mountDialog(rows[0]!, rows);
    const input = document.querySelector('.dialog__confirm input') as HTMLInputElement;
    await user.type(input, 'snap_0001');
    const rewind = screen.getByRole('button', { name: /rewind/i });
    expect(rewind).toBeEnabled();
    await user.click(rewind);
    await waitFor(() => expect(harness.callsTo('eh.rollback_to')).toHaveLength(1));
  });
});

describe('§6.4 only the current branch head lane is rewindable', () => {
  it('a node from another branch says "fork instead" and cannot be rewound', () => {
    const anchor = makeTx({ tx_seq: 5, branch_id: 'br_probe', hlc_wall_ms: 5000 });
    mountDialog(anchor, [anchor], 'br_main');

    expect(screen.getByText(/fork it instead/i)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /rewind/i })).toBeDisabled();
    expect(screen.getByRole('button', { name: /rewind/i })).toHaveAttribute('title', 'fork instead');
  });

  it('the same node on its own branch is rewindable', () => {
    const anchor = makeTx({ tx_seq: 5, branch_id: 'br_main', hlc_wall_ms: 5000 });
    mountDialog(anchor, [anchor], 'br_main');
    expect(screen.queryByText(/fork it instead/i)).toBeNull();
    expect(screen.getByRole('button', { name: /rewind/i })).toBeEnabled();
  });
});

describe('§6.4 rollback renders as a FORWARD compensating commit', () => {
  it('sends the target tx_seq and the chosen scope, then reports the head moving forward', async () => {
    const rows = [makeTx({ tx_seq: 1, hlc_wall_ms: 1000 }), makeTx({ tx_seq: 2, hlc_wall_ms: 2000 })];
    const { harness, user, onDone } = mountDialog(rows[0]!, rows);

    // Default scope is `both` (§6.4 step 4).
    const both = screen.getByRole('radio', { name: /both/i }) as HTMLInputElement;
    expect(both.checked).toBe(true);

    await user.click(screen.getByRole('button', { name: /rewind/i }));
    await waitFor(() => expect(harness.callsTo('eh.rollback_to')).toHaveLength(1));

    expect(harness.callsTo('eh.rollback_to')[0]!.params).toEqual({
      object: { kind: 'both', ref: 'br_main' },
      target: { tx_seq: 1 },
      principal_token: 'ui-human-plane',
    });

    // The result copy states forward motion explicitly.
    await waitFor(() => expect(screen.getByText(/head advanced forward/i)).toBeInTheDocument());
    expect(screen.getByText(/never drew backward: append-only history stays append-only/)).toBeInTheDocument();

    // And the head really did advance past where it was.
    await waitFor(() => expect(harness.world.head_snap_id).toMatch(/^snap_rb_/), { timeout: 2_000 });
    void onDone;
  });

  it('the scope radio maps to the pinned object kind', async () => {
    const cases = [
      ['workspace only', 'workspace'],
      ['conversation only', 'conversation'],
      ['both', 'both'],
    ] as const;

    for (const [label, kind] of cases) {
      const rows = [makeTx({ tx_seq: 1, hlc_wall_ms: 1000 }), makeTx({ tx_seq: 2, hlc_wall_ms: 2000 })];
      const { harness, user, view } = (() => {
        const r = mountDialog(rows[0]!, rows);
        return { ...r, view: undefined };
      })();

      await user.click(screen.getByRole('radio', { name: new RegExp(label, 'i') }));
      await user.click(screen.getByRole('button', { name: /rewind/i }));
      await waitFor(() => expect(harness.callsTo('eh.rollback_to')).toHaveLength(1));
      expect(harness.callsTo('eh.rollback_to')[0]!.params.object).toEqual({ kind, ref: 'br_main' });
      void view;
      // Unmount happens via cleanup between renders inside this test; use a fresh
      // harness per case by resetting the module's client.
      document.body.innerHTML = '';
    }
  });

  it('a gateway error is surfaced with its human copy and leaves the dialog open', async () => {
    const rows = [makeTx({ tx_seq: 1, hlc_wall_ms: 1000 })];
    resetFixtureCounters();
    const harness = createHarness({
      seed: { tx: rows },
      failWith: [{ method: 'eh.rollback_to', err: 'ErrCrossesIrreversible', detail: { tx_seq: 2 } }],
    });
    gatewayHolder.client = harness.client;
    const onClose = vi.fn();
    renderWithGateway(
      <RollbackDialog anchor={rows[0]!} rows={rows} branchId="br_main" onClose={onClose} onDone={vi.fn()} />,
      harness.client,
    );
    const user = userEvent.setup();

    await user.click(screen.getByRole('button', { name: /rewind/i }));
    await waitFor(() => expect(screen.getByText(/type the snapshot id to continue/i)).toBeInTheDocument());
    expect(onClose).not.toHaveBeenCalled();
  });
});
