/**
 * The four short session fixtures that together cover every `wait_state`:
 *
 *  - `s_02` (probe lane)   — `WaitingTool`, a detached benchmark still running
 *  - `s_03` (main lane)    — `Stopped`, a scoped halt on a stale base snapshot
 *  - `s_04` (main lane)    — `WaitingHuman`, the three-ticket approval queue
 *  - `s_05` (fork lane)    — `WaitingTool` on the copy mount
 */

import {
  BRANCH_FORK,
  BRANCH_MAIN,
  BRANCH_PROBE,
  S_APPROVE,
  S_PROBE,
  S_STOPPED,
  S_TOOL,
} from './ids';
import { MOUNT_FS1, MOUNT_FORK } from './repo';
import { call, result, text } from './blocks';
import { MODEL_SPEC } from './blocks';
import { BASE_WALL_MS } from './clock';
import type { SessionSeed } from './sessionTypes';

const p = (rel: string) => `${MOUNT_FS1}/${rel}`;
const pf = (rel: string) => `${MOUNT_FORK}/${rel}`;

export const PROBE_SESSION: SessionSeed = {
  session: {
    session_id: S_PROBE,
    wp_id: '',
    branch_id: BRANCH_PROBE,
    active_context_id: 'ctx_s02',
    wait_state: 'WaitingTool',
    wait_reason_json: {
      kind: 'detached_probe',
      argv: ['go', 'test', './internal/queue', '-bench', 'BenchmarkPushBatch1k'],
      slot: 'slot_2',
    },
    tainted_private: 1,
    model_spec: MODEL_SPEC,
    first_hlc: { wall_ms: BASE_WALL_MS + 620_000, counter: 2 },
    active_turn_id: 'p_01',
  },
  events: [
    {
      role: 'user',
      turn_id: 'p_01',
      gap_s: 0,
      blocks: [
        text(
          'On the probe branch, measure whether batching appends into one fsync actually helps, and give me p99 rather than the mean.',
        ),
      ],
    },
    {
      role: 'assistant',
      turn_id: 'p_01',
      gap_s: 5,
      input_snap_id: 'snap_0040',
      blocks: [
        text('Reading the batch path first so the benchmark exercises what is actually merged.'),
        call('call_101', 'fs_cat', { path: p('internal/queue/ring.go') }),
      ],
      tool: {
        name: 'fs_cat',
        args: { path: p('internal/queue/ring.go') },
        duration_ms: 18,
        status: 'OK',
      },
    },
    {
      role: 'tool',
      turn_id: 'p_01',
      gap_s: 0,
      blocks: [result('call_101', 'out/call_101.txt')],
    },
    {
      role: 'assistant',
      turn_id: 'p_01',
      gap_s: 11,
      blocks: [
        text('Writing the benchmark with a fixed payload size so runs are comparable.'),
        call('call_102', 'fs_tee', {
          path: p('internal/queue/ring_bench_test.go'),
          content: 'benchmark\n',
        }),
      ],
      tool: {
        name: 'fs_tee',
        args: { path: p('internal/queue/ring_bench_test.go') },
        duration_ms: 44,
        status: 'OK',
        output_snap_id: 'snap_0041',
      },
      output_snap_id: 'snap_0041',
    },
    {
      role: 'tool',
      turn_id: 'p_01',
      gap_s: 0,
      blocks: [result('call_102', 'out/call_102.txt')],
      output_snap_id: 'snap_0041',
    },
    {
      role: 'assistant',
      turn_id: 'p_01',
      gap_s: 33,
      blocks: [
        text(
          'Running it detached — a 1k×N benchmark takes minutes and there is no reason to block the panel on it.',
        ),
        call('call_103', 'boxfile.run_probe', {
          task: 'bench',
          target: 'internal/queue',
          argv: [
            'go',
            'test',
            './internal/queue',
            '-bench',
            'BenchmarkPushBatch1k',
            '-benchtime',
            '30x',
          ],
          detach: true,
        }),
      ],
      // No duration_ms: the span stays open so the card ticks (`running · …`).
      tool: {
        name: 'boxfile.run_probe',
        args: {
          task: 'bench',
          target: 'internal/queue',
          argv: [
            'go',
            'test',
            './internal/queue',
            '-bench',
            'BenchmarkPushBatch1k',
            '-benchtime',
            '30x',
          ],
          detach: true,
        },
        status: 'UNSET',
        attributes: { detached: true, slot: 'slot_2' },
      },
    },
  ],
  spanEvents: [{ on: 'last', name: 'state.waiting_tool', attributes: { detached: true } }],
};

export const STOPPED_SESSION: SessionSeed = {
  session: {
    session_id: S_STOPPED,
    wp_id: '',
    branch_id: BRANCH_MAIN,
    active_context_id: 'ctx_s03',
    wait_state: 'Stopped',
    wait_reason_json: {
      kind: 'conflict.scoped_halt',
      branch_id: BRANCH_MAIN,
      base_snap_id: 'snap_0031',
      head_snap_id: 'snap_0044',
      detail: 'destructive op planned against a stale base_snap_id',
    },
    tainted_private: 1,
    model_spec: MODEL_SPEC,
    first_hlc: { wall_ms: BASE_WALL_MS + 1_240_000, counter: 1 },
    active_turn_id: 'h_01',
  },
  events: [
    {
      role: 'user',
      turn_id: 'h_01',
      gap_s: 0,
      blocks: [
        text(
          'Promote the winning probe copy back onto main: remove the old ring and move the batched one in.',
        ),
      ],
    },
    {
      role: 'assistant',
      turn_id: 'h_01',
      gap_s: 7,
      blocks: [
        text('That is a destructive pair. I need the branch head to be stable first.'),
        call('call_201', 'eh.query', { scope: 'branch', branch_id: BRANCH_MAIN, limit: 5 }),
      ],
      tool: {
        name: 'eh.query',
        args: { scope: 'branch', branch_id: BRANCH_MAIN, limit: 5 },
        duration_ms: 12,
        status: 'OK',
      },
    },
    {
      role: 'tool',
      turn_id: 'h_01',
      gap_s: 0,
      blocks: [result('call_201', 'out/call_201.txt')],
    },
    {
      role: 'assistant',
      turn_id: 'h_01',
      gap_s: 19,
      blocks: [
        text(
          'The head moved while I was reading: another writer advanced `harbor/main` from `snap_0031` to `snap_0044`, so my planned `fs_rm_r` would have deleted a file I never saw. Stopping rather than retrying — this needs a human decision.',
        ),
        call('call_202', 'fs_rm_r', { path: p('internal/queue') }),
      ],
      tool: {
        name: 'fs_rm_r',
        args: { path: p('internal/queue') },
        duration_ms: 3,
        status: 'ERROR',
        attributes: {
          halt_scope: 'branch',
          branch_id: BRANCH_MAIN,
          status_message:
            'conflict.scoped_halt: base_snap_id snap_0031 is not the branch head snap_0044',
        },
      },
    },
    {
      role: 'tool',
      turn_id: 'h_01',
      gap_s: 0,
      blocks: [result('call_202', 'out/call_202.txt')],
    },
  ],
  spanEvents: [
    { on: 'last', name: 'conflict.scoped_halt', attributes: { branch_id: BRANCH_MAIN } },
  ],
};

export const APPROVE_SESSION: SessionSeed = {
  session: {
    session_id: S_APPROVE,
    wp_id: '',
    branch_id: BRANCH_MAIN,
    active_context_id: 'ctx_s04',
    wait_state: 'WaitingHuman',
    wait_reason_json: {
      kind: 'approval_required',
      ticket_ids: ['tk_a1b2', 'tk_c3d4', 'tk_e5f6', 'tk_g7h8'],
      detail: '2 write tickets, 2 destructive tickets',
    },
    tainted_private: 1,
    model_spec: MODEL_SPEC,
    first_hlc: { wall_ms: BASE_WALL_MS + 1_860_000, counter: 3 },
    active_turn_id: 'a_01',
  },
  events: [
    {
      role: 'user',
      turn_id: 'a_01',
      gap_s: 0,
      blocks: [
        text(
          'Update the design doc with the overflow ordering note, then clean the probe scratch directory and push the result.',
        ),
      ],
    },
    {
      role: 'assistant',
      turn_id: 'a_01',
      gap_s: 6,
      input_snap_id: 'snap_0031',
      blocks: [
        text(
          'The doc edit is a write; the scratch cleanup and the module fetch are both irreversible, so those need you.',
        ),
        call('call_301', 'fs_cat', { path: p('docs/design.md') }),
      ],
      tool: {
        name: 'fs_cat',
        args: { path: p('docs/design.md') },
        duration_ms: 21,
        status: 'OK',
      },
    },
    {
      role: 'tool',
      turn_id: 'a_01',
      gap_s: 0,
      blocks: [result('call_301', 'out/call_301.txt')],
    },
    {
      role: 'assistant',
      turn_id: 'a_01',
      gap_s: 14,
      blocks: [
        text('Appending the section. Two writes in a row, so they arrive as one checklist.'),
        call('call_302', 'fs_sed', {
          path: p('docs/design.md'),
          find: '## Overflow ordering',
          replace: '## Overflow ordering (reviewed)',
        }),
      ],
      tool: {
        name: 'fs_sed',
        args: { path: p('docs/design.md') },
        duration_ms: 29,
        status: 'UNSET',
        attributes: { awaiting: 'exec_ticket' },
      },
    },
    {
      role: 'assistant',
      turn_id: 'a_01',
      gap_s: 2,
      blocks: [
        call('call_303', 'fs_tee', {
          path: p('docs/design.md'),
          content: 'appended section\n',
        }),
      ],
      tool: {
        name: 'fs_tee',
        args: { path: p('docs/design.md') },
        duration_ms: 33,
        status: 'UNSET',
        attributes: { awaiting: 'exec_ticket' },
      },
    },
  ],
  spanEvents: [{ on: 'last', name: 'state.waiting_human', attributes: { tickets: 4 } }],
};

export const TOOL_SESSION: SessionSeed = {
  session: {
    session_id: S_TOOL,
    wp_id: '',
    branch_id: BRANCH_FORK,
    parent_session_id: S_PROBE,
    active_context_id: 'ctx_s05',
    wait_state: 'WaitingTool',
    wait_reason_json: {
      kind: 'detached_probe',
      argv: ['go', 'test', './...'],
      slot: 'slot_1',
    },
    tainted_private: 1,
    model_spec: MODEL_SPEC,
    first_hlc: { wall_ms: BASE_WALL_MS + 2_400_000, counter: 0 },
    active_turn_id: 'w_01',
  },
  events: [
    {
      role: 'user',
      turn_id: 'w_01',
      gap_s: 0,
      blocks: [text('Run the full test suite on the fork copy and tell me what breaks.')],
    },
    {
      role: 'assistant',
      turn_id: 'w_01',
      gap_s: 4,
      blocks: [
        text('Detaching this one — the suite takes a while and I do not want to hold the panel.'),
        call('call_401', 'boxfile.run_probe', {
          task: 'test',
          target: '@fork-3f9c',
          argv: ['go', 'test', './...', '-count=1'],
          detach: true,
        }),
      ],
      tool: {
        name: 'boxfile.run_probe',
        args: {
          task: 'test',
          target: '@fork-3f9c',
          argv: ['go', 'test', './...', '-count=1'],
          detach: true,
        },
        status: 'UNSET',
        attributes: { detached: true, slot: 'slot_1' },
      },
    },
  ],
  spanEvents: [{ on: 'last', name: 'state.waiting_tool', attributes: { detached: true } }],
};

export { pf };
