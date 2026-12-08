import { create } from 'zustand';
import type { Hlc, WaitState } from '../gateway/types';
import type { Density } from '../theme/tokens';

export type PinMode = 'pinned' | 'following';

export interface CursorState {
  wp_id: string;
  branch_id: string;
  snap_id: string;
  hlc: Hlc;
  mode: PinMode;

  setWp: (wp_id: string) => void;
  pinTo: (snap_id: string, hlc: Hlc, branchId?: string) => void;
  follow: (branch_id: string, snap_id: string, hlc: Hlc) => void;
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

export type FileMode = 'source' | 'rendered';

interface ViewState {
  viewed: Set<string>;
  toggleViewed: (path: string) => void;
  markAllViewed: (paths: string[], value: boolean) => void;

  folded: Set<number>;
  toggleFolded: (seq: number) => void;

  followLive: boolean;
  setFollowLive: (value: boolean) => void;

  fileMode: FileMode;
  setFileMode: (mode: FileMode) => void;

  density: Density;
  setDensity: (mode: Density) => void;

  sessionListOpen: boolean;
  setSessionListOpen: (open: boolean) => void;
  sessionTraceOpen: boolean;
  setSessionTraceOpen: (open: boolean) => void;
  transcriptTraceMode: boolean;
  setTranscriptTraceMode: (enabled: boolean) => void;

  waitOverrides: Record<string, WaitState>;
  setWaitOverride: (sessionId: string, state: WaitState) => void;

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
  transcriptTraceMode: false,
  setTranscriptTraceMode: (enabled) => set({ transcriptTraceMode: enabled }),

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

export function formatHlc(hlc: Hlc): string {
  return `${hlc.wall_ms.toString(16)}.${hlc.counter.toString(16).padStart(3, '0')}`;
}

export function formatHlcWall(hlc: Hlc): string {
  return new Date(hlc.wall_ms).toLocaleTimeString('en-GB', { hour12: false });
}

export function compareHlc(a: Hlc, b: Hlc): number {
  return a.wall_ms - b.wall_ms || a.counter - b.counter;
}
