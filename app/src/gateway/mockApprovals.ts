/**
 * Approval-gate logic, separated from transport.
 *
 * This is security-boundary code (`docs/engineering/style.md` §2: CC ≤ 8), so it
 * is one small pure decision function plus one small applier — not inline in the
 * gateway class. The rules it encodes are `frontend.md` §7.1/§7.2 and
 * `api_contract.md` §1.4:
 *
 *  - expiry resolves to **deny**, never to allow;
 *  - a consumed ticket cannot be decided twice;
 *  - `tier = 3` (or any egress widening) requires the typed confirmation;
 *  - `allow_for_turn` does not exist for tier 3;
 *  - a decision is per-ticket; batching is a client-side presentation choice.
 */

import { GatewayError } from './errors';
import type { ApprovalDecideArgs } from './client';
import type { Ticket, TicketDecision } from './types';

export type Decisions = Map<string, 'approved' | 'denied'>;

/** Result of deciding a batch: the per-ticket outcomes, in request order. */
export interface DecideOutcome {
  decided: TicketDecision[];
}

/**
 * Pure gate. Returns the decision or throws a pinned error code; performs no
 * state mutation, so it is directly property-testable.
 */
export function gateDecision(
  ticket: Ticket | undefined,
  args: ApprovalDecideArgs,
  existing: 'approved' | 'denied' | undefined,
  nowMs: number,
): TicketDecision['status'] {
  if (!ticket) throw new GatewayError('ErrNotFound', { ticket_id: args.ticket_id });
  if (existing) throw new GatewayError('ErrTicketConsumed', { ticket_id: args.ticket_id });
  if (ticket.expires_at_ms <= nowMs) {
    throw new GatewayError('ErrTicketExpired', { ticket_id: args.ticket_id });
  }
  if (args.decision === 'deny') return 'denied';
  assertTypedConfirmation(ticket, args);
  return 'approved';
}

/**
 * Typed confirmation is required iff tier 3 or the ticket widens egress, and the
 * destructive tier has no always-allow. Split out so the branch count stays low.
 */
function assertTypedConfirmation(ticket: Ticket, args: ApprovalDecideArgs): void {
  if (ticket.tier === 3 && args.decision === 'allow_for_turn') {
    throw new GatewayError('ErrConfirmationMismatch', {
      ticket_id: ticket.ticket_id,
      reason: 'allow_for_turn is not available for tier 3',
    });
  }
  const expected = ticket.egress?.typed_token ?? ticket.op;
  const requiresTyped = ticket.tier === 3 || Boolean(ticket.egress);
  if (!requiresTyped) return;
  if (args.typed_confirmation !== expected) {
    throw new GatewayError('ErrConfirmationMismatch', {
      ticket_id: ticket.ticket_id,
      expected_token: expected,
    });
  }
}

/** Apply a decision, recording it in the append-only decision log. */
export function applyDecision(
  tickets: Ticket[],
  args: ApprovalDecideArgs,
  decisions: Decisions,
  nowMs: number,
): TicketDecision {
  const ticket = tickets.find((candidate) => candidate.ticket_id === args.ticket_id);
  const status = gateDecision(ticket, args, decisions.get(args.ticket_id), nowMs);
  decisions.set(args.ticket_id, status);
  return { ticket_id: args.ticket_id, status };
}

/** Pending tickets for one session, in expiry order (soonest first). */
export function pendingForSession(
  tickets: Ticket[],
  sessionId: string,
  decisions: Decisions,
): Ticket[] {
  return tickets
    .filter((ticket) => ticket.session_id === sessionId && !decisions.has(ticket.ticket_id))
    .sort((a, b) => a.expires_at_ms - b.expires_at_ms);
}
