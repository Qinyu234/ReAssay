import { create } from 'zustand';
import type { Hlc } from '../gateway/types';

export interface DriftBanner {
  wp_id: string;
  hlc: Hlc;
}

interface DriftState {
  banner: DriftBanner | null;
  noteReconciled: (wp_id: string, hlc: Hlc) => void;
  dismiss: () => void;
}

export const useDriftStore = create<DriftState>((set) => ({
  banner: null,
  noteReconciled: (wp_id, hlc) => set({ banner: { wp_id, hlc } }),
  dismiss: () => set({ banner: null }),
}));
