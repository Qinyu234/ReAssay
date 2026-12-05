import { useCallback, useEffect, useState } from 'react';
import { useGateway, useNotifications } from '../state/gateway';
import { GatewayError } from '../gateway/errors';
import { normalizeConfirmation, requiredToken } from '../gateway/mockApprovals';
import type { Ticket } from '../gateway/types';

const MIN_COUNTDOWN_MS = 1000;

export function ApprovalsRoute() {
  const gateway = useGateway();
  const [pending, setPending] = useState<Ticket[]>([]);
  const [decided, setDecided] = useState<Ticket[]>([]);
  const [error, setError] = useState<string | null>(null);

  const reload = useCallback(async () => {
    const [p, d] = await Promise.all([
      gateway['approval.list']({ status: 'pending', limit: 200 }),
      gateway['approval.list']({ status: 'decided', limit: 200 }),
    ]);
    setPending(p.items);
    setDecided(d.items);
  }, [gateway]);

  useEffect(() => {
    void reload().catch((e: unknown) => setError(messageOf(e)));
  }, [reload]);

  useNotifications('*', (n) => {
    if (n.event === 'approval.requested' || n.event === 'wait_state.changed') void reload();
  });

  return (
    <section className="surface">
      <div className="toolbar">
        <strong>Approvals</strong>
        <span className="muted">{pending.length} pending</span>
        <span className="muted">{decided.length} decided</span>
      </div>
      <div className="surface-3col">
        <aside className="panel">
          <div className="panel-head">Pending</div>
          <div className="panel-body">
            {pending.length === 0 ? (
              <div className="empty">Nothing pending.</div>
            ) : (
              pending.map((t) => (
                <span
                  key={t.ticket_id}
                  className="badge"
                  style={{ display: 'block', marginBottom: 4 }}
                >
                  {t.ticket_id}
                </span>
              ))
            )}
          </div>
        </aside>
        <main className="center-stage">
          <div className="panel-head">Pending approvals</div>
          <div className="panel-body">
            {pending.length === 0 ? (
              <div className="empty">Nothing pending.</div>
            ) : (
              pending.map((t) => (
                <TicketCard
                  key={t.ticket_id}
                  ticket={t}
                  onDone={() => void reload()}
                  onError={setError}
                />
              ))
            )}
            {error ? <div className="error-text">{error}</div> : null}
          </div>
        </main>
        <aside className="panel">
          <div className="panel-head">Decided</div>
          <div className="panel-body">
            {decided.length === 0 ? (
              <div className="empty">No decisions yet.</div>
            ) : (
              decided.map((t) => (
                <span
                  key={t.ticket_id}
                  className="badge"
                  style={{ display: 'block', marginBottom: 4 }}
                >
                  {t.ticket_id}
                </span>
              ))
            )}
          </div>
        </aside>
      </div>
    </section>
  );
}

function TicketCard({
  ticket,
  onDone,
  onError,
}: {
  ticket: Ticket;
  onDone: () => void;
  onError: (m: string) => void;
}) {
  const gateway = useGateway();
  const [confirm, setConfirm] = useState('');
  const [now, setNow] = useState(() => Date.now());

  useEffect(() => {
    const id = window.setInterval(() => setNow(Date.now()), MIN_COUNTDOWN_MS);
    return () => window.clearInterval(id);
  }, []);

  const remainingMs = Math.max(0, ticket.expires_at_ms - now);
  const tierLabel = ticket.tier === 3 ? 'destructive' : ticket.tier === 0 ? 'read' : 'write';

  const decide = async (decision: 'allow_once' | 'allow_for_turn' | 'deny') => {
    try {
      await gateway['approval.decide']({
        ticket_id: ticket.ticket_id,
        decision,
        typed_confirmation: confirm.trim(),
      });
      onDone();
    } catch (err) {
      onError(messageOf(err));
    }
  };

  return (
    <div className={`card${ticket.tier === 3 ? ' role-user' : ''}`}>
      <div style={{ display: 'flex', justifyContent: 'space-between', gap: 8 }}>
        <span className="mono">{ticket.op}</span>
        <span className={`badge tier-${tierLabel}`}>tier {ticket.tier}</span>
      </div>
      <pre className="mono" style={{ whiteSpace: 'pre-wrap', margin: '6px 0', fontSize: 12 }}>
        {ticket.args_human}
      </pre>
      <div className="muted" style={{ fontSize: 11 }}>
        {ticket.ticket_id} - scope {ticket.wp_scopes.join(', ') || '-'} -{' '}
        {Math.ceil(remainingMs / 1000)}s
      </div>
      {ticket.tier === 3 ? (
        <label style={{ display: 'block', marginTop: 6, fontSize: 12 }}>
          Type the exact command to confirm <span className="mono">{requiredToken(ticket)}</span>
          <input
            className="input"
            style={{ display: 'block', width: '100%', marginTop: 4 }}
            value={confirm}
            onChange={(e) => setConfirm(e.target.value)}
          />
        </label>
      ) : null}
      <div className="approval-actions">
        <button
          className="btn primary"
          type="button"
          disabled={
            ticket.tier === 3 &&
            normalizeConfirmation(confirm) !== normalizeConfirmation(requiredToken(ticket))
          }
          onClick={() => void decide('allow_once')}
        >
          Allow
        </button>
        {ticket.tier !== 3 && ticket.tier !== 0 ? (
          <button className="btn" type="button" onClick={() => void decide('allow_for_turn')}>
            Allow for turn
          </button>
        ) : null}
        <button className="btn" type="button" onClick={() => void decide('deny')}>
          Deny
        </button>
      </div>
    </div>
  );
}

function messageOf(err: unknown): string {
  if (err instanceof GatewayError) return err.humanMessage;
  if (err instanceof Error) return err.message;
  return 'unknown error';
}
