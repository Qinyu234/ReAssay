/**
 * The live simulation: the timer-driven half of the mock.
 *
 * Separated from the gateway class so the class holds only RPC handlers. Every
 * emission here obeys the notification rule — ids + HLC only, except
 * `stream.delta`, which is the single payload-bearing event (`api_contract.md`
 * §2). The clock is injected so a test can drive the whole sequence with no
 * timers at all.
 */

import type { Notification, NotificationFilter } from './types';
import type { Clock } from './fixtures/clock';
import type { SessionBundle } from './fixtures/sessionBuild';
import { MS_PER_SECOND, NS_PER_MS } from './fixtures/clock';
import { BRANCH_PROBE, MOUNT_FS1, WP_ID, makeNode, treeDigest } from './fixtures';
import type { World } from './fixtures';

/** One tick of the simulated narration, split so each chunk looks like a token run. */
const NARRATION = [
  'The double fsync ',
  'is load-bearing, ',
  'so the comment ',
  'is the honest fix ',
  'rather than deletion.',
];

const NARRATION_START_MS = 2_600;
const NARRATION_STEP_MS = 420;
const PROBE_CLOSE_MS = 14_000;
const SNAPSHOT_COMMIT_MS = 22_000;
const DETACHED_PROBE_NS = 96 * MS_PER_SECOND * NS_PER_MS;

export interface SimulationDeps {
  world: World;
  sessions: SessionBundle;
  clock: Clock;
  emit: (notification: Notification) => void;
  schedule: (fn: () => void, delayMs: number) => void;
  nextHlc: () => { wall_ms: number; counter: number };
}

/**
 * Kick off the visible half of the mock: a token stream, a span closing, and a
 * snapshot committing on the probe lane. Returns nothing; the caller owns the
 * timer disposals.
 */
export function startSimulation(deps: SimulationDeps): void {
  emitNarration(deps);
  deps.schedule(() => closeDetachedProbe(deps), PROBE_CLOSE_MS);
  deps.schedule(() => commitProbeSnapshot(deps), SNAPSHOT_COMMIT_MS);
}

/** Token chunks, then the id-only append that tells the client to re-read. */
function emitNarration({ emit, schedule, sessions, nextHlc }: SimulationDeps): void {
  NARRATION.forEach((delta, index) => {
    schedule(
      () => {
        emit({
          event: 'stream.delta',
          context_id: 'ctx_s01_b',
          turn_id: 't_02',
          block_index: 0,
          delta,
        });
        if (index === NARRATION.length - 1) emitNarrationCommitted(emit, sessions, nextHlc);
      },
      NARRATION_START_MS + index * NARRATION_STEP_MS,
    );
  });
}

function emitNarrationCommitted(
  emit: (n: Notification) => void,
  sessions: SessionBundle,
  nextHlc: () => { wall_ms: number; counter: number },
): void {
  const seq = (sessions.events.get('ctx_s01_b')?.length ?? 0) + 1;
  emit({
    event: 'context.event_appended',
    context_id: 'ctx_s01_b',
    seq,
    turn_id: 't_02',
    hlc: nextHlc(),
  });
}

/** The detached fork-lane probe finishes: `span.closed` carries ids + HLC only. */
function closeDetachedProbe({ sessions, emit, nextHlc }: SimulationDeps): void {
  const open = sessions.spans.find(
    (span) =>
      span.session_id === 's_05' &&
      span.name === 'boxfile.run_probe' &&
      span.end_time_ns === undefined,
  );
  if (!open) return;
  open.end_time_ns = open.start_time_ns + DETACHED_PROBE_NS;
  open.status_code = 'OK';
  const session = sessions.sessions.find((candidate) => candidate.session_id === 's_05');
  if (session) session.wait_state = 'Ready';
  const hlc = nextHlc();
  emit({
    event: 'span.closed',
    span_id: open.span_id,
    session_id: 's_05',
    name: open.name,
    start_hlc: { wall_ms: open.hlc_wall_ms, counter: open.hlc_counter },
    end_hlc: hlc,
  });
  emit({ event: 'wait_state.changed', session_id: 's_05', wait_state: 'Ready', hlc });
}

/** A commit on the probe lane: exercises head advance without touching pins. */
function commitProbeSnapshot({ world, emit, nextHlc }: SimulationDeps): void {
  const probe = world.branches.find((branch) => branch.branch_id === BRANCH_PROBE);
  if (!probe) return;
  const hlc = nextHlc();
  const nextSnapId = `snap_live_${world.txLog.length + 1}`;
  const tree = new Map(world.trees.get(probe.head_snap_id) ?? new Map());
  const path = `${MOUNT_FS1}/docs/design.md`;
  const prev = tree.get(path)?.content ?? '';
  tree.set(path, makeNode(path, prev + `\n(probe run recorded at ${hlc.wall_ms})\n`));
  world.trees.set(nextSnapId, tree);
  world.snapshots.set(nextSnapId, {
    snap_id: nextSnapId,
    wp_id: WP_ID,
    parent_snap_id: probe.head_snap_id,
    root_tree_sha256: treeDigest(tree),
    hlc,
  });
  world.txLog.push({
    tx_seq: world.txLog.length + 1,
    branch_id: BRANCH_PROBE,
    hlc_wall_ms: hlc.wall_ms,
    hlc_counter: hlc.counter,
    base_snap_id: probe.head_snap_id,
    new_snap_id: nextSnapId,
    writer_principal: 'session:s_02/agent',
    is_reversible: 1,
    changed_path_count: 1,
    invocation_ids: [`inv_live_${world.txLog.length + 1}`],
    summary: 'probe: record completed benchmark run',
  });
  probe.head_snap_id = nextSnapId;
  probe.head_hlc = hlc;
  probe.version_seq += 1;
  world.heads.set(BRANCH_PROBE, nextSnapId);
  emit({
    event: 'snapshot.committed',
    branch_id: BRANCH_PROBE,
    new_snap_id: nextSnapId,
    tx_seq: world.txLog.length,
    hlc,
  });
}

/** Which listeners should receive a notification. */
export function wants(events: Set<NotificationFilter>, event: Notification['event']): boolean {
  return events.has('*') || events.has(event);
}
