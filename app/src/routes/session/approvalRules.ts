import type { Ticket } from '../../gateway/types';

export function isDestructive(ticket: Ticket): boolean {
  return ticket.tier === 3 || ticket.is_reversible === 0;
}

export function isAlwaysAsking(ticket: Ticket): boolean {
  return ticket.op.startsWith('boxfile.') || ticket.op.startsWith('context.send');
}

export type TierName = 'read' | 'write' | 'destructive';

export function tierOf(ticket: Ticket): TierName {
  if (isDestructive(ticket)) return 'destructive';
  return ticket.tier === 0 ? 'read' : 'write';
}

export function isBatchable(ticket: Ticket): boolean {
  return !isDestructive(ticket) && !isAlwaysAsking(ticket);
}

export interface BatchPartition {
  batchable: Ticket[];
  destructive: Ticket[];
  singles: Ticket[];
}

export function partitionTickets(tickets: Ticket[]): BatchPartition {
  return {
    batchable: tickets.filter(isBatchable),
    destructive: tickets.filter(isDestructive),
    singles: tickets.filter((ticket) => !isDestructive(ticket) && isAlwaysAsking(ticket)),
  };
}

export function canApproveAllVisible(inView: Ticket[]): boolean {
  if (inView.some(isDestructive)) return false;
  return inView.some(isBatchable);
}

export function batchNeedsTypedConfirmation(selection: Ticket[]): boolean {
  return selection.some((ticket) => ticket.tainted_private === 1);
}

export function batchConfirmationToken(selection: Ticket[]): string {
  return selection[0]?.session_id ?? '';
}
