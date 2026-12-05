import { describe, expect, it } from 'vitest';
import { GatewayError } from './errors';
import { decideTicket, normalizeConfirmation, requiredToken } from './mockApprovals';
import type { Ticket } from './types';

const NOW = 1_700_000_000_000;

function makeTicket(overrides: Partial<Ticket> = {}): Ticket {
  return {
    ticket_id: 'tk_push',
    session_id: 's_04',
    op: 'command',
    args_human: 'git push origin main',
    args_json: null,
    args_sha256: 'sha_test',
    tier: 3,
    is_reversible: 0,
    tainted_private: 0,
    wp_scopes: ['/workspace'],
    expires_at_ms: NOW + 60_000,
    ...overrides,
  };
}

describe('requiredToken', () => {
  it('returns the original human command, never ticket id', () => {
    const ticket = makeTicket();
    expect(requiredToken(ticket)).toBe('git push origin main');
    expect(requiredToken(ticket)).not.toBe(ticket.ticket_id);
  });

  it('returns the original operation for non-command tier-3 actions', () => {
    const ticket = makeTicket({ op: 'git.push', args_human: 'git push main', args_json: null });
    expect(requiredToken(ticket)).toBe('git push main');
  });

  it('prefers structured command in args_json', () => {
    const ticket = makeTicket({
      args_json: JSON.stringify({ command: 'git   push   origin main' }),
    });
    expect(requiredToken(ticket)).toBe('git   push   origin main');
  });

  it('supports cmd and argv in args_json', () => {
    expect(requiredToken(makeTicket({ args_json: JSON.stringify({ cmd: 'git push main' }) }))).toBe(
      'git push main',
    );
    expect(
      requiredToken(
        makeTicket({ args_json: JSON.stringify({ argv: ['git', 'push', 'origin', 'main'] }) }),
      ),
    ).toBe('git push origin main');
  });

  it('falls back to args_human for non-JSON or missing structured commands', () => {
    expect(requiredToken(makeTicket({ args_json: 'not json' }))).toBe('git push origin main');
    expect(requiredToken(makeTicket({ args_json: JSON.stringify({ path: 'main' }) }))).toBe(
      'git push origin main',
    );
    expect(requiredToken(makeTicket({ args_json: null }))).toBe('git push origin main');
  });

  it('does not use egress.typed_token, op, or ticket_id as the command', () => {
    const ticket = makeTicket({
      egress: {
        invariant: 'x',
        payload_class: 'x',
        hosts: [],
        access_mode: 'x',
        typed_token: 'ALLOW',
      },
    });
    expect(requiredToken(ticket)).toBe('git push origin main');
    expect(requiredToken(ticket)).not.toBe('ALLOW');
    expect(requiredToken(ticket)).not.toBe('command');
    expect(requiredToken(ticket)).not.toBe('tk_push');
  });
});

describe('normalizeConfirmation', () => {
  it('trims, collapses whitespace, and lowercases', () => {
    expect(normalizeConfirmation('  Git   Push\norigin\tmain  ')).toBe('git push origin main');
    expect(normalizeConfirmation('GIT PUSH ORIGIN MAIN')).toBe('git push origin main');
  });

  it('does not normalize different commands into equality', () => {
    expect(normalizeConfirmation('git push main')).not.toBe(
      normalizeConfirmation('git push origin main'),
    );
    expect(normalizeConfirmation('tk_push')).not.toBe(
      normalizeConfirmation('git push origin main'),
    );
    expect(normalizeConfirmation('ALLOW')).not.toBe(normalizeConfirmation('git push origin main'));
  });
});

describe('decideTicket tier-3 confirmation', () => {
  function decide(confirmation: string | undefined) {
    const tickets = [makeTicket()];
    const decided = new Map<string, 'approved' | 'denied'>();
    return decideTicket(tickets, decided, 'tk_push', 'allow_once', confirmation, NOW);
  }

  it('rejects wrong, ticket id, ALLOW, typed_token, op, and shortened commands', () => {
    for (const value of [
      'wrong',
      'tk_push',
      'ALLOW',
      'command',
      'git push main',
      'push origin main',
    ]) {
      expect(() => decide(value)).toThrow(GatewayError);
    }
  });

  it('rejects missing confirmation', () => {
    expect(() => decide(undefined)).toThrow(GatewayError);
  });

  it('approves exact original command', () => {
    expect(decide('git push origin main').status).toBe('approved');
  });

  it('approves with trim + collapse whitespace + case normalization on both sides', () => {
    expect(decide('  GIT   PUSH\nORIGIN\tMAIN  ').status).toBe('approved');
  });

  it('uses structured command from args_json when present', () => {
    const tickets = [
      makeTicket({
        args_json: JSON.stringify({ command: 'git push main' }),
        args_human: 'anything',
      }),
    ];
    const decided = new Map<string, 'approved' | 'denied'>();
    const result = decideTicket(
      tickets,
      decided,
      'tk_push',
      'allow_once',
      'GIT   PUSH   MAIN',
      NOW,
    );
    expect(result.status).toBe('approved');
    expect(() =>
      decideTicket(tickets, new Map(), 'tk_push', 'allow_once', 'git push origin main', NOW),
    ).toThrow(GatewayError);
  });
});
