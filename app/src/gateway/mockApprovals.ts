import type { GrantRow, Ticket, TicketDecision } from './types';
import { GatewayError } from './errors';

const TTL_MS = 5 * 60 * 1000;

export function buildTickets(nowMs: number): Ticket[] {
  return [
    ticket('tk_read', 's_01', 'fs_cat', 'read src/app.ts', 0, 1, nowMs),
    ticket('tk_write', 's_02', 'fs_tee', 'write docs/notes.md', 1, 1, nowMs),
    ticket('tk_probe', 's_03', 'boxfile.run_probe', 'run npm test', 2, 1, nowMs),
    ticket('tk_push', 's_04', 'command', 'git push origin main', 3, 0, nowMs),
  ];
}

export function buildGrants(): GrantRow[] {
  return [
    {
      grant_id: 'gr_read',
      class: 0,
      wp_scopes: ['/workspace'],
      net_domains: [],
      allowed_endpoints: [],
      allowed_apps: [],
    },
    {
      grant_id: 'gr_write',
      class: 1,
      wp_scopes: ['/workspace'],
      net_domains: [],
      allowed_endpoints: [],
      allowed_apps: [],
    },
  ];
}

export function decideTicket(
  tickets: Ticket[],
  decided: Map<string, TicketDecision['status']>,
  ticket_id: string,
  decision: 'allow_once' | 'allow_for_turn' | 'deny',
  typed_confirmation: string | undefined,
  nowMs: number,
): TicketDecision {
  const ticket = tickets.find((t) => t.ticket_id === ticket_id);
  if (!ticket) throw new GatewayError('ErrTicketConsumed', { ticket_id });
  if (ticket.expires_at_ms <= nowMs) throw new GatewayError('ErrTicketExpired', { ticket_id });
  if (ticket.tier === 3) {
    const required = requiredToken(ticket);
    if (
      !typed_confirmation ||
      normalizeConfirmation(typed_confirmation) !== normalizeConfirmation(required)
    ) {
      throw new GatewayError('ErrConfirmationMismatch', { ticket_id, required });
    }
  }
  const status = decision === 'deny' ? 'denied' : 'approved';
  decided.set(ticket_id, status);
  return { ticket_id, status };
}

export function requiredToken(ticket: Ticket): string {
  const structured = commandFromArgsJson(ticket.args_json);
  return structured ?? ticket.args_human;
}

function commandFromArgsJson(raw: string | null | undefined): string | null {
  if (!raw) return null;
  try {
    const parsed: unknown = JSON.parse(raw);
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      const obj = parsed as Record<string, unknown>;
      for (const key of ['command', 'cmd', 'argv'] as const) {
        const value = obj[key];
        if (typeof value === 'string' && value.trim().length > 0) return value.trim();
        if (Array.isArray(value) && value.length > 0 && value.every((v) => typeof v === 'string')) {
          return (value as string[]).join(' ');
        }
      }
    }
  } catch {
    return null;
  }
  return null;
}

export function normalizeConfirmation(value: string): string {
  return value.trim().replace(/\s+/g, ' ').toLowerCase();
}

function ticket(
  ticket_id: string,
  session_id: string,
  op: string,
  args_human: string,
  tier: Ticket['tier'],
  is_reversible: 0 | 1,
  nowMs: number,
): Ticket {
  return {
    ticket_id,
    session_id,
    op,
    args_human,
    args_json: null,
    args_sha256: `sha_${ticket_id}`,
    tier,
    is_reversible,
    tainted_private: 0,
    wp_scopes: ['/workspace'],
    expires_at_ms: nowMs + TTL_MS,
  };
}
