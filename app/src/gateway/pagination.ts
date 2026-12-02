/**
 * Keyset pagination helpers (`api_contract.md` header, pinned).
 *
 * Cursors are opaque to the client: JCS-ish JSON of the last row's key tuple,
 * base64url-encoded. Never offset-based — a page of history must stay stable
 * while new rows append behind it.
 */

import { GatewayError } from './errors';
import type { Page } from './client';

/** Pinned page-size cap (`api_contract.md` header): 200, server-enforced. */
export const MAX_PAGE_SIZE = 200;
export const MAX_LIMIT = MAX_PAGE_SIZE;
export const DEFAULT_LIMIT = 60;

export function clampLimit(limit: number | undefined): number {
  if (limit === undefined) return DEFAULT_LIMIT;
  if (!Number.isFinite(limit) || limit <= 0) {
    throw new GatewayError('ErrLimitExceeded', { limit });
  }
  if (limit > MAX_LIMIT) {
    throw new GatewayError('ErrLimitExceeded', { limit, max: MAX_LIMIT });
  }
  return Math.floor(limit);
}

export function encodeCursor(tuple: Record<string, string | number>): string {
  const json = JSON.stringify(tuple);
  // base64url without padding so the cursor is URL-safe in a query string.
  return btoa(unescape(encodeURIComponent(json)))
    .replace(/\+/g, '-')
    .replace(/\//g, '_')
    .replace(/=+$/, '');
}

export function decodeCursor<T extends Record<string, string | number>>(cursor: string): T {
  try {
    const padded = cursor.replace(/-/g, '+').replace(/_/g, '/');
    const json = decodeURIComponent(escape(atob(padded)));
    return JSON.parse(json) as T;
  } catch {
    throw new GatewayError('ErrCursorInvalid', { cursor });
  }
}

/**
 * Take one keyset page out of an already-sorted array.
 * `keyOf` must be strictly increasing over `rows`.
 */
export function paginate<T>(
  rows: T[],
  limit: number | undefined,
  cursor: string | undefined,
  keyOf: (row: T) => Record<string, string | number>,
): Page<T> {
  const size = clampLimit(limit);
  let start = 0;
  if (cursor) {
    const after = decodeCursor(cursor);
    start = rows.findIndex((row) => {
      const key = keyOf(row);
      return compareKeys(key, after) > 0;
    });
    if (start < 0) return { items: [], has_more: false };
  }
  const items = rows.slice(start, start + size);
  const hasMore = start + size < rows.length;
  const next =
    hasMore && items.length > 0 ? encodeCursor(keyOf(items[items.length - 1])) : undefined;
  return next ? { items, next_cursor: next, has_more: hasMore } : { items, has_more: false };
}

function compareKeys(
  a: Record<string, string | number>,
  b: Record<string, string | number>,
): number {
  const order = Object.keys(b);
  for (const key of order) {
    const av = a[key];
    const bv = b[key];
    if (av === undefined) return 1;
    if (bv === undefined) return -1;
    if (av < bv) return -1;
    if (av > bv) return 1;
  }
  return 0;
}
