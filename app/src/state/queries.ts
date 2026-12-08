import { useQuery } from '@tanstack/react-query';
import { useMemo } from 'react';
import { useGateway, useSnapQuery, headKey } from './gateway';
import { useCursorStore } from './stores';
import type {
  BranchRow,
  ContextEvent,
  HistoryDiffResult,
  SessionRow,
  SnapshotInfo,
  SpanRow,
  Ticket,
  TreeEntry,
  TxLogRow,
  WorkspaceRoot,
} from '../gateway/types';
import type { TreeEntryItem } from '../gateway/client';

export function useWorkspaceRoots(wpId: string) {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['roots', wpId],
    queryFn: () => gateway['workspace.list_roots']({ wp_id: wpId }),
    enabled: Boolean(wpId),
  });
}

export function useMounts(wpId: string) {
  const { data, ...rest } = useWorkspaceRoots(wpId);
  const mounts = useMemo(() => {
    const roots: WorkspaceRoot[] = data?.roots ?? [];
    return [...roots].sort((a, b) => a.mount_path.localeCompare(b.mount_path));
  }, [data]);
  return { mounts, ...rest };
}

export function useBranches(wpId: string) {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['branches', wpId],
    queryFn: () => gateway['branch.list']({ wp_id: wpId }),
    enabled: Boolean(wpId),
    staleTime: 5_000,
  });
}

export function useBranchHead(branchId: string | undefined) {
  const gateway = useGateway();
  return useQuery({
    queryKey: headKey(branchId ?? ''),
    queryFn: () => gateway['branch.head']({ branch_id: branchId! }),
    enabled: Boolean(branchId),
    staleTime: 0,
  });
}

export function useSnapshot(snapId: string | undefined) {
  const gateway = useGateway();
  return useQuery<SnapshotInfo>({
    queryKey: ['snap', snapId ?? ''],
    queryFn: () => gateway['snapshot.get']({ snap_id: snapId! }),
    enabled: Boolean(snapId),
    staleTime: Infinity,
  });
}

export function useLaneHistory(branchId: string | undefined, limit = 200) {
  const gateway = useGateway();
  const wpId = useCursorStore((s) => s.wp_id);
  return useQuery({
    queryKey: ['lane', branchId ?? '', limit],
    queryFn: () =>
      gateway['history.query']({
        wp_id: wpId,
        branch_id: branchId,
        scope: 'branch',
        limit,
      }),
    enabled: Boolean(branchId && wpId),
    staleTime: 2_000,
  });
}

export function useDirectory(
  wpId: string,
  snapId: string | undefined,
  dirPath: string,
  opts?: { enabled?: boolean },
) {
  const gateway = useGateway();
  return useSnapQuery(
    'tree.list',
    snapId,
    { dir: dirPath, wp: wpId },
    () =>
      gateway['tree.list']({
        wp_id: wpId,
        base_snap_id: snapId!,
        dir_path: dirPath,
        limit: 200,
      }),
    { enabled: opts?.enabled ?? true, staleTime: Infinity },
  );
}

export function useFileWindow(
  snapId: string | undefined,
  path: string | null,
  start = 1,
  end = 2000,
) {
  const gateway = useGateway();
  return useSnapQuery(
    'fs_sed_r',
    snapId,
    { path, start, end },
    () =>
      gateway['fs_sed_r']({
        path: path!,
        base_snap_id: snapId!,
        start_line: start,
        end_line: end,
      }),
    { enabled: Boolean(path) },
  );
}

export function useDiff(
  objectRef: string,
  aSnap: string | undefined,
  bSnap: string | undefined,
  kind: 'path' | 'snapshot' | 'workspace' = 'snapshot',
) {
  const gateway = useGateway();
  return useSnapQuery(
    'history.diff',
    `${aSnap}..${bSnap}`,
    { ref: objectRef, kind },
    () =>
      gateway['history.diff']({
        object: { kind, ref: objectRef },
        a: { snap_id: aSnap! },
        b: { snap_id: bSnap! },
      }),
    { enabled: Boolean(aSnap && bSnap) },
  );
}

export function useSessions(wpId: string, waitState?: SessionRow['wait_state']) {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['sessions', wpId, waitState ?? 'all'],
    queryFn: () => gateway['session.list']({ wp_id: wpId, wait_state: waitState, limit: 200 }),
    enabled: Boolean(wpId),
    staleTime: 3_000,
  });
}

export function useSession(sessionId: string | undefined) {
  const gateway = useGateway();
  return useQuery<SessionRow>({
    queryKey: ['session', sessionId ?? ''],
    queryFn: () => gateway['session.get']({ session_id: sessionId! }),
    enabled: Boolean(sessionId),
    staleTime: 1_000,
  });
}

export function useContextEvents(contextId: string | undefined) {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['context', contextId ?? ''],
    queryFn: () => gateway['context.read']({ context_id: contextId!, limit: 200 }),
    enabled: Boolean(contextId),
    staleTime: 1_000,
  });
}

export function useTrace(sessionId: string | undefined) {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['trace', sessionId ?? ''],
    queryFn: () => gateway['trace.query']({ session_id: sessionId, limit: 200 }),
    enabled: Boolean(sessionId),
    staleTime: 1_000,
  });
}

export function useApprovals(status: 'pending' | 'decided' = 'pending') {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['approvals', status],
    queryFn: () => gateway['approval.list']({ status, limit: 200 }),
    staleTime: 1_000,
    refetchInterval: 15_000, // countdowns must not be stale for long
  });
}

export function useGrants(sessionId: string | undefined) {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['grants', sessionId ?? ''],
    queryFn: () => gateway['session.grant.get']({ session_id: sessionId! }),
    enabled: Boolean(sessionId),
    staleTime: Infinity,
  });
}

export function indexSpansByName(spans: SpanRow[]) {
  const bySeq = new Map<string, SpanRow[]>();
  for (const span of spans) {
    if (!span.context_seq) continue;
    const key = `${span.context_id}:${span.context_seq}`;
    const list = bySeq.get(key) ?? [];
    list.push(span);
    bySeq.set(key, list);
  }
  return bySeq;
}

export function levelEntries(page: { items: TreeEntryItem[] } | undefined): TreeEntry[] {
  return (page?.items ?? []).map((item) => ({
    name: item.name,
    path: item.path,
    kind: item.kind,
    size: item.size,
    exec: item.exec,
    blob_sha256: item.blob_sha256,
    tree_sha256: item.tree_sha256,
  }));
}

export type { BranchRow, ContextEvent, HistoryDiffResult, SessionRow, SpanRow, Ticket, TxLogRow };
