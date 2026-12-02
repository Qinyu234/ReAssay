/**
 * Approval cards (`frontend.md` §7; `docs/ui_design.md` §4 "Approval card").
 *
 * Anatomy, in the order the spec fixes it:
 *   - intent line (model prose, one sentence)
 *   - **the command in full, above the buttons, never truncated, soft-wrapped**
 *   - a thin countdown hairline under the command (Linear-style), not a number
 *     alone — expiry resolves to **deny**, and the hairline makes that visible
 *   - Deny and Allow as peers: identical height, padding and border. Only the
 *     card's tier colour carries the semantics.
 *
 * Three tiers (§7.2), each a different *shape*:
 *   tier 0 read  — no card at all; the caller never renders one
 *   tier 1 write — inline card, blue 1px left border, optional allow-for-turn
 *   tier 3 dest. — centered 480px modal, red 4px left border, typed mono echo,
 *                  no allow-for-turn, **never batched**
 *
 * The batch rule lives in `approvalRules.ts` so no card can re-derive it wrongly.
 * Countdowns read the injected clock (`state/clock.ts`), never `Date.now()`.
 */

import { useState } from 'react';
import type { Ticket } from '../../gateway/types';
import { useGateway } from '../../state/gateway';
import { useCountdownSeconds } from '../../state/clock';
import { useViewStore } from '../../state/stores';
import { css, tierVar } from '../../theme/css';
import { isGatewayError } from '../../gateway/errors';
import { APPROVAL_TIMEOUT_MS } from '../../gateway/fixtures/clock';
import {
  batchConfirmationToken,
  batchNeedsTypedConfirmation,
  isAlwaysAsking,
  tierOf,
} from './approvalRules';
import { displayOpIntent, displayToolName } from './toolDisplay';

/** Seconds the hairline represents; matches the gateway's default timeout. */
const COUNTDOWN_SECONDS = APPROVAL_TIMEOUT_MS / 1000;

/** Visible characters of a digest or token in metadata rows. */
const DIGEST_PREVIEW = 12;

type DecisionState = 'idle' | 'approving' | 'rejecting';

export interface ApprovalCardProps {
  tickets: Ticket[];
  /** Checklist rendering. Destructive tickets never reach this component batched. */
  batch?: boolean;
  onResolved?: () => void;
}

export function ApprovalCard({ tickets, batch = false, onResolved }: ApprovalCardProps) {
  const gateway = useGateway();
  const pushAudit = useViewStore((s) => s.pushAudit);
  const [state, setState] = useState<DecisionState>('idle');
  const [error, setError] = useState<string | null>(null);
  const [excluded, setExcluded] = useState<Set<string>>(new Set());
  const [showRaw, setShowRaw] = useState(false);

  const primary = tickets[0];
  const remaining = useCountdownSeconds(primary?.expires_at_ms ?? 0);
  const expired = remaining <= 0;

  if (!primary) return null;

  const tier = tierOf(primary);
  const included = tickets.filter((ticket) => !excluded.has(ticket.ticket_id));
  const isBatch = batch && tickets.length > 1;

  const decide = async (decision: 'allow_once' | 'allow_for_turn' | 'deny') => {
    if (state !== 'idle' || expired) return;
    setState(decision === 'deny' ? 'rejecting' : 'approving');
    setError(null);
    try {
      for (const ticket of included) {
        await gateway['approval.decide']({ ticket_id: ticket.ticket_id, decision });
      }
      pushAudit({
        text: `${decision === 'deny' ? 'denied' : 'approved'} ${included.length} × ${displayToolName(primary.op).label}`,
        tone: decision === 'deny' ? 'deny' : 'ok',
      });
      onResolved?.();
    } catch (err) {
      setError(isGatewayError(err) ? err.humanMessage : 'The gateway rejected the decision.');
      setState('idle');
    }
  };

  return (
    <div
      className="approval-card approval-dock"
      style={{ borderLeft: `${tier === 'destructive' ? 4 : 1}px solid ${tierVar(tier)}` }}
    >
      <div className="approval-card__intent">
        <span className="chip" style={{ color: tierVar(tier), borderColor: tierVar(tier) }}>
          {tier === 'destructive'
            ? 'destructive'
            : isAlwaysAsking(primary)
              ? 'write · always asks'
              : 'write'}
        </span>
        {primary.tainted_private === 1 ? (
          <span className="chip chip--taint" title="tainted_private">
            Private (tainted)
          </span>
        ) : null}
        <span className="approval-card__intent-text">
          {primary.intent ??
            displayOpIntent(
              primary.op,
              typeof primary.args_human === 'string'
                ? primary.args_human.split(/\s+/).find((part) => part.includes('/'))
                : undefined,
            )}
        </span>
        <span className="chip mono dim" title={primary.op}>
          {displayToolName(primary.op).label}
        </span>
      </div>

      {isBatch ? (
        <BatchChecklist
          tickets={tickets}
          excluded={excluded}
          onToggle={(id) =>
            setExcluded((prev) => {
              const next = new Set(prev);
              if (next.has(id)) next.delete(id);
              else next.add(id);
              return next;
            })
          }
        />
      ) : null}

      {/* THE COMMAND: full, above the buttons, soft-wrapped. */}
      <pre className="approval-card__command" aria-label="exact command">
        <span className="approval-card__prompt">$</span> {primary.args_human}
      </pre>

      <CountdownHairline remaining={remaining} expired={expired} />

      <div className="approval-card__meta mono">
        <span>expires in {formatCountdown(remaining)}</span>
        <span className="dim">·</span>
        <span>sha {primary.args_sha256.slice(0, DIGEST_PREVIEW)}</span>
        <span className="dim">·</span>
        <span>{primary.wp_scopes.join(', ')}</span>
        <button className="approval-card__raw-toggle" onClick={() => setShowRaw((value) => !value)}>
          {showRaw ? 'hide' : 'raw args'}
        </button>
      </div>

      {showRaw ? (
        <pre className="approval-card__raw">{JSON.stringify(primary, null, 2)}</pre>
      ) : null}

      {error ? <div className="approval-card__error">{error}</div> : null}
      {expired ? (
        <div className="approval-card__error">
          expired — resolves to deny. A silent timeout is never an allow.
        </div>
      ) : null}

      <div className="approval-card__actions">
        <button
          className="btn"
          onClick={() => void decide('deny')}
          disabled={state !== 'idle' || expired}
        >
          {state === 'rejecting' ? 'Rejecting…' : 'Deny'}
          <kbd>X</kbd>
        </button>
        {!isAlwaysAsking(primary) ? (
          <button
            className="btn"
            onClick={() => void decide('allow_for_turn')}
            disabled={state !== 'idle' || expired}
            title="Allow for the rest of this turn only. Widening is a settings action minting a new grant."
          >
            Allow for turn
            <kbd>⇧↵</kbd>
          </button>
        ) : null}
        <button
          className="btn"
          onClick={() => void decide('allow_once')}
          disabled={state !== 'idle' || expired}
        >
          {state === 'approving' ? 'Approving…' : 'Allow'}
          <kbd>↵</kbd>
        </button>
      </div>
    </div>
  );
}

function BatchChecklist({
  tickets,
  excluded,
  onToggle,
}: {
  tickets: Ticket[];
  excluded: Set<string>;
  onToggle: (ticketId: string) => void;
}) {
  return (
    <div className="approval-card__batch">
      {tickets.map((ticket) => (
        <label key={ticket.ticket_id} className="approval-batch-row">
          <input
            type="checkbox"
            checked={!excluded.has(ticket.ticket_id)}
            onChange={() => onToggle(ticket.ticket_id)}
          />
          <span className="mono approval-batch-row__op" title={ticket.op}>
            {displayToolName(ticket.op).label}
          </span>
          <span className="mono approval-batch-row__args truncate">{ticket.args_human}</span>
          <span className="mono dim">
            {ticket.affected?.map((entry) => `${entry.files.toLocaleString()} files`).join(', ') ??
              ''}
          </span>
        </label>
      ))}
      {batchNeedsTypedConfirmation(tickets) ? (
        <div className="approval-batch-row mono" style={{ color: css.statusWarn }}>
          tainted session — approving this batch requires typing {batchConfirmationToken(tickets)}
        </div>
      ) : null}
    </div>
  );
}

function CountdownHairline({ remaining, expired }: { remaining: number; expired: boolean }) {
  const ratio = Math.max(0, Math.min(1, remaining / COUNTDOWN_SECONDS));
  const color = expired ? css.statusErr : ratio < 0.25 ? css.statusWarn : css.fgMuted;
  return (
    <div
      className="approval-card__countdown"
      role="progressbar"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={Math.round(ratio * 100)}
    >
      <span
        className="approval-card__countdown-fill"
        style={{ width: `${ratio * 100}%`, background: color }}
      />
    </div>
  );
}

export function formatCountdown(seconds: number): string {
  const minutes = Math.floor(seconds / 60);
  return `${String(minutes).padStart(2, '0')}:${String(seconds % 60).padStart(2, '0')}`;
}

/**
 * The destructive dialog: a *different shape* on purpose, so a habitual Enter
 * cannot clear a taint boundary or delete a directory (§7.2, §7.3).
 *
 * Centered 480px modal · red 4px border · typed confirmation with a mono echo of
 * the expected token · no allow-for-turn · Enter is inert.
 */
export function DestructiveApprovalDialog({
  ticket,
  onClose,
  onResolved,
}: {
  ticket: Ticket;
  onClose: () => void;
  onResolved?: () => void;
}) {
  const gateway = useGateway();
  const pushAudit = useViewStore((s) => s.pushAudit);
  const [typed, setTyped] = useState('');
  const [state, setState] = useState<DecisionState>('idle');
  const [error, setError] = useState<string | null>(null);
  const remaining = useCountdownSeconds(ticket.expires_at_ms);
  const expired = remaining <= 0;

  const expected = ticket.egress?.typed_token ?? ticket.op;
  const matches = typed.trim() === expected;

  const decide = async (decision: 'allow_once' | 'deny') => {
    if (state !== 'idle') return;
    if (decision === 'allow_once' && (!matches || expired)) return;
    setState(decision === 'deny' ? 'rejecting' : 'approving');
    setError(null);
    try {
      await gateway['approval.decide']({
        ticket_id: ticket.ticket_id,
        decision,
        typed_confirmation: decision === 'allow_once' ? typed.trim() : undefined,
      });
      pushAudit({
        text: `${decision === 'deny' ? 'denied' : 'approved'} destructive ${displayToolName(ticket.op).label}`,
        tone: decision === 'deny' ? 'deny' : 'ok',
      });
      onResolved?.();
      onClose();
    } catch (err) {
      setError(isGatewayError(err) ? err.humanMessage : 'The gateway rejected the decision.');
      setState('idle');
    }
  };

  return (
    <div
      className="dialog-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="destructive-title"
      onKeyDown={(event) => {
        // SAFETY: Enter is inert on this shape; only the typed token can approve.
        if (event.key === 'Enter') event.preventDefault();
        if (event.key === 'Escape') onClose();
      }}
    >
      <div
        className="dialog"
        style={{ width: 480, borderLeft: `4px solid ${css.tierDestructive}` }}
      >
        <div className="dialog__head">
          <span
            className="codicon codicon-warning"
            aria-hidden
            style={{ color: css.tierDestructive }}
          />
          <span id="destructive-title">Irreversible operation</span>
          <span className="chip chip--destructive" style={{ marginLeft: 'auto' }}>
            is_reversible = 0
          </span>
        </div>

        <div className="dialog__body">
          <div className="dialog__intent">{ticket.intent}</div>
          {ticket.egress ? (
            <div className="dialog__invariant mono">{ticket.egress.invariant}</div>
          ) : null}

          <pre className="approval-card__command" style={{ marginTop: 'var(--sp-8)' }}>
            <span className="approval-card__prompt">$</span> {ticket.args_human}
          </pre>

          <div className="dialog__facts mono">
            <div>
              <span className="dim">op</span>{' '}
              <span title={ticket.op}>{displayToolName(ticket.op).label}</span>
            </div>
            <div>
              <span className="dim">scope</span> {ticket.wp_scopes.join(', ')}
            </div>
            {ticket.affected?.length ? (
              <div>
                <span className="dim">affects</span>{' '}
                {ticket.affected
                  .map((entry) => `${entry.prefix} (${entry.files.toLocaleString()} files)`)
                  .join(', ')}
              </div>
            ) : null}
            {ticket.egress ? (
              <>
                <div>
                  <span className="dim">payload</span> {ticket.egress.payload_class}
                </div>
                <div>
                  <span className="dim">hosts</span> {ticket.egress.hosts.join(', ')}
                </div>
                <div>
                  <span className="dim">access</span> {ticket.egress.access_mode}
                </div>
              </>
            ) : null}
            <div>
              <span className="dim">expires</span> {formatCountdown(remaining)} (deny on expiry)
            </div>
          </div>

          <label className="dialog__confirm">
            <span>
              Type <code className="mono dialog__token">{expected}</code> to confirm
            </span>
            <input
              autoFocus
              className="mono"
              value={typed}
              onChange={(event) => setTyped(event.target.value)}
              placeholder={expected}
              spellCheck={false}
              autoComplete="off"
              aria-label={`type ${expected} to confirm`}
            />
            <span className="dialog__echo mono">
              echo: {typed.length === 0 ? '∅' : typed}
              {typed.length > 0 ? (matches ? ' ✓' : ' ✗') : ''}
            </span>
          </label>

          {error ? <div className="approval-card__error">{error}</div> : null}
        </div>

        <div className="dialog__actions">
          <button className="btn" onClick={onClose} disabled={state !== 'idle'}>
            Cancel <kbd>esc</kbd>
          </button>
          <button className="btn" onClick={() => void decide('deny')} disabled={state !== 'idle'}>
            {state === 'rejecting' ? 'Rejecting…' : 'Deny'}
          </button>
          <button
            className="btn"
            onClick={() => void decide('allow_once')}
            disabled={!matches || expired || state !== 'idle'}
            title={matches ? 'Send the typed confirmation' : `Type ${expected} to enable`}
          >
            {state === 'approving' ? 'Approving…' : 'Allow once'}
          </button>
        </div>
      </div>
    </div>
  );
}
