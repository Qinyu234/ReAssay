import { createContext, useContext } from 'react';
import type { Hlc, TxLogRow } from '../../gateway/types';
import type { FileMode, PinMode } from '../../state/stores';

export interface WorkspaceContextValue {
  wp_id: string;
  branch_id: string;
  snap_id: string;
  hlc: Hlc;
  mode: PinMode;
  atParam: string | null;

  selectedPath: string | null;
  selectPath: (path: string | null) => void;
  fileMode: FileMode;
  setFileMode: (mode: FileMode) => void;

  scrubTxSeq: number | null;
  setScrubTxSeq: (txSeq: number | null) => void;
  compareSnapId: string;
  baseSnapId: string | null;

  density: 'comfortable' | 'compact';
  setDensity: (mode: 'comfortable' | 'compact') => void;

  laneRows: TxLogRow[];
  snapForTx: (txSeq: number) => string | null;
}

export const WorkspaceContext = createContext<WorkspaceContextValue | null>(null);

export function useWorkspace(): WorkspaceContextValue {
  const value = useContext(WorkspaceContext);
  if (!value) throw new Error('useWorkspace must be used inside <WorkspaceContext.Provider>');
  return value;
}
