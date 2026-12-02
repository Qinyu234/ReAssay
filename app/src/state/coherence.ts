/**
 * Snapshot-cache coherence guard (`frontend.md` §5.1, `spec/ui/CacheCoherence.tla`).
 *
 * `snapId`-keyed reads are permanently cacheable *because* the backend's
 * `snapshots` / `tx_log` tables are append-only (trigger-enforced). No cache-local
 * invariant can distinguish a backend history rewrite from a client mis-keying:
 * both leave exactly one body under a key. So the client does the only honest
 * thing available — it **records the first body it saw for each key and treats
 * any later, different body as catastrophic backend corruption**.
 *
 * This is a hard error surface, not a cache repair:
 *  - the offending entry is never silently overwritten;
 *  - the app switches to a blocking `CorruptionScreen` naming both bodies;
 *  - recovery is an explicit reload, which is the operator's decision.
 *
 * Detection is deliberately narrow: same key, different *content digest*. A
 * legitimate re-read of an immutable snapshot is a no-op.
 */

import { create } from 'zustand';

/** Stable, structural digest of a snapshot-derived body. */
export function bodyDigest(value: unknown): string {
  return JSON.stringify(value, stableReplacer);
}

/** Sorts object keys so two equal bodies always digest identically. */
function stableReplacer(_key: string, value: unknown): unknown {
  if (value === null || typeof value !== 'object' || Array.isArray(value)) return value;
  const entries = Object.entries(value as Record<string, unknown>).sort(([a], [b]) =>
    a.localeCompare(b),
  );
  return Object.fromEntries(entries);
}

export interface CorruptionReport {
  /** The cache key, rendered for a human (`['eh','fs_sed_r','snap_0031',{...}]`). */
  key_label: string;
  /** Digest of the body first observed for this key. */
  first_digest: string;
  /** Digest of the body seen afterwards. */
  observed_digest: string;
  /** Both bodies, truncated — enough to see which file/row disagrees. */
  first_excerpt: string;
  observed_excerpt: string;
  detected_at: number;
}

const EXCERPT_CHARS = 600;

interface CorruptionState {
  report: CorruptionReport | null;
  /** Record a snapshot-pinned read; raises the hard error on a mismatch. */
  observe: (keyLabel: string, body: unknown) => void;
  /** Operator action: acknowledged, reload required. */
  acknowledge: () => void;
  /** Reset (used by tests only). */
  reset: () => void;
}

export const useCorruptionStore = create<CorruptionState>((set, get) => ({
  report: null,

  observe: (keyLabel, body) => {
    if (get().report) return; // already fatal; do not stack reports
    const digest = bodyDigest(body);
    const first = firstBodies.get(keyLabel);
    if (first === undefined) {
      firstBodies.set(keyLabel, digest);
      return;
    }
    if (first === digest) return;

    set({
      report: {
        key_label: keyLabel,
        first_digest: first,
        observed_digest: digest,
        first_excerpt: firstExcerpts.get(keyLabel) ?? '',
        observed_excerpt: excerpt(body),
        detected_at: Date.now(),
      },
    });
  },

  acknowledge: () => {
    // The only correct repair for a history rewrite is a fresh process state.
    window.location.reload();
  },

  reset: () => {
    firstBodies.clear();
    firstExcerpts.clear();
    set({ report: null });
  },
}));

/**
 * First-seen digest per key.
 *
 * Module-level (not store state) on purpose: the guard must survive a component
 * remount, and it must never be reset by an ordinary cache eviction — otherwise
 * the corruption would simply look like a first read again.
 */
const firstBodies = new Map<string, string>();
const firstExcerpts = new Map<string, string>();

/** Record the first body too, so the screen can show both sides. */
export function observeSnapshotRead(keyLabel: string, body: unknown): void {
  if (!firstExcerpts.has(keyLabel)) firstExcerpts.set(keyLabel, excerpt(body));
  useCorruptionStore.getState().observe(keyLabel, body);
}

function excerpt(body: unknown): string {
  try {
    const text = JSON.stringify(body, stableReplacer);
    return text.length > EXCERPT_CHARS ? text.slice(0, EXCERPT_CHARS) + '…' : text;
  } catch {
    return String(body);
  }
}

/** Human label for a snapshot-pinned cache key (`['eh', op, snapId, args]`). */
export function snapshotKeyLabel(op: string, snapId: string, args?: unknown): string {
  const argText = args === undefined ? '' : ` ${JSON.stringify(args)}`;
  return `['eh','${op}','${snapId}'${argText}]`;
}
