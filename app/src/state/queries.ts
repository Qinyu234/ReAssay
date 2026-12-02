/**
 * Data hooks over the Gateway port.
 *
 * Every one of these is a projection helper, not a cache of SQLite: the shape
 * returned is exactly what the panel renders, and each hook names the
 * `api_contract.md` method it wraps.
 */

import { useQuery } from '@tanstack/react-query';
import { useMemo } from 'react';
import { useGateway, useSnapQuery, headKey } from './gateway';
import { useCursorStore } from './stores';
import type {
  BranchRow,
  ContextEvent,
  EhDiffResult,
  SessionRow,
  SnapshotInfo,
  SpanRow,
  Ticket,
  TreeEntry,
  TxLogRow,
  WorkspaceRoot,
} from '../gateway/types';
import type { TreeEntryItem } from '../gateway/client';

/* §1.1 workspace.list_roots — one wp, so one query for the whole app. */
export function useWorkspaceRoots(wpId: string) {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['roots', wpId],
    queryFn: () => gateway['workspace.list_roots']({ wp_id: wpId }),
    enabled: Boolean(wpId),
  });
}

/** Roots + copy mounts, flattened, with a stable lookup by mount path. */
export function useMounts(wpId: string) {
  const { data, ...rest } = useWorkspaceRoots(wpId);
  const mounts = useMemo(() => {
    const roots: WorkspaceRoot[] = data?.roots ?? [];
    return [...roots].sort((a, b) => a.mount_path.localeCompare(b.mount_path));
  }, [data]);
  return { mounts, ...rest };
}

/* §1.2 branch.list */
export function useBranches(wpId: string) {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['branches', wpId],
    queryFn: () => gateway['branch.list']({ wp_id: wpId }),
    enabled: Boolean(wpId),
    staleTime: 5_000,
  });
}

/**
 * Branch head pointer — the only mutable read. Keyed separately so
 * `snapshot.committed` can refetch it without touching snapshot caches.
 */
export function useBranchHead(branchId: string | undefined) {
  const gateway = useGateway();
  return useQuery({
    queryKey: headKey(branchId ?? ''),
    queryFn: () => gateway['branch.head']({ branch_id: branchId! }),
    enabled: Boolean(branchId),
    staleTime: 0,
  });
}

/* EXTENSION snapshot.get */
export function useSnapshot(snapId: string | undefined) {
  const gateway = useGateway();
  return useQuery<SnapshotInfo>({
    queryKey: ['snap', snapId ?? ''],
    queryFn: () => gateway['snapshot.get']({ snap_id: snapId! }),
    enabled: Boolean(snapId),
    staleTime: Infinity,
  });
}

/**
 * `eh.query` for one lane, windowed by HLC. This is the ChangedFilesPanel +
 * DiffTimelineStrip source: `tx_log` rows ordered by `(hlc, tx_seq)`.
 */
export function useLaneHistory(branchId: string | undefined, limit = 200) {
  const gateway = useGateway();
  const wpId = useCursorStore((s) => s.wp_id);
  return useQuery({
    queryKey: ['lane', branchId ?? '', limit],
    queryFn: () =>
      gateway['eh.query']({
        wp_id: wpId,
        branch_id: branchId,
        scope: 'branch',
        limit,
      }),
    enabled: Boolean(branchId && wpId),
    staleTime: 2_000,
  });
}

/** `tree.list` — one directory level, keyset-paginated, never the whole tree. */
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

/**
 * `fs_sed_r` — a 2000-line window at a snapshot pin. The reader only ever asks
 * for the window it is about to render (`frontend.md` §1 payload rule).
 */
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

/** `eh.diff(object, a, b)` — changed paths, hunks only when ≤50 changed. */
export function useDiff(
  objectRef: string,
  aSnap: string | undefined,
  bSnap: string | undefined,
  kind: 'path' | 'snapshot' | 'workspace' = 'snapshot',
) {
  const gateway = useGateway();
  return useSnapQuery(
    'eh.diff',
    `${aSnap}..${bSnap}`,
    { ref: objectRef, kind },
    () =>
      gateway['eh.diff']({
        object: { kind, ref: objectRef },
        a: { snap_id: aSnap! },
        b: { snap_id: bSnap! },
      }),
    { enabled: Boolean(aSnap && bSnap) },
  );
}

/** `session.list` — the Sessions rail. */
export function useSessions(wpId: string, waitState?: SessionRow['wait_state']) {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['sessions', wpId, waitState ?? 'all'],
    queryFn: () => gateway['session.list']({ wp_id: wpId, wait_state: waitState, limit: 200 }),
    enabled: Boolean(wpId),
    staleTime: 3_000,
  });
}

/** `session.get` */
export function useSession(sessionId: string | undefined) {
  const gateway = useGateway();
  return useQuery<SessionRow>({
    queryKey: ['session', sessionId ?? ''],
    queryFn: () => gateway['session.get']({ session_id: sessionId! }),
    enabled: Boolean(sessionId),
    staleTime: 1_000,
  });
}

/**
 * `context.read` — append-only pages. `from_seq` is the cursor; the prefix is
 * never refetched, so `keepPreviousData` guarantees a stable transcript.
 */
export function useContextEvents(contextId: string | undefined) {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['context', contextId ?? ''],
    queryFn: () => gateway['context.read']({ context_id: contextId!, limit: 200 }),
    enabled: Boolean(contextId),
    staleTime: 1_000,
  });
}

/** `trace.query` — the SpanTree inspector source. */
export function useTrace(sessionId: string | undefined) {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['trace', sessionId ?? ''],
    queryFn: () => gateway['trace.query']({ session_id: sessionId, limit: 200 }),
    enabled: Boolean(sessionId),
    staleTime: 1_000,
  });
}

/** `approval.list` — pending tickets for the rail and the approval rail badge. */
export function useApprovals(status: 'pending' | 'decided' = 'pending') {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['approvals', status],
    queryFn: () => gateway['approval.list']({ status, limit: 200 }),
    staleTime: 1_000,
    refetchInterval: 15_000, // countdowns must not be stale for long
  });
}

/** `session.grant.get` — the grant preview in the ForkDialog / approval cards. */
export function useGrants(sessionId: string | undefined) {
  const gateway = useGateway();
  return useQuery({
    queryKey: ['grants', sessionId ?? ''],
    queryFn: () => gateway['session.grant.get']({ session_id: sessionId! }),
    enabled: Boolean(sessionId),
    staleTime: Infinity,
  });
}

/* ------------------------------------------------------------------ */
/* Derived helpers                                                     */
/* ------------------------------------------------------------------ */

/** Index an event list by `call_id` so ToolCallCards can find their span. */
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

/** Flatten `tree.list` pages into one level (the hook already caps at 200). */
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

export type { BranchRow, ContextEvent, EhDiffResult, SessionRow, SpanRow, Ticket, TxLogRow };
