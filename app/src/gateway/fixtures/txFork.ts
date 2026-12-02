/**
 * The copy-mount lane (`eh.fork` output), five transactions.
 *
 * This lane writes under a *different mount path* — `<parent>/@fork-3f9c` —
 * because `eh.fork` materialises a Run-Plane copy rather than mutating the Admin
 * mount. That difference is exactly what the Workspace copy-mount badge shows.
 */

import { BRANCH_FORK, MOUNT_FORK } from './ids';
import { append } from './ops';
import { SPSC_V1, SPSC_V2 } from './snippets';
import type { TxFixture } from './types';

const pf = (rel: string) => `${MOUNT_FORK}/${rel}`;

export const FORK_TXS: TxFixture[] = [
  {
    branch_id: BRANCH_FORK,
    writer_principal: 'session:s_04/agent',
    gap_s: 12,
    session_id: 's_04',
    invocation_ids: ['inv_0201'],
    summary: 'fork: try a lock-free SPSC ring',
    ops: [{ kind: 'write', path: pf('internal/queue/spsc.go'), content: SPSC_V1 }],
  },
  {
    branch_id: BRANCH_FORK,
    writer_principal: 'session:s_04/agent',
    gap_s: 96,
    session_id: 's_04',
    invocation_ids: ['inv_0202'],
    summary: 'fork: fix the unsafe.Pointer lifetime hazard',
    ops: [{ kind: 'write', path: pf('internal/queue/spsc.go'), content: SPSC_V2 }],
  },
  {
    branch_id: BRANCH_FORK,
    writer_principal: 'session:s_04/agent',
    gap_s: 140,
    session_id: 's_04',
    invocation_ids: ['inv_0203'],
    summary: 'fork: spsc benchmark vs mutex ring',
    ops: [
      {
        kind: 'write',
        path: pf('internal/queue/spsc_bench_test.go'),
        content: `package queue

import "testing"

func BenchmarkSPSCPushPop(b *testing.B) {
	r := NewSPSCRing(1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !r.TryPush(i) {
			b.Fatalf("full at %d", i)
		}
		if _, ok := r.TryPop(); !ok {
			b.Fatalf("empty at %d", i)
		}
	}
}
`,
      },
    ],
  },
  {
    branch_id: BRANCH_FORK,
    writer_principal: 'session:s_04/agent',
    gap_s: 88,
    session_id: 's_04',
    invocation_ids: ['inv_0204'],
    summary: 'fork: AGENTS note — experiment lane only',
    ops: [
      {
        kind: 'write',
        path: pf('AGENTS.md'),
        content: append(`## Fork note

This copy mount is an experiment (\`@fork-3f9c\`). Do not promote it back to the
parent lane without re-running the probe suite there first: the SPSC ring trades
safety for throughput and the benchmark table needs updating.
`),
      },
    ],
  },
  {
    branch_id: BRANCH_FORK,
    writer_principal: 'session:s_04/agent',
    gap_s: 260,
    session_id: 's_04',
    invocation_ids: ['inv_0205'],
    summary: 'fork: drop spsc.go after benchmark (reverted to mutex ring)',
    ops: [{ kind: 'rm', path: pf('internal/queue/spsc.go') }],
  },
];
