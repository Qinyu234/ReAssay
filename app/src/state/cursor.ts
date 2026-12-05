import { create } from 'zustand';
import type { Hlc } from '../gateway/types';

export type ScrubScopeKind = 'global' | 'file' | 'session';

export interface ScrubScope {
  kind: ScrubScopeKind;
  // SAFETY: file path for kind file; session_id for kind session.
  target?: string;
}

export interface CursorState {
  wp_id: string;
  branch_id: string;
  snap_id: string;
  hlc: Hlc;
  pinned: boolean;
  open_files: string[];
  active_file: string | null;
  minimized_files: string[];
  active_session_id: string | null;
  scrub_scope: ScrubScope;
  setWp(wp_id: string): void;
  setBranch(branch_id: string): void;
  follow(branch_id: string, snap_id: string, hlc: Hlc): void;
  pin(snap_id: string, hlc: Hlc): void;
  advanceHead(branch_id: string, snap_id: string, hlc: Hlc): void;
  openFile(path: string): void;
  closeFile(path: string): void;
  setActiveFile(path: string | null): void;
  setActiveSession(session_id: string | null): void;
  setScrubScope(scope: ScrubScope): void;
}

const ZERO_HLC: Hlc = { wall_ms: 0, counter: 0 };

export const useCursor = create<CursorState>((set) => ({
  wp_id: '',
  branch_id: '',
  snap_id: '',
  hlc: ZERO_HLC,
  pinned: false,
  open_files: ['README.md'],
  active_file: 'README.md',
  minimized_files: [],
  active_session_id: 's_01',
  scrub_scope: { kind: 'global' },
  setWp: (wp_id) => set({ wp_id }),
  setBranch: (branch_id) => set({ branch_id }),
  follow: (branch_id, snap_id, hlc) =>
    set({
      branch_id,
      snap_id,
      hlc,
      pinned: false,
      // SAFETY: returning to head restores minimized tabs.
      minimized_files: [],
    }),
  pin: (snap_id, hlc) =>
    set((state) => {
      const minimizeOthers =
        state.open_files.length > 1 &&
        state.active_file !== null &&
        state.scrub_scope.kind === 'file';
      return {
        snap_id,
        hlc,
        pinned: true,
        minimized_files: minimizeOthers
          ? state.open_files.filter((file) => file !== state.active_file)
          : [],
      };
    }),
  advanceHead: (branch_id, snap_id, hlc) =>
    set((state) => (state.pinned ? {} : { branch_id, snap_id, hlc })),
  openFile: (path) =>
    set((state) => {
      const open_files = state.open_files.includes(path)
        ? state.open_files
        : [...state.open_files, path];
      const keepFileScope = state.pinned && state.scrub_scope.kind === 'file';
      return {
        open_files,
        active_file: path,
        scrub_scope: keepFileScope ? { kind: 'file', target: path } : state.scrub_scope,
      };
    }),
  closeFile: (path) =>
    set((state) => {
      const open_files = state.open_files.filter((file) => file !== path);
      const minimized_files = state.minimized_files.filter((file) => file !== path);
      let active_file = state.active_file;
      if (active_file === path) {
        active_file = open_files.length > 0 ? open_files[open_files.length - 1] : null;
      }
      let scrub_scope = state.scrub_scope;
      if (open_files.length === 0 && scrub_scope.kind === 'file') {
        scrub_scope = { kind: 'global' };
      }
      return { open_files, minimized_files, active_file, scrub_scope };
    }),
  setActiveFile: (path) => set({ active_file: path }),
  setActiveSession: (session_id) => set({ active_session_id: session_id }),
  setScrubScope: (scope) => set({ scrub_scope: scope }),
}));
