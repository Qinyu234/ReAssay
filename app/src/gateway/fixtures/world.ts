/**
 * Fixture world construction.
 *
 * Order mirrors the DDL, not the UI:
 *   meta_workspaces / meta_workspace_roots
 *   → snapshots + file_trees (derived by replaying `tx_log.forward_ops_json`)
 *   → branches + workspace_copy_mounts
 *
 * Every snapshot is materialised by applying its transaction's forward ops to the
 * base tree, so `eh.diff`, `fs_cat@snap`, `tree.list@snap` and the Time Tree
 * agree by construction (`schema_and_contracts.md` §1.2).
 */

import type { BranchRow, Hlc, SnapshotInfo, TxLogRow, WorkspaceRoot } from '../types';
import { BASE_WALL_MS, HLC_COUNTER_MODULUS, MS_PER_SECOND } from './clock';
import { BRANCH_FORK, BRANCH_MAIN, BRANCH_PROBE, MOUNT_FORK, WP_ID } from './ids';
import { MOUNT_FS1, MOUNT_FS2 } from './repo';
import { FORK_TXS } from './txFork';
import { MAIN_TXS } from './txMain';
import { PROBE_TXS } from './txProbe';
import type { TxFixture } from './types';
import { applyOps, copyMountTree, treeDigest, type Tree } from './tree';

export interface World {
  workspace: { wp_id: string; name: string; is_private: 0 | 1; workspace_kind: string };
  roots: WorkspaceRoot[];
  branches: BranchRow[];
  snapshots: Map<string, SnapshotInfo>;
  trees: Map<string, Tree>;
  txLog: TxLogRow[];
  /** Live head pointer per branch — the only mutable thing (§5.1). */
  heads: Map<string, string>;
  rootSnapId: string;
  /** `tx_seq` → `new_snap_id`, so a scrub position resolves in O(1). */
  snapByTx: Map<number, string>;
}

/** Tx index after which each fork lane is cut from main. */
const FORK_POINTS: Record<string, number> = {
  [BRANCH_PROBE]: 17,
  [BRANCH_FORK]: 8,
};

const ROOT_SNAP_ID = 'snap_0000';

interface BuilderState {
  wall: number;
  counter: number;
  snapSeq: number;
  txSeq: number;
}

/** Build the whole fixture world. Pure: no I/O, no clock reads. */
export function buildWorld(): World {
  const snapshots = new Map<string, SnapshotInfo>();
  const trees = new Map<string, Tree>();
  const txLog: TxLogRow[] = [];
  const heads = new Map<string, string>();
  const snapByTx = new Map<number, string>();
  const lastHlc = new Map<string, Hlc>();
  const forkPoint = new Map<string, string>();

  const rootTree: Tree = new Map();
  snapshots.set(ROOT_SNAP_ID, {
    snap_id: ROOT_SNAP_ID,
    wp_id: WP_ID,
    root_tree_sha256: treeDigest(rootTree),
    hlc: { wall_ms: BASE_WALL_MS - MS_PER_SECOND * 3600, counter: 0 },
  });
  trees.set(ROOT_SNAP_ID, rootTree);

  const state: BuilderState = { wall: BASE_WALL_MS, counter: 0, snapSeq: 1, txSeq: 0 };

  const commit = (fixture: TxFixture): TxLogRow => {
    state.wall += fixture.gap_s * MS_PER_SECOND + 137;
    state.counter = (state.counter + 1) % HLC_COUNTER_MODULUS;
    const hlc: Hlc = { wall_ms: state.wall, counter: state.counter };

    const base = heads.get(fixture.branch_id) ?? ROOT_SNAP_ID;
    const baseTree = trees.get(base) ?? rootTree;
    const nextTree = applyOps(baseTree, fixture.ops);
    const reversible = fixture.is_reversible ?? 1;
    state.txSeq += 1;

    // Irreversible rows keep new_snap_id = base_snap_id (DDL CHECK §1.2).
    const newSnapId =
      reversible === 1 ? materialise(state, snapshots, trees, base, nextTree, hlc) : base;
    if (reversible === 1) heads.set(fixture.branch_id, newSnapId);

    const row: TxLogRow = {
      tx_seq: state.txSeq,
      branch_id: fixture.branch_id,
      hlc_wall_ms: hlc.wall_ms,
      hlc_counter: hlc.counter,
      base_snap_id: base,
      new_snap_id: newSnapId,
      writer_principal: fixture.writer_principal,
      is_reversible: reversible,
      changed_path_count: new Set(
        fixture.ops.map((op) => (op.kind === 'mv' ? `${op.from}>${op.to}` : op.path)),
      ).size,
      invocation_ids: fixture.invocation_ids ?? [],
      descriptor_json:
        reversible === 0 ? (fixture.descriptor_json ?? '{"kind":"external_effect"}') : null,
      summary: fixture.summary,
    };
    txLog.push(row);
    snapByTx.set(row.tx_seq, newSnapId);
    lastHlc.set(fixture.branch_id, hlc);
    return row;
  };

  MAIN_TXS.forEach((fixture, index) => {
    commit(fixture);
    for (const [branch, at] of Object.entries(FORK_POINTS)) {
      if (index === at) forkPoint.set(branch, heads.get(BRANCH_MAIN)!);
    }
  });

  heads.set(BRANCH_PROBE, forkPoint.get(BRANCH_PROBE)!);
  for (const fixture of PROBE_TXS) commit(fixture);

  // The copy lane starts from a materialised copy of the forked snapshot under
  // its own mount path, then diverges there.
  const forkBaseSnap = forkPoint.get(BRANCH_FORK)!;
  const forkBase = trees.get(forkBaseSnap) ?? rootTree;
  heads.set(BRANCH_FORK, forkBaseSnap);
  trees.set(
    forkBaseSnap,
    new Map([...forkBase, ...copyMountTree(forkBase, MOUNT_FS1, MOUNT_FORK)]),
  );
  for (const fixture of FORK_TXS) commit(fixture);

  return {
    workspace: { wp_id: WP_ID, name: 'harbor', is_private: 1, workspace_kind: 'standard' },
    roots: buildRoots(forkPoint.get(BRANCH_FORK)),
    branches: buildBranches(heads, lastHlc, forkPoint),
    snapshots,
    trees,
    txLog,
    heads,
    rootSnapId: ROOT_SNAP_ID,
    snapByTx,
  };
}

/**
 * Store one snapshot, deduping on `root_tree_sha256` (two transactions that
 * produce the same tree are the same snapshot — §6.1 `SnapNode`).
 */
function materialise(
  state: BuilderState,
  snapshots: Map<string, SnapshotInfo>,
  trees: Map<string, Tree>,
  parent: string,
  tree: Tree,
  hlc: Hlc,
): string {
  const digest = treeDigest(tree);
  for (const existing of snapshots.values()) {
    if (existing.root_tree_sha256 === digest) {
      trees.set(existing.snap_id, tree);
      return existing.snap_id;
    }
  }
  const snapId = `snap_${String(state.snapSeq).padStart(4, '0')}`;
  state.snapSeq += 1;
  snapshots.set(snapId, {
    snap_id: snapId,
    wp_id: WP_ID,
    parent_snap_id: parent,
    root_tree_sha256: digest,
    hlc,
  });
  trees.set(snapId, tree);
  return snapId;
}

function buildRoots(forkBaseSnap: string | undefined): WorkspaceRoot[] {
  const roots: WorkspaceRoot[] = [
    { mount_path: MOUNT_FS1, host_path: 'D:/work/harbor', is_private: 1, live: true },
    {
      mount_path: MOUNT_FS2,
      host_path: 'D:/work/harbor/third_party/probe-kit',
      is_private: 1,
      live: true,
    },
  ];
  if (forkBaseSnap) {
    roots.push({
      mount_path: MOUNT_FORK,
      host_path: 'D:/work/harbor/.reassay/copies/3f9c1a',
      is_private: 1,
      live: false,
      copy_of_snap_id: forkBaseSnap,
    });
  }
  return roots;
}

function buildBranches(
  heads: Map<string, string>,
  lastHlc: Map<string, Hlc>,
  forkPoint: Map<string, string>,
): BranchRow[] {
  return [
    {
      branch_id: BRANCH_MAIN,
      head_snap_id: heads.get(BRANCH_MAIN)!,
      fork_snap_id: ROOT_SNAP_ID,
      version_seq: MAIN_TXS.length,
      head_hlc: lastHlc.get(BRANCH_MAIN)!,
      label: 'harbor/main',
    },
    {
      branch_id: BRANCH_PROBE,
      parent_branch_id: BRANCH_MAIN,
      fork_snap_id: forkPoint.get(BRANCH_PROBE)!,
      head_snap_id: heads.get(BRANCH_PROBE)!,
      version_seq: PROBE_TXS.length,
      head_hlc: lastHlc.get(BRANCH_PROBE)!,
      label: 'harbor/probe',
    },
    {
      branch_id: BRANCH_FORK,
      parent_branch_id: BRANCH_MAIN,
      fork_snap_id: forkPoint.get(BRANCH_FORK)!,
      head_snap_id: heads.get(BRANCH_FORK)!,
      version_seq: FORK_TXS.length,
      head_hlc: lastHlc.get(BRANCH_FORK)!,
      label: 'harbor/@fork-3f9c',
    },
  ];
}

/** Resolve which `tx_log` row produced a snapshot. */
export function txForSnapshot(world: World, snapId: string): TxLogRow | undefined {
  return world.txLog.find((row) => row.new_snap_id === snapId);
}

export { BASE_WALL_MS };
