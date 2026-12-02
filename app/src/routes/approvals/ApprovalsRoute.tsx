/**
 * `/approvals` — the human gate inbox (`frontend.md` §3, §7.2).
 *
 * Grouped by session because a decision is made in the context of one run, and
 * because the batch rule is per-session. The corrected rule is enforced by
 * `approvalRules.ts` and surfaced honestly in the UI:
 *
 *  - `Approve all visible` acts **only** on the batchable (non-destructive,
 *    non-always-asking) selection in this session;
 *  - it is **disabled while any destructive ticket is in view** — the affordance
 *    must never sit next to something it cannot include;
 *  - a tainted-session batch still requires the typed token before it fires.
 *
 * The rail badge and this page read the same `approval.list`.
 */

import { useMemo, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import type { Ticket } from '../../gateway/types';
import { useApprovals, useSessions } from '../../state/queries';
import { useGateway } from '../../state/gateway';
import { useCursorStore, useViewStore } from '../../state/stores';
import { StatusBar } from '../../shell/StatusBar';
import { css } from '../../theme/css';
import { ApprovalCard, DestructiveApprovalDialog } from '../session/ApprovalCards';
import {
  batchConfirmationToken,
  batchNeedsTypedConfirmation,
  canApproveAllVisible,
  partitionTickets,
} from '../session/approvalRules';

export function ApprovalsRoute() {
  const wpId = useCursorStore((s) => s.wp_id);
  const approvals = useApprovals('pending');
  const sessions = useSessions(wpId);
  const qc = useQueryClient();
  const audit = useViewStore((s) => s.audit);
  const [confirming, setConfirming] = useState<Ticket | null>(null);

  const groups = useMemo(() => {
    const bySession = new Map<string, Ticket[]>();
    for (const ticket of approvals.data?.items ?? []) {
      const list = bySession.get(ticket.session_id) ?? [];
      list.push(ticket);
      bySession.set(ticket.session_id, list);
    }
    return [...bySession.entries()].map(([sessionId, tickets]) => ({
      sessionId,
      tickets,
      ...partitionTickets(tickets),
    }));
  }, [approvals.data]);

  const allVisible = useMemo(() => groups.flatMap((group) => group.tickets), [groups]);
  const destructiveInView = allVisible.some(
    (ticket) => ticket.tier === 3 || ticket.is_reversible === 0,
  );
  const batchable = useMemo(() => groups.flatMap((group) => group.batchable), [groups]);

  const refresh = () => {
    void qc.invalidateQueries({ queryKey: ['approvals'] });
    void qc.invalidateQueries({ queryKey: ['sessions'] });
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', minHeight: 0 }}>
      <div className="route-toolbar">
        <span className="codicon codicon-shield" aria-hidden />
        Approvals
        <span className="dim">·</span>
        <span className="mono">{allVisible.length} pending</span>
        {destructiveInView ? (
          <>
            <span className="dim">·</span>
            <span className="chip chip--destructive">destructive in view</span>
          </>
        ) : null}
        <ApproveAllControl
          selection={batchable}
          disabled={!canApproveAllVisible(allVisible)}
          onResolved={refresh}
        />
      </div>

      <div className="approvals-scroll">
        <div className="approvals-column">
          {approvals.isLoading ? (
            <div className="ghost-region" style={{ height: 120 }}>
              reading exec_tickets…
            </div>
          ) : groups.length === 0 ? (
            <div className="empty-state">
              <div>
                <div className="empty-state__title">No pending approvals</div>
                <div className="muted">
                  Read-tier operations never produce a card. Writes ask each time; destructive
                  operations ask every time, alone, through the typed dialog.
                </div>
              </div>
            </div>
          ) : (
            groups.map((group) => (
              <section key={group.sessionId} className="approval-group">
                <header className="approval-group__head">
                  <span className="mono">{group.sessionId}</span>
                  <span className="dim">·</span>
                  <span className="mono dim">
                    {sessions.data?.items.find((s) => s.session_id === group.sessionId)
                      ?.branch_id ?? '—'}
                  </span>
                  <span className="dim">·</span>
                  <span className="mono dim">
                    {sessions.data?.items.find((s) => s.session_id === group.sessionId)
                      ?.wait_state ?? '—'}
                  </span>
                  <span
                    className="chip chip--taint"
                    style={{ marginLeft: 'auto' }}
                    title="tainted_private"
                  >
                    Private (tainted)
                  </span>
                </header>

                {group.batchable.length > 0 ? (
                  <ApprovalCard
                    tickets={group.batchable}
                    batch={group.batchable.length > 1}
                    onResolved={refresh}
                  />
                ) : null}

                {group.singles.map((ticket) => (
                  <ApprovalCard key={ticket.ticket_id} tickets={[ticket]} onResolved={refresh} />
                ))}

                {/* Destructive tickets: one card each, and only ever the dialog path. */}
                {group.destructive.map((ticket) => (
                  <DestructiveStub
                    key={ticket.ticket_id}
                    ticket={ticket}
                    onReview={() => setConfirming(ticket)}
                  />
                ))}
              </section>
            ))
          )}

          {audit.length > 0 ? <AuditLog entries={audit} /> : null}
        </div>
      </div>

      {confirming ? (
        <DestructiveApprovalDialog
          ticket={confirming}
          onClose={() => setConfirming(null)}
          onResolved={refresh}
        />
      ) : null}

      <StatusBar detail="approval inbox · admin token · human plane only" />
    </div>
  );
}

/**
 * `Approve all visible`. Its disabled state carries the reason, so the control
 * teaches the rule instead of silently refusing.
 */
function ApproveAllControl({
  selection,
  disabled,
  onResolved,
}: {
  selection: Ticket[];
  disabled: boolean;
  onResolved: () => void;
}) {
  const gateway = useGateway();
  const pushAudit = useViewStore((s) => s.pushAudit);
  const [typed, setTyped] = useState('');
  const [busy, setBusy] = useState(false);
  const needsTyped = batchNeedsTypedConfirmation(selection);
  const expected = batchConfirmationToken(selection);
  const confirmed = !needsTyped || typed.trim() === expected;

  if (selection.length === 0) return null;

  const approve = async () => {
    if (disabled || !confirmed || busy) return;
    setBusy(true);
    try {
      for (const ticket of selection) {
        await gateway['approval.decide']({
          ticket_id: ticket.ticket_id,
          decision: 'allow_once',
          typed_confirmation: needsTyped ? typed.trim() : undefined,
        });
      }
      pushAudit({ text: `approved ${selection.length} visible tickets`, tone: 'ok' });
      setTyped('');
      onResolved();
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="approve-all">
      {needsTyped ? (
        <input
          className="mono approve-all__input"
          value={typed}
          onChange={(event) => setTyped(event.target.value)}
          placeholder={`type ${expected}`}
          aria-label="typed confirmation for tainted batch"
          spellCheck={false}
        />
      ) : null}
      <button
        className="btn btn--sm"
        disabled={disabled || !confirmed || busy}
        onClick={() => void approve()}
        title={
          disabled
            ? 'Disabled while a destructive ticket is in view: no batch path may include an is_reversible = 0 op'
            : `Approve ${selection.length} non-destructive ticket(s)`
        }
      >
        {busy ? 'approving…' : `Approve all visible (${selection.length})`}
      </button>
    </div>
  );
}

/** A destructive ticket's only affordance: open the typed dialog. */
function DestructiveStub({ ticket, onReview }: { ticket: Ticket; onReview: () => void }) {
  return (
    <div
      className="approval-card approval-dock"
      style={{ borderLeft: `4px solid ${css.tierDestructive}` }}
    >
      <div className="approval-card__intent">
        <span className="chip chip--destructive">destructive · never batched</span>
        {ticket.tainted_private === 1 ? (
          <span className="chip chip--taint" title="tainted_private">
            Private (tainted)
          </span>
        ) : null}
        <span className="approval-card__intent-text">{ticket.intent}</span>
      </div>
      <pre className="approval-card__command">
        <span className="approval-card__prompt">$</span> {ticket.args_human}
      </pre>
      <div className="approval-card__meta mono">
        <span>requires the typed dialog — no inline allow exists for this tier</span>
      </div>
      <div className="approval-card__actions">
        <button className="btn" onClick={onReview}>
          Review…<kbd>↵</kbd>
        </button>
      </div>
    </div>
  );
}

function AuditLog({
  entries,
}: {
  entries: { id: string; text: string; at: number; tone: 'ok' | 'deny' }[];
}) {
  return (
    <section className="approval-audit">
      <div className="panel__head" style={{ height: 22, border: 0 }}>
        Audit · decisions are part of the narrative
      </div>
      {entries.map((entry) => (
        <div key={entry.id} className="approval-audit__row mono">
          <span className="dim">
            {new Date(entry.at).toLocaleTimeString('en-GB', { hour12: false })}
          </span>
          <span style={{ color: entry.tone === 'deny' ? css.statusErr : css.statusOk }}>
            {entry.tone === 'deny' ? 'denied' : 'approved'}
          </span>
          <span className="truncate">{entry.text}</span>
        </div>
      ))}
    </section>
  );
}
