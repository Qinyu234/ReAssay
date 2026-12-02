/**
 * JSON-RPC 2.0 over `fetch` — shared by the live `HttpGateway` (`api_contract.md` §3).
 */

import { GatewayError, SERVER_ERROR_CODE } from './errors';
import { getAdminToken, setAdminToken } from '../state/adminToken';

let nextId = 1;

export interface RpcErrorBody {
  code: number;
  message: string;
  data?: { err?: string; detail?: Record<string, unknown> };
}

export function resolveRpcBaseUrl(): string | undefined {
  const raw = import.meta.env.VITE_REASSAY_RPC?.trim();
  if (!raw) return undefined;
  return raw.replace(/\/$/, '');
}

export async function jsonRpcCall<T>(
  baseUrl: string,
  method: string,
  params: unknown,
  options?: { skipAdminToken?: boolean },
): Promise<T> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' };
  const admin = getAdminToken();
  // Human plane: `Authorization: Bearer <admin>` (`gateway/auth.go`); never a custom header.
  if (admin && !options?.skipAdminToken) headers.Authorization = `Bearer ${admin}`;

  const id = nextId++;
  let response: Response;
  try {
    response = await fetch(`${baseUrl}/rpc`, {
      method: 'POST',
      headers,
      body: JSON.stringify({ jsonrpc: '2.0', id, method, params: params ?? {} }),
    });
  } catch {
    throw new GatewayError('ErrTransport', { method });
  }

  if (!response.ok) {
    throw new GatewayError('ErrTransport', { status: response.status, method });
  }

  const body = (await response.json()) as {
    jsonrpc: '2.0';
    id: number;
    result?: T;
    error?: RpcErrorBody;
  };

  if (body.error) {
    const err = body.error.data?.err;
    const detail = body.error.data?.detail ?? {};
    if (err && typeof err === 'string') {
      throw new GatewayError(err as import('./types').GatewayErrorCode, detail);
    }
    throw new GatewayError('ErrTransport', {
      method,
      code: body.error.code ?? SERVER_ERROR_CODE,
      message: body.error.message,
      ...detail,
    });
  }

  if (body.result === undefined)
    throw new GatewayError('ErrTransport', { method, reason: 'no result' });
  return body.result;
}

/** Store the token returned by `handshake` before other human-plane RPCs. */
export function rememberAdminTokenFromHandshake(result: { admin_token: string }): void {
  setAdminToken(result.admin_token);
}
