/**
 * `s_01` — the primary session: a real debugging story with a `/compact`
 * boundary, a merged run of identical calls, and one long probe.
 *
 * Everything here is what a human would see in the transcript, so the fixtures
 * read like work rather than lorem text.
 */

import { MOUNT_FS1 } from './repo';
import { call, opaque, result, text } from './blocks';
import type { EventSeed } from './sessionTypes';

const p = (rel: string) => `${MOUNT_FS1}/${rel}`;

export const MAIN_EVENTS: EventSeed[] = [
  {
    role: 'user',
    turn_id: 't_01',
    gap_s: 0,
    blocks: [
      text(
        "harbor's WAL loses the last entry when the process is killed between the write and the fsync. Find where the durability barrier is missing and fix it. Keep the ring buffer's error contract unchanged.",
      ),
    ],
  },
  {
    role: 'assistant',
    turn_id: 't_01',
    gap_s: 4,
    input_snap_id: 'snap_0018',
    blocks: [
      text(
        'Starting from the append path. I want the whole segment implementation and the ring that calls into it before changing anything.',
      ),
      call('call_001', 'fs_cat', { path: p('internal/wal/segment.go') }),
    ],
    tool: {
      name: 'fs_cat',
      args: { path: p('internal/wal/segment.go') },
      duration_ms: 41,
      status: 'OK',
    },
  },
  {
    role: 'tool',
    turn_id: 't_01',
    gap_s: 0,
    blocks: [result('call_001', 'out/call_001.txt')],
  },
  {
    role: 'assistant',
    turn_id: 't_01',
    gap_s: 9,
    blocks: [
      text(
        '`Append` does call `Sync`, so the barrier exists on the happy path. The gap must be upstream: `Push` assigns `seq = r.tail` and only bumps `tail` after `Append` returns, which looks right. Reading the ring and the segment test together.',
      ),
      call('call_002', 'fs_cat', { path: p('internal/queue/ring.go') }),
      call('call_003', 'fs_cat', { path: p('internal/wal/segment_test.go') }),
    ],
    tool: {
      name: 'fs_cat',
      args: { path: p('internal/queue/ring.go') },
      duration_ms: 27,
      status: 'OK',
      children: [
        { name: 'snapshot.resolve', duration_ms: 6, kind: 'INTERNAL' },
        { name: 'blob.read', duration_ms: 14, kind: 'INTERNAL', attributes: { raw_size: 2148 } },
      ],
    },
  },
  {
    role: 'tool',
    turn_id: 't_01',
    gap_s: 0,
    blocks: [result('call_002', 'out/call_002.txt'), result('call_003', 'out/call_003.txt')],
  },
  {
    role: 'assistant',
    turn_id: 't_01',
    gap_s: 12,
    blocks: [
      text(
        'The test only asserts the file size, never that the record survives a reopen. That is why the regression slipped through: the durability claim is untested. Searching every sync call site before adding a barrier.',
      ),
      call('call_004', 'fs_grep', { pattern: 'f\\.Sync\\(\\)', path_prefix: p('internal') }),
    ],
    tool: {
      name: 'fs_grep',
      args: { pattern: 'f\\.Sync\\(\\)', path_prefix: p('internal') },
      duration_ms: 63,
      status: 'OK',
      attributes: { matches: 3 },
    },
  },
  {
    role: 'tool',
    turn_id: 't_01',
    gap_s: 0,
    blocks: [result('call_004', 'out/call_004.txt')],
  },
  {
    role: 'assistant',
    turn_id: 't_01',
    gap_s: 21,
    blocks: [
      text(
        'Three call sites, and one — `AppendCompressed` — writes through `appendRecord` without a barrier. That is the hole. I need to introduce `appendRecord` so both paths share the fsync rather than duplicating the sequence.',
      ),
      opaque('deepseek-official:openai_chat:deepseek-v4.1-prover', 1840),
    ],
  },
  {
    role: 'assistant',
    turn_id: 't_01',
    gap_s: 6,
    blocks: [
      call('call_005', 'fs_sed', {
        path: p('internal/wal/segment.go'),
        find: 'if err := s.f.Sync(); err != nil {',
        replace: 'if err := s.appendRecord(seq, payload, 0); err != nil {',
      }),
    ],
    tool: {
      name: 'fs_sed',
      args: {
        path: p('internal/wal/segment.go'),
        find: 'if err := s.f.Sync(); err != nil {',
        replace: 'if err := s.appendRecord(seq, payload, 0); err != nil {',
      },
      duration_ms: 34,
      status: 'OK',
      output_snap_id: 'snap_0019',
    },
  },
  {
    role: 'tool',
    turn_id: 't_01',
    gap_s: 1,
    blocks: [result('call_005', 'out/call_005.txt')],
    output_snap_id: 'snap_0019',
  },
  {
    role: 'assistant',
    turn_id: 't_01',
    gap_s: 34,
    blocks: [
      text(
        'Now the shared helper. It has to keep the existing header layout so replay of old segments still parses.',
      ),
      call('call_006', 'fs_tee', {
        path: p('internal/wal/record.go'),
        content: 'package wal\n\n// appendRecord …\n',
      }),
    ],
    tool: {
      name: 'fs_tee',
      args: { path: p('internal/wal/record.go') },
      duration_ms: 88,
      status: 'OK',
      output_snap_id: 'snap_0020',
      children: [
        { name: 'cas.put_blob', duration_ms: 31, kind: 'INTERNAL' },
        { name: 'tree.write', duration_ms: 12, kind: 'INTERNAL' },
      ],
    },
    output_snap_id: 'snap_0020',
  },
  {
    role: 'tool',
    turn_id: 't_01',
    gap_s: 0,
    blocks: [result('call_006', 'out/call_006.txt')],
    output_snap_id: 'snap_0020',
  },
  {
    role: 'assistant',
    turn_id: 't_01',
    gap_s: 47,
    blocks: [
      text(
        'Running the wal package under the probe harness. This is the step that has to prove the fix: kill between write and fsync, then reopen.',
      ),
      call('call_007', 'boxfile.run_probe', {
        task: 'test',
        target: 'internal/wal',
        argv: ['go', 'test', './internal/wal/...', '-run', 'TestCrashBarrier', '-count=1'],
      }),
    ],
    tool: {
      name: 'boxfile.run_probe',
      args: { task: 'test', target: 'internal/wal' },
      duration_ms: 41_820,
      status: 'OK',
      attributes: { exit_code: 0, stdout_bytes: 1482 },
      children: [
        { name: 'boxfile.prepare_slot', duration_ms: 260, kind: 'INTERNAL' },
        {
          name: 'boxfile.exec',
          duration_ms: 40_310,
          kind: 'CLIENT',
          attributes: { argv: 'go test' },
        },
        { name: 'boxfile.collect', duration_ms: 940, kind: 'INTERNAL' },
      ],
    },
  },
  {
    role: 'tool',
    turn_id: 't_01',
    gap_s: 0,
    blocks: [result('call_007', 'out/call_007.txt', true)],
  },
  {
    role: 'assistant',
    turn_id: 't_01',
    gap_s: 16,
    blocks: [
      text(
        'Green. One more pass to confirm the compressed path is covered too — the two paths now share the barrier, but nothing asserts it.',
      ),
      call('call_008', 'fs_cat', { path: p('internal/wal/record.go') }),
    ],
    tool: {
      name: 'fs_cat',
      args: { path: p('internal/wal/record.go') },
      duration_ms: 22,
      status: 'OK',
    },
  },
  {
    role: 'tool',
    turn_id: 't_01',
    gap_s: 0,
    blocks: [result('call_008', 'out/call_008.txt')],
  },
  {
    role: 'assistant',
    turn_id: 't_01',
    gap_s: 5,
    blocks: [
      text(
        'Four more reads of the same file in quick succession, checking the replay cursor handling.',
      ),
    ],
  },
  // Consecutive identical calls merge into one card with `×4` (§4.2).
  ...Array.from({ length: 4 }, (_, i) => ({
    role: 'assistant' as const,
    turn_id: 't_01',
    gap_s: i === 0 ? 2 : 0.4,
    blocks: [call(`call_009${i}`, 'fs_cat', { path: p('docs/design.md') })],
    tool: {
      name: 'fs_cat',
      args: { path: p('docs/design.md') },
      duration_ms: 14 + i * 3,
      status: 'OK' as const,
    },
  })),
  {
    role: 'tool',
    turn_id: 't_01',
    gap_s: 0,
    blocks: [0, 1, 2, 3].map((i) => result(`call_009${i}`, `out/call_009${i}.txt`)),
  },
  {
    role: 'assistant',
    turn_id: 't_01',
    gap_s: 52,
    blocks: [
      text(
        'Summary before compaction: the missing barrier was in `AppendCompressed`; both append paths now funnel through `appendRecord`, which fsyncs before `tail` advances. `TestCrashBarrier` reproduces the kill and passes. Open: the rollover path still syncs twice.',
      ),
    ],
  },
  {
    role: 'system_summary',
    turn_id: 't_01',
    gap_s: 3,
    blocks: [
      text(
        'Context compacted from seq 1–19. Durable-append fix landed on `harbor/main` (tx 26 → `snap_0031`). Files touched: `internal/wal/segment.go`, `internal/wal/record.go`, `internal/wal/segment_test.go`. Outstanding: double fsync on the rollover path; the ring still rejects overflow before WAL append, unchanged and correct.',
      ),
    ],
  },
  {
    role: 'user',
    turn_id: 't_02',
    gap_s: 38,
    blocks: [
      text(
        'Good. Now remove the double fsync on the rollover path — but only if the sealed file is still durable.',
      ),
    ],
  },
  {
    role: 'assistant',
    turn_id: 't_02',
    gap_s: 6,
    blocks: [
      text('Checking what `Rollover` actually guarantees before touching it.'),
      call('call_010', 'fs_cat', { path: p('internal/wal/segment.go') }),
    ],
    tool: {
      name: 'fs_cat',
      args: { path: p('internal/wal/segment.go') },
      duration_ms: 19,
      status: 'OK',
    },
  },
  {
    role: 'tool',
    turn_id: 't_02',
    gap_s: 0,
    blocks: [result('call_010', 'out/call_010.txt')],
  },
  {
    role: 'assistant',
    turn_id: 't_02',
    gap_s: 27,
    blocks: [
      text(
        'The explicit `Sync` in `Rollover` is load-bearing: it is the only barrier covering records appended before this call when the flush interval is non-zero. Removing it trades 0.4 ms for a real hole. Adding a comment and leaving the behaviour.',
      ),
    ],
  },
  {
    role: 'assistant',
    turn_id: 't_02',
    gap_s: 4,
    blocks: [
      call('call_011', 'fs_sed', {
        path: p('internal/wal/segment.go'),
        find: '\tif err := s.f.Sync(); err != nil {',
        replace:
          '\t// Load-bearing: covers records appended since the last flush interval\n\t// elapsed. Removing this reopens the durability hole.\n\tif err := s.f.Sync(); err != nil {',
      }),
    ],
    tool: {
      name: 'fs_sed',
      args: { path: p('internal/wal/segment.go') },
      duration_ms: 34,
      status: 'OK',
      output_snap_id: 'snap_0032',
    },
    output_snap_id: 'snap_0032',
  },
  {
    role: 'tool',
    turn_id: 't_02',
    gap_s: 1,
    blocks: [result('call_011', 'out/call_011.txt')],
    output_snap_id: 'snap_0032',
  },
  {
    role: 'assistant',
    turn_id: 't_02',
    gap_s: 18,
    blocks: [
      text(
        'Documented rather than removed. `harbor/main` is now at tx 28 with 14 changed paths this session. The honest version of the win is a group-commit barrier in `appendRecord`, which I have not attempted.',
      ),
    ],
  },
];
