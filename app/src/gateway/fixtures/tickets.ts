/**
 * Approval fixtures: four `exec_tickets` rows covering the three tiers.
 *
 * Two tier-1 writes that share an expiry (so they batch into one checklist), one
 * tier-3 recursive delete, and one tier-3 egress widening (which additionally
 * requires the typed token). `expires_at_ms` is relative to an injected clock, so
 * the countdown is testable.
 */

import type { Ticket } from '../types';
import { APPROVAL_TIMEOUT_MS } from './clock';
import { S_APPROVE } from './ids';
import { MOUNT_FS1 } from './repo';
import { fakeSha } from './tree';

/** Seconds shaved off the 5-minute countdown, so the hairline is visibly moving. */
const ELAPSED_MS = 23_000;

export function buildTickets(nowMs: number): Ticket[] {
  const expires = nowMs + APPROVAL_TIMEOUT_MS - ELAPSED_MS;
  return [
    {
      ticket_id: 'tk_a1b2',
      session_id: S_APPROVE,
      op: 'fs_sed',
      args_human: `fs_sed path=${MOUNT_FS1}/docs/design.md find="## Overflow ordering" replace="## Overflow ordering (reviewed)"`,
      args_sha256: fakeSha('fs_sed:design:1', 64),
      tier: 1,
      is_reversible: 1,
      tainted_private: 1,
      wp_scopes: [`${MOUNT_FS1}/docs`],
      expires_at_ms: expires,
      intent: 'Mark the overflow-ordering section as reviewed in the design doc.',
      turn_id: 'a_01',
      affected: [{ prefix: `${MOUNT_FS1}/docs`, files: 1 }],
    },
    {
      ticket_id: 'tk_c3d4',
      session_id: S_APPROVE,
      op: 'fs_tee',
      args_human: `fs_tee path=${MOUNT_FS1}/docs/design.md lines=48 bytes=1482 (append section "Overflow ordering")`,
      args_sha256: fakeSha('fs_tee:design:1', 64),
      tier: 1,
      is_reversible: 1,
      tainted_private: 1,
      wp_scopes: [`${MOUNT_FS1}/docs`],
      expires_at_ms: expires,
      intent: 'Append the reviewed overflow-ordering section to the design doc.',
      turn_id: 'a_01',
      affected: [{ prefix: `${MOUNT_FS1}/docs`, files: 1 }],
    },
    {
      ticket_id: 'tk_e5f6',
      session_id: S_APPROVE,
      op: 'fs_rm_r',
      args_human: `fs_rm_r path=${MOUNT_FS1}/tmp/bench depth=3`,
      args_sha256: fakeSha('fs_rm_r:bench:1', 64),
      tier: 3,
      is_reversible: 0,
      tainted_private: 1,
      wp_scopes: [`${MOUNT_FS1}/tmp/bench`],
      expires_at_ms: expires,
      intent: 'Delete 2,431 scratch files left by the batch benchmark.',
      turn_id: 'a_01',
      affected: [{ prefix: `${MOUNT_FS1}/tmp/bench`, files: 2431 }],
    },
    {
      ticket_id: 'tk_g7h8',
      session_id: S_APPROVE,
      op: 'curl.get',
      args_human:
        'curl.get url=https://proxy.golang.org/github.com/klauspost/compress/@v/v1.17.10.info',
      args_sha256: fakeSha('curl.get:proxy:1', 64),
      tier: 3,
      is_reversible: 0,
      tainted_private: 1,
      wp_scopes: [MOUNT_FS1],
      expires_at_ms: expires,
      intent: 'Fetch the module metadata for compress v1.17.10 (egress widening).',
      turn_id: 'a_01',
      affected: [],
      egress: {
        invariant: 'Tainted session may not egress to a public_only endpoint',
        payload_class: 'public_only · GET · 184 bytes response',
        hosts: ['proxy.golang.org'],
        access_mode: 'read_only',
        typed_token: 'proxy.golang.org',
      },
    },
  ];
}
