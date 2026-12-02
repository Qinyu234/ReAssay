/**
 * Workspace route context (`frontend.md` §4.1).
 *
 * The route owns `{cursor, selectedPath, mode}`; everything else is derived
 * query data. Panels are dockview children, so the owner ships this context
 * rather than props — a docked panel can be dragged anywhere and still know
 * which file and which pin it is showing.
 */

import { createContext, useContext } from 'react';
import type { Hlc, TxLogRow } from '../../gateway/types';
import type { FileMode, PinMode } from '../../state/stores';

export interface WorkspaceContextValue {
  wp_id: string;
  branch_id: string;
  /** The pin every read uses. `null` while the workspace is still loading. */
  snap_id: string;
  hlc: Hlc;
  mode: PinMode;
  /** `?at=` address, when the URL pinned a historical snapshot. */
  atParam: string | null;

  selectedPath: string | null;
  selectPath: (path: string | null) => void;
  fileMode: FileMode;
  setFileMode: (mode: FileMode) => void;

  /** Scrub position over `tx_log`: `null` = live head. */
  scrubTxSeq: number | null;
  setScrubTxSeq: (txSeq: number | null) => void;
  /** Snapshot the scrub resolves to (equals `snap_id` when live). */
  compareSnapId: string;
  /** The snapshot immediately before `compareSnapId` on this lane (diff base). */
  baseSnapId: string | null;

  /** Local density per panel kind (§2 density modes). */
  density: 'comfortable' | 'compact';
  setDensity: (mode: 'comfortable' | 'compact') => void;

  /** The lane's `tx_log` window — shared by the SCM list and the timeline strip. */
  laneRows: TxLogRow[];
  /** Resolve a `tx_seq` to its snapshot, for scrubbing. */
  snapForTx: (txSeq: number) => string | null;
}

export const WorkspaceContext = createContext<WorkspaceContextValue | null>(null);

export function useWorkspace(): WorkspaceContextValue {
  const value = useContext(WorkspaceContext);
  if (!value) throw new Error('useWorkspace must be used inside <WorkspaceContext.Provider>');
  return value;
}
