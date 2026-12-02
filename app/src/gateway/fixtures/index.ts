/**
 * Barrel for the fixture world.
 *
 * Files import from here rather than reaching into individual fixture modules,
 * so the split (repo / tree / tx* / session*) stays an implementation detail.
 */

export {
  APPROVAL_TIMEOUT_MS,
  BASE_WALL_MS,
  HLC_COUNTER_MODULUS,
  MS_PER_MINUTE,
  MS_PER_SECOND,
  NS_PER_MS,
  manualClock,
  systemClock,
  type Clock,
} from './clock';
export { BRANCH_FORK, BRANCH_MAIN, BRANCH_PROBE, MOUNT_FORK, WP_ID } from './ids';
export { MOUNT_FS1, MOUNT_FS2, type FileSeed } from './repo';
export { buildSessions, type SessionBundle } from './sessionBuild';
export { buildTickets } from './tickets';
export {
  applyOps,
  cloneTree,
  copyMountTree,
  countLines,
  fakeSha,
  makeNode,
  sha256Of,
  subtreeDigest,
  treeDigest,
  type FileNode,
  type Tree,
  type TreeOp,
} from './tree';
export { buildWorld, txForSnapshot, type World } from './world';
export type { TxFixture } from './types';
export type { SessionSeed } from './sessionTypes';
