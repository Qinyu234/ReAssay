import { create } from 'zustand';

export function bodyDigest(value: unknown): string {
  return JSON.stringify(value, stableReplacer);
}

function stableReplacer(_key: string, value: unknown): unknown {
  if (value === null || typeof value !== 'object' || Array.isArray(value)) return value;
  const entries = Object.entries(value as Record<string, unknown>).sort(([a], [b]) =>
    a.localeCompare(b),
  );
  return Object.fromEntries(entries);
}

export interface CorruptionReport {
  key_label: string;
  first_digest: string;
  observed_digest: string;
  first_excerpt: string;
  observed_excerpt: string;
  detected_at: number;
}

const EXCERPT_CHARS = 600;

interface CorruptionState {
  report: CorruptionReport | null;
  observe: (keyLabel: string, body: unknown) => void;
  acknowledge: () => void;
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
    window.location.reload();
  },

  reset: () => {
    firstBodies.clear();
    firstExcerpts.clear();
    set({ report: null });
  },
}));

const firstBodies = new Map<string, string>();
const firstExcerpts = new Map<string, string>();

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

export function snapshotKeyLabel(op: string, snapId: string, args?: unknown): string {
  const argText = args === undefined ? '' : ` ${JSON.stringify(args)}`;
  return `['eh','${op}','${snapId}'${argText}]`;
}
