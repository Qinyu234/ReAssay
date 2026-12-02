/**
 * Client state (`frontend.md` §5), split by lifetime:
 *
 *  1. `useCursorStore` — the universal cursor (`wp_id · branch · snap · hlc`).
 *     What the status bar renders and what panels pin or follow.
 *  2. `useViewStore` — purely local view state: fold sets, `viewed` ticks, panel
 *     mode, density. A fold is a view over history and survives a reload without
 *     altering the record.
 *
 * The streaming buffer lives in `state/stream.ts` because it is a protocol (hold /
 * compare / flag), not a bag of values, and the coherence guard lives in
 * `state/coherence.ts` because it is a hard error surface.
 *
 * Snapshot-pinned query data lives in TanStack Query keyed `['eh', op, snapId,
 * args]` and is never invalidated — snapshots are immutable (§5.1).
 */

import { create } from 'zustand';
import type { Hlc, WaitState } from '../gateway/types';
import type { Density } from '../theme/tokens';

/* ------------------------------------------------------------------ */
/* 1. Universal cursor                                                */
/* ------------------------------------------------------------------ */

export type PinMode = 'pinned' | 'following';

export interface CursorState {
  wp_id: string;
  branch_id: string;
  /** Default pin: every snapshot-addressed read uses this. */
  snap_id: string;
  hlc: Hlc;
  /** `pinned` = a historical address (`?at=`); `following` = the branch head. */
  mode: PinMode;

  setWp: (wp_id: string) => void;
  pinTo: (snap_id: string, hlc: Hlc, branchId?: string) => void;
  follow: (branch_id: string, snap_id: string, hlc: Hlc) => void;
  /** Head advanced: only meaningful while `mode === 'following'`. */
  advanceHead: (branchId: string, snap_id: string, hlc: Hlc) => void;
  setBranch: (branchId: string) => void;
}

export const EMPTY_HLC: Hlc = { wall_ms: 0, counter: 0 };

export const useCursorStore = create<CursorState>((set) => ({
  wp_id: '',
  branch_id: '',
  snap_id: '',
  hlc: EMPTY_HLC,
  mode: 'following',

  setWp: (wp_id) => set({ wp_id }),

  pinTo: (snap_id, hlc, branchId) =>
    set((state) => ({
      snap_id,
      hlc,
      mode: 'pinned',
      branch_id: branchId ?? state.branch_id,
    })),

  follow: (branch_id, snap_id, hlc) => set({ branch_id, snap_id, hlc, mode: 'following' }),

  advanceHead: (branchId, snap_id, hlc) =>
    set((state) =>
      state.mode === 'following' && state.branch_id === branchId ? { snap_id, hlc } : {},
    ),

  setBranch: (branch_id) => set({ branch_id }),
}));

/* ------------------------------------------------------------------ */
/* 2. Local view state                                                */
/* ------------------------------------------------------------------ */

export type FileMode = 'source' | 'rendered';

interface ViewState {
  /** Local-only "viewed" ticks in the changed-files list (§0, never persisted). */
  viewed: Set<string>;
  toggleViewed: (path: string) => void;
  markAllViewed: (paths: string[], value: boolean) => void;

  /** Folded `seq` keys in the session flow — a view, not an edit. */
  folded: Set<number>;
  toggleFolded: (seq: number) => void;

  /** Session auto-follow: flipped off on scroll-up, with a jump chip (§8.1). */
  followLive: boolean;
  setFollowLive: (value: boolean) => void;

  /** Source ⇄ Rendered toggle, shared by FileViewPanel and the A/B preview. */
  fileMode: FileMode;
  setFileMode: (mode: FileMode) => void;

  /** Per-panel density (§2 density modes: comfortable / compact). */
  density: Density;
  setDensity: (mode: Density) => void;

  /** Session chrome: collapsible side panels (IDE habit). */
  sessionListOpen: boolean;
  setSessionListOpen: (open: boolean) => void;
  sessionTraceOpen: boolean;
  setSessionTraceOpen: (open: boolean) => void;

  /** Session wait-state override used by the `Stopped → Ready` recovery card. */
  waitOverrides: Record<string, WaitState>;
  setWaitOverride: (sessionId: string, state: WaitState) => void;

  /** Toast-free audit trail: decided approvals collapse to one-line rows. */
  audit: { id: string; text: string; at: number; tone: 'ok' | 'deny' }[];
  pushAudit: (entry: { text: string; tone: 'ok' | 'deny' }) => void;
}

const AUDIT_LIMIT = 40;

export const useViewStore = create<ViewState>((set) => ({
  viewed: new Set(),
  toggleViewed: (path) =>
    set((state) => {
      const next = new Set(state.viewed);
      if (next.has(path)) next.delete(path);
      else next.add(path);
      return { viewed: next };
    }),
  markAllViewed: (paths, value) =>
    set((state) => {
      const next = new Set(state.viewed);
      for (const path of paths) {
        if (value) next.add(path);
        else next.delete(path);
      }
      return { viewed: next };
    }),

  folded: new Set(),
  toggleFolded: (seq) =>
    set((state) => {
      const next = new Set(state.folded);
      if (next.has(seq)) next.delete(seq);
      else next.add(seq);
      return { folded: next };
    }),

  followLive: true,
  setFollowLive: (value) => set({ followLive: value }),

  fileMode: 'source',
  setFileMode: (mode) => set({ fileMode: mode }),

  density: 'comfortable',
  setDensity: (mode) => set({ density: mode }),

  sessionListOpen: true,
  setSessionListOpen: (open) => set({ sessionListOpen: open }),
  sessionTraceOpen: true,
  setSessionTraceOpen: (open) => set({ sessionTraceOpen: open }),

  waitOverrides: {},
  setWaitOverride: (sessionId, state) =>
    set((s) => ({ waitOverrides: { ...s.waitOverrides, [sessionId]: state } })),

  audit: [],
  pushAudit: (entry) =>
    set((s) => ({
      audit: [
        { id: crypto.randomUUID(), text: entry.text, at: Date.now(), tone: entry.tone },
        ...s.audit,
      ].slice(0, AUDIT_LIMIT),
    })),
}));

/* ------------------------------------------------------------------ */
/* Helpers                                                            */
/* ------------------------------------------------------------------ */

export function formatHlc(hlc: Hlc): string {
  return `${hlc.wall_ms.toString(16)}.${hlc.counter.toString(16).padStart(3, '0')}`;
}

/** Wall clock, seconds precision — the human reading of an HLC. */
export function formatHlcWall(hlc: Hlc): string {
  return new Date(hlc.wall_ms).toLocaleTimeString('en-GB', { hour12: false });
}

export function compareHlc(a: Hlc, b: Hlc): number {
  return a.wall_ms - b.wall_ms || a.counter - b.counter;
}
