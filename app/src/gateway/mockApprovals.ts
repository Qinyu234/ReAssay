import { GatewayError } from './errors';
import type { ApprovalDecideArgs } from './client';
import type { Ticket, TicketDecision } from './types';

export type Decisions = Map<string, 'approved' | 'denied'>;

export interface DecideOutcome {
  decided: TicketDecision[];
}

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

export function pendingForSession(
  tickets: Ticket[],
  sessionId: string,
  decisions: Decisions,
): Ticket[] {
  return tickets
    .filter((ticket) => ticket.session_id === sessionId && !decisions.has(ticket.ticket_id))
    .sort((a, b) => a.expires_at_ms - b.expires_at_ms);
}
