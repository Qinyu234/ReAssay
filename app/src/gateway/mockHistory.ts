/**
 * `eh.*` handlers for `MockGateway` (`api_contract.md` §1.2).
 *
 * Pure functions over the fixture world plus the injected clock, so the gateway
 * class stays a thin transport. Each one maps failures onto pinned error codes
 * and nowhere else does.
 */

import type {
  EhDiffArgs,
  EhForkArgs,
  EhQueryArgs,
  EhReconstructArgs,
  EhRollbackArgs,
} from './client';
import { GatewayError } from './errors';
import { paginate } from './pagination';
import { MAX_PAGE_SIZE } from './pagination';
import type {
  BranchRow,
  EhDiffResult,
  ForkResult,
  Hlc,
  ReconstructResult,
  RollbackResult,
  SnapRef,
  SnapshotInfo,
  TxLogRow,
} from './types';
import {
  BRANCH_MAIN,
  MOUNT_FS1,
  WP_ID,
  copyMountTree,
  treeDigest,
  type Tree,
  type World,
} from './fixtures';
import { diffBetween, listDirectory } from './mockReads';

/** Bytes `eh.reconstruct(path)` returns before setting `truncated`. */
export const FILE_CAP_BYTES = 2 * 1024 * 1024;

/** Read-side history query, sorted by the pinned key `(hlc, counter, tx_seq)`. */
export function queryHistory(world: World, args: EhQueryArgs) {
  const from = args.time_range?.from_hlc;
  const to = args.time_range?.to_hlc;
  const rows = world.txLog.filter((row) => {
    if (args.branch_id && row.branch_id !== args.branch_id) return false;
    if (
      args.filter?.is_reversible !== undefined &&
      row.is_reversible !== args.filter.is_reversible
    ) {
      return false;
    }
    if (args.filter?.writer_principal && row.writer_principal !== args.filter.writer_principal) {
      return false;
    }
    const hlc = { wall_ms: row.hlc_wall_ms, counter: row.hlc_counter };
    if (from && !hlcAtOrAfter(hlc, from)) return false;
    if (to && !hlcBefore(hlc, to)) return false;
    return true;
  });

  const sorted = rows.sort(
    (a, b) => a.hlc_wall_ms - b.hlc_wall_ms || a.hlc_counter - b.hlc_counter || a.tx_seq - b.tx_seq,
  );
  const scoped = args.scope === 'node' ? sorted.slice(0, 1) : sorted;
  return paginate<TxLogRow>(scoped, args.limit, args.cursor, (row) => ({
    w: row.hlc_wall_ms,
    c: row.hlc_counter,
    s: row.tx_seq,
  }));
}

export function diffHistory(
  world: World,
  args: EhDiffArgs,
  resolveSnap: (ref: SnapRef) => string,
): EhDiffResult {
  const pathRef = args.object.kind === 'path' ? args.object.ref : undefined;
  return diffBetween(world, resolveSnap(args.a), resolveSnap(args.b), pathRef);
}

export function reconstruct(
  world: World,
  args: EhReconstructArgs,
  resolveFile: (tree: Tree, path: string) => { content: string } | undefined,
): ReconstructResult {
  const tree = world.trees.get(args.snap_id);
  if (!tree) throw new GatewayError('ErrUnknownSnapshot', { snap_id: args.snap_id });

  if (args.path) {
    const node = resolveFile(tree, args.path);
    if (!node) throw new GatewayError('ErrPathRejected', { path: args.path });
    return { snap_id: args.snap_id, file: encodeFile(node.content) };
  }
  const listing = listDirectory(world, tree, '', MAX_PAGE_SIZE, undefined);
  return {
    snap_id: args.snap_id,
    tree: {
      snap_id: args.snap_id,
      dir_path: '',
      items: listing.items,
      has_more: listing.has_more,
    },
  };
}

/** `eh.fork` materialises a Run-Plane copy mount; Admin roots are untouched. */
export function forkCopyMount(world: World, args: EhForkArgs, hlc: Hlc): ForkResult {
  if (!world.snapshots.has(args.snap_id)) {
    throw new GatewayError('ErrUnknownSnapshot', { snap_id: args.snap_id });
  }
  if (world.roots.some((root) => root.mount_path === args.target_mount_path)) {
    throw new GatewayError('ErrMountPathCollision', { mount_path: args.target_mount_path });
  }

  const suffix = args.snap_id.slice(-4);
  const branchId = `br_fork_${suffix}_${world.branches.length}`;
  const copyMountId = `copy_${suffix}_${world.branches.length}`;
  const copied = copyMountTree(
    world.trees.get(args.snap_id) ?? new Map(),
    MOUNT_FS1,
    args.target_mount_path,
  );
  const newSnapId = nextSnapId(world);

  world.trees.set(newSnapId, copied);
  world.snapshots.set(newSnapId, {
    snap_id: newSnapId,
    wp_id: WP_ID,
    parent_snap_id: args.snap_id,
    root_tree_sha256: treeDigest(copied),
    hlc,
  });
  world.branches.push({
    branch_id: branchId,
    parent_branch_id: BRANCH_MAIN,
    fork_snap_id: args.snap_id,
    head_snap_id: newSnapId,
    version_seq: 0,
    head_hlc: hlc,
    label: args.target_mount_path,
  });
  world.heads.set(branchId, newSnapId);
  world.roots.push({
    mount_path: args.target_mount_path,
    host_path: `D:/work/harbor/.reassay/copies/${copyMountId}`,
    is_private: 1,
    live: false,
    copy_of_snap_id: args.snap_id,
  });

  return { branch_id: branchId, copy_mount_id: copyMountId, new_snap_id: newSnapId };
}

/**
 * `eh.rollback_to` renders as a **forward compensating commit**: the head points
 * at a new snapshot whose tree equals the target, never backwards (§6.4 step 3).
 */
export function rewindTo(world: World, args: EhRollbackArgs, hlc: Hlc): RollbackResult {
  const branch = world.branches.find((candidate) => candidate.branch_id === args.object.ref);
  if (!branch) throw new GatewayError('ErrStaleBranch', { branch_id: args.object.ref });

  const targetHlc = targetHlcOf(world, args);
  const crossed = world.txLog.filter(
    (row) =>
      row.branch_id === branch.branch_id &&
      row.is_reversible === 0 &&
      hlcAfter({ wall_ms: row.hlc_wall_ms, counter: row.hlc_counter }, targetHlc),
  );

  const targetRow = world.txLog.find((row) => row.tx_seq === args.target.tx_seq);
  const targetTree = world.trees.get(targetRow?.new_snap_id ?? branch.head_snap_id) ?? new Map();
  const newSnapId = nextSnapId(world);

  world.trees.set(newSnapId, new Map(targetTree));
  world.snapshots.set(newSnapId, {
    snap_id: newSnapId,
    wp_id: WP_ID,
    parent_snap_id: branch.head_snap_id,
    root_tree_sha256: treeDigest(targetTree),
    hlc,
  });
  branch.head_snap_id = newSnapId;
  branch.head_hlc = hlc;
  branch.version_seq += 1;
  world.heads.set(branch.branch_id, newSnapId);

  world.txLog.push({
    tx_seq: world.txLog.length + 1,
    branch_id: branch.branch_id,
    hlc_wall_ms: hlc.wall_ms,
    hlc_counter: hlc.counter,
    base_snap_id: newSnapId,
    new_snap_id: newSnapId,
    writer_principal: 'human:workbench',
    is_reversible: 1,
    changed_path_count: 0,
    invocation_ids: [],
    summary: `rewind to tx ${args.target.tx_seq ?? 'hlc'} (compensating commit)`,
  });

  return { new_snap_id: newSnapId, crossed_irreversible: crossed };
}

export function branchHead(world: World, branchId: string) {
  const branch = world.branches.find((candidate) => candidate.branch_id === branchId);
  if (!branch) throw new GatewayError('ErrStaleBranch', { branch_id: branchId });
  const snapshot = world.snapshots.get(branch.head_snap_id);
  return {
    branch_id: branch.branch_id,
    head_snap_id: branch.head_snap_id,
    version_seq: branch.version_seq,
    hlc: snapshot?.hlc ?? { wall_ms: 0, counter: 0 },
  };
}

export function snapshotInfo(world: World, snapId: string): SnapshotInfo {
  const snapshot = world.snapshots.get(snapId);
  if (!snapshot) throw new GatewayError('ErrUnknownSnapshot', { snap_id: snapId });
  return snapshot;
}

export function branchesOf(world: World): BranchRow[] {
  return world.branches.map((branch) => ({ ...branch }));
}

/* ------------------------------------------------------------------ */
/* helpers                                                             */
/* ------------------------------------------------------------------ */

function nextSnapId(world: World): string {
  return `snap_${String(world.snapshots.size + 1).padStart(4, '0')}`;
}

function targetHlcOf(world: World, args: EhRollbackArgs): Hlc {
  if (args.target.hlc) return args.target.hlc;
  const row = world.txLog.find((candidate) => candidate.tx_seq === args.target.tx_seq);
  if (!row) throw new GatewayError('ErrUnknownSnapshot', { tx_seq: args.target.tx_seq });
  return { wall_ms: row.hlc_wall_ms, counter: row.hlc_counter };
}

function encodeFile(content: string): { content_base64: string; truncated: boolean } {
  const bytes = new TextEncoder().encode(content);
  const truncated = bytes.length > FILE_CAP_BYTES;
  const slice = truncated ? bytes.slice(0, FILE_CAP_BYTES) : bytes;
  let binary = '';
  const chunkSize = 0x8000;
  for (let i = 0; i < slice.length; i += chunkSize) {
    binary += String.fromCharCode(...slice.subarray(i, i + chunkSize));
  }
  return { content_base64: btoa(binary), truncated };
}

export function hlcAtOrAfter(a: Hlc, b: Hlc): boolean {
  return a.wall_ms > b.wall_ms || (a.wall_ms === b.wall_ms && a.counter >= b.counter);
}

export function hlcAfter(a: Hlc, b: Hlc): boolean {
  return a.wall_ms > b.wall_ms || (a.wall_ms === b.wall_ms && a.counter > b.counter);
}

export function hlcBefore(a: Hlc, b: Hlc): boolean {
  return a.wall_ms < b.wall_ms || (a.wall_ms === b.wall_ms && a.counter < b.counter);
}
