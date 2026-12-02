/**
 * Approval batch selection (`frontend.md` §7.2, `spec/ui/ApprovalGate.tla`).
 *
 * The rule is now unambiguous and structurally enforced: **there is no batch path
 * that can include an `is_reversible = 0` ticket**, typed confirmation or not.
 * `Approve all visible` therefore operates only on non-destructive same-tier
 * selection, and is **disabled while any destructive ticket is in view**.
 *
 * A tainted-session batch still requires typed confirmation — that is a separate
 * condition about *taint*, not about destructiveness.
 *
 * This module is security-boundary code (`style.md` §2: CC ≤ 8), so it is a few
 * small predicates rather than inline UI conditionals.
 */

import type { Ticket } from '../../gateway/types';

/** Destructive tier: tier 3, or any ticket the gateway marked non-reversible. */
export function isDestructive(ticket: Ticket): boolean {
  return ticket.tier === 3 || ticket.is_reversible === 0;
}

/** Class 2 ops execute repo code, so they never offer "always allow" (§7.2). */
export function isAlwaysAsking(ticket: Ticket): boolean {
  return ticket.op.startsWith('boxfile.') || ticket.op.startsWith('context.send');
}

export type TierName = 'read' | 'write' | 'destructive';

export function tierOf(ticket: Ticket): TierName {
  if (isDestructive(ticket)) return 'destructive';
  return ticket.tier === 0 ? 'read' : 'write';
}

/** Batchable = same tier, non-destructive, and not an always-asking op. */
export function isBatchable(ticket: Ticket): boolean {
  return !isDestructive(ticket) && !isAlwaysAsking(ticket);
}

export interface BatchPartition {
  /** The one group that may merge into a checklist. */
  batchable: Ticket[];
  /** Always rendered alone, always through the typed dialog. */
  destructive: Ticket[];
  /** Always-asking ops: inline card, but never merged and never allow-for-turn. */
  singles: Ticket[];
}

export function partitionTickets(tickets: Ticket[]): BatchPartition {
  return {
    batchable: tickets.filter(isBatchable),
    destructive: tickets.filter(isDestructive),
    singles: tickets.filter((ticket) => !isDestructive(ticket) && isAlwaysAsking(ticket)),
  };
}

/**
 * Whether `Approve all visible` may be pressed at all.
 *
 * Hard rule: disabled while **any** destructive ticket is in view, because the
 * affordance must never sit next to something it cannot include.
 */
export function canApproveAllVisible(inView: Ticket[]): boolean {
  if (inView.some(isDestructive)) return false;
  return inView.some(isBatchable);
}

/**
 * Whether a tainted-session batch approval needs the typed token. Taint is
 * monotonic per session, so one tainted ticket taints the whole batch.
 */
export function batchNeedsTypedConfirmation(selection: Ticket[]): boolean {
  return selection.some((ticket) => ticket.tainted_private === 1);
}

/** The literal a human must type for a batch: the taint invariant's session id. */
export function batchConfirmationToken(selection: Ticket[]): string {
  return selection[0]?.session_id ?? '';
}
