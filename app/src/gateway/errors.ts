/**
 * JSON-RPC error envelope (`api_contract.md` §3).
 *
 * `code` is always `-32000`; the machine-readable contract is `data.err`.
 * Unknown `err` values are treated as fatal client bugs, so the union in
 * `types.ts` is exhaustive for everything the mock can emit.
 */

import type { GatewayErrorCode } from './types';

export const SERVER_ERROR_CODE = -32000;

export class GatewayError extends Error {
  readonly code: number;
  readonly err: GatewayErrorCode;
  readonly detail: Record<string, unknown>;

  constructor(err: GatewayErrorCode, detail: Record<string, unknown> = {}, message?: string) {
    super(message ?? err);
    this.name = 'GatewayError';
    this.code = SERVER_ERROR_CODE;
    this.err = err;
    this.detail = detail;
  }

  /** Human copy for the UI. Never shows a raw code without a sentence. */
  get humanMessage(): string {
    switch (this.err) {
      case 'ErrUnknownWorkspace':
        return 'That workspace is not registered with this gateway.';
      case 'ErrUnknownSnapshot':
        return 'That snapshot is not reachable from this branch.';
      case 'ErrAmbiguousHlc':
        return 'That HLC matches more than one row; address the snapshot directly.';
      case 'ErrMountPathCollision':
        return 'A mount already exists at that path. Pick another.';
      case 'ErrStaleBranch':
        return 'The branch head moved while you were deciding. Re-open the view.';
      case 'ErrCrossesIrreversible':
        return 'This rewind crosses an irreversible row. Type the snapshot id to continue.';
      case 'ErrArchivedContext':
        return 'This context stream is archived.';
      case 'ErrIdempotencyPayloadMismatch':
        return 'A resend with this idempotency key had a different payload.';
      case 'ErrSeqBlocked':
        return 'A send is already in flight for this sequence.';
      case 'ErrTaintedEgress':
        return 'A tainted session may not egress to a public endpoint.';
      case 'ErrTicketExpired':
        return 'This approval expired and resolved to deny.';
      case 'ErrTicketConsumed':
        return 'This ticket was already consumed.';
      case 'ErrConfirmationMismatch':
        return 'The typed confirmation did not match.';
      case 'ErrPathRejected':
        return 'That path was rejected by the canonical path guard.';
      case 'ErrUnauthorizedScope':
        return 'The current grant does not cover that path.';
      case 'ErrStaleBaseSnap':
        return 'The base snapshot is no longer the branch head.';
      case 'ErrCursorInvalid':
        return 'That page cursor is no longer valid; reloading from the start.';
      case 'ErrLimitExceeded':
        return 'Page size above 200 is rejected by the gateway.';
      case 'ErrNotFound':
        return 'Not found.';
      case 'ErrTransport':
        return 'The gateway is unreachable.';
      default:
        return 'Unexpected gateway error.';
    }
  }
}

/** Type guard used by the query layer to decide between retry and fatal. */
export function isGatewayError(value: unknown): value is GatewayError {
  return value instanceof GatewayError;
}

/** `{ jsonrpc, id, error }` envelope builder — matches §3 byte for byte. */
export function errorEnvelope(id: number | string, error: GatewayError) {
  return {
    jsonrpc: '2.0' as const,
    id,
    error: {
      code: error.code,
      message: error.err,
      data: { err: error.err, detail: error.detail },
    },
  };
}
