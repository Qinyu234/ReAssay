/**
 * The main lane's forward-op transcript: 26 transactions from scaffold to
 * overflow-ordering.
 *
 * Each entry is one `tx_log` row to be: the ops are the *compiled forward
 * steps* that `eh.commit_batch` would have applied, and edits are expressed as
 * `(prev) => next` so transaction N+1 sees transaction N's bytes.
 */

import { BRANCH_MAIN } from './ids';
import { MOUNT_FS1, MOUNT_FS2, FS2_FILES, INITIAL_FS1, type FileSeed } from './repo';
import type { TreeOp } from './tree';
import { append, replace } from './ops';
import {
  LEASE_GO,
  LEASE_TEST_GO,
  ROLLOVER_BLOCK,
  ROLLOVER_TEST,
  DRAIN_BLOCK,
  DRAIN_TEST,
  MAIN_GO_V2,
} from './snippets';
import type { TxFixture } from './types';

const p = (rel: string) => `${MOUNT_FS1}/${rel}`;

export const MAIN_TXS: TxFixture[] = [
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_01/agent',
    gap_s: 0,
    session_id: 's_01',
    invocation_ids: ['inv_0001', 'inv_0002', 'inv_0003'],
    summary: 'scaffold harbor service skeleton',
    ops: [
      ...INITIAL_FS1.map((f: FileSeed) => ({
        kind: 'write' as const,
        path: p(f.path),
        content: f.content,
        exec: f.exec,
      })),
      ...FS2_FILES.map((f: FileSeed) => ({
        kind: 'write' as const,
        path: `${MOUNT_FS2}/${f.path}`,
        content: f.content,
        exec: f.exec,
      })),
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_01/agent',
    gap_s: 74,
    session_id: 's_01',
    invocation_ids: ['inv_0004'],
    summary: 'design: record segment rollover open question',
    ops: [
      {
        kind: 'write',
        path: p('docs/design.md'),
        content:
          append(`4. Does the reader need a stable \`(gen, offset)\` pair, or is \`seq\` enough
   once rollover exists?`),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_01/agent',
    gap_s: 51,
    session_id: 's_01',
    invocation_ids: ['inv_0005'],
    summary: 'wal: expose durable Tail() for health reporting',
    ops: [
      {
        kind: 'write',
        path: p('internal/wal/segment.go'),
        content: replace(
          `func (s *Segment) Close() error {`,
          `// Tail is the next sequence number the segment will accept.
func (s *Segment) Tail() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tail
}

func (s *Segment) Close() error {`,
        ),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_01/agent',
    gap_s: 38,
    session_id: 's_01',
    invocation_ids: ['inv_0006'],
    summary: 'wal: assert record framing size in test',
    ops: [
      {
        kind: 'write',
        path: p('internal/wal/segment_test.go'),
        content: replace(
          `	st, err := os.Stat(filepath.Join(dir, "segment-000001.log"))`,
          `	if got := s.Tail(); got != 1 {
		t.Fatalf("tail = %d, want 1", got)
	}
	st, err := os.Stat(filepath.Join(dir, "segment-000001.log"))`,
        ),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_01/agent',
    gap_s: 26,
    session_id: 's_01',
    invocation_ids: ['inv_0007'],
    summary: 'queue: add Capacity() for health reporting',
    ops: [
      {
        kind: 'write',
        path: p('internal/queue/ring.go'),
        content: replace(
          `func (r *Ring) Len() int {`,
          `// Capacity is the fixed slot count chosen at construction.
func (r *Ring) Capacity() int { return len(r.slots) }

func (r *Ring) Len() int {`,
        ),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_01/agent',
    gap_s: 96,
    session_id: 's_01',
    invocation_ids: ['inv_0008'],
    summary: 'cmd: context-driven shutdown with 5s drain',
    ops: [{ kind: 'write', path: p('cmd/harbor/main.go'), content: MAIN_GO_V2 }],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_01/agent',
    gap_s: 143,
    session_id: 's_01',
    invocation_ids: ['inv_0009'],
    summary: 'queue: add epoch-fenced Lease',
    ops: [{ kind: 'write', path: p('internal/queue/lease.go'), content: LEASE_GO }],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_01/agent',
    gap_s: 47,
    session_id: 's_01',
    invocation_ids: ['inv_0010'],
    summary: 'queue: lease fencing tests',
    ops: [{ kind: 'write', path: p('internal/queue/lease_test.go'), content: LEASE_TEST_GO }],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_01/agent',
    gap_s: 22,
    session_id: 's_01',
    invocation_ids: ['inv_0011'],
    summary: 'httpapi: report ring capacity in /v1/health',
    ops: [
      {
        kind: 'write',
        path: p('internal/httpapi/router.go'),
        content: replace(
          `writeJSON(w, http.StatusOK, map[string]any{"ok": true, "depth": r.Len()})`,
          `writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"depth":    r.Len(),
			"capacity": r.Capacity(),
		})`,
        ),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_01/agent',
    gap_s: 61,
    session_id: 's_01',
    invocation_ids: ['inv_0012'],
    summary: 'README: add layout table',
    ops: [
      {
        kind: 'write',
        path: p('README.md'),
        content: append(`## Layout

| Path | Purpose |
| --- | --- |
| \`cmd/harbor\` | process entry point, flag parsing, signal handling |
| \`internal/queue\` | ring buffer, leases, epoch fencing |
| \`internal/wal\` | segmented log, fsync barriers, replay |
| \`internal/httpapi\` | loopback JSON API used by the workbench |
`),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_02/agent',
    gap_s: 188,
    session_id: 's_02',
    invocation_ids: ['inv_0013'],
    summary: 'wal: seal segments on rollover',
    ops: [
      {
        kind: 'write',
        path: p('internal/wal/segment.go'),
        content: (prev: string) =>
          append(ROLLOVER_BLOCK)(
            replace(
              `type Segment struct {
	mu   sync.Mutex
	dir  string
	f    *os.File
	size int64
	tail uint64
}`,
              `type Segment struct {
	mu   sync.Mutex
	dir  string
	gen  int
	f    *os.File
	size int64
	tail uint64
}`,
            )(prev),
          ),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_02/agent',
    gap_s: 84,
    session_id: 's_02',
    invocation_ids: ['inv_0014'],
    summary: 'wal: rollover test',
    ops: [
      { kind: 'write', path: p('internal/wal/segment_test.go'), content: append(ROLLOVER_TEST) },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_02/agent',
    gap_s: 44,
    session_id: 's_02',
    invocation_ids: ['inv_0015'],
    summary: 'design: rollover lifecycle notes',
    ops: [
      {
        kind: 'write',
        path: p('docs/design.md'),
        content: append(`## Rollover

A sealed segment is renamed to \`segment-NNNNNN.log.sealed\` before the next
generation opens. Replay skips \`.sealed\` files by name, so a crash between the
rename and the open leaves the log readable, never ambiguous.
`),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_02/agent',
    gap_s: 219,
    session_id: 's_02',
    is_reversible: 0,
    invocation_ids: ['inv_0016'],
    summary: 'git push origin main — external side effect',
    descriptor_json: JSON.stringify({
      kind: 'external_effect',
      op: 'git.push',
      remote: 'origin',
      refspec: 'refs/heads/main',
      commit: '9c1f7ab',
      note: 'pushed to the shared remote; local snapshot intentionally unchanged',
    }),
    ops: [],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_02/agent',
    gap_s: 57,
    session_id: 's_02',
    invocation_ids: ['inv_0017'],
    summary: 'queue: add Drain() for graceful shutdown',
    ops: [{ kind: 'write', path: p('internal/queue/ring.go'), content: append(DRAIN_BLOCK) }],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_02/agent',
    gap_s: 33,
    session_id: 's_02',
    invocation_ids: ['inv_0018'],
    summary: 'queue: drain test',
    ops: [{ kind: 'write', path: p('internal/queue/ring_test.go'), content: append(DRAIN_TEST) }],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_02/agent',
    gap_s: 71,
    session_id: 's_02',
    invocation_ids: ['inv_0019'],
    summary: 'cmd: --flush-interval flag',
    ops: [
      {
        kind: 'write',
        path: p('cmd/harbor/main.go'),
        content: replace(
          `	addr := flag.String("listen", "127.0.0.1:7781", "loopback listen address")`,
          `	addr := flag.String("listen", "127.0.0.1:7781", "loopback listen address")
	flush := flag.Duration("flush-interval", time.Second, "max time to coalesce appends before fsync")`,
        ),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_02/agent',
    gap_s: 40,
    session_id: 's_02',
    invocation_ids: ['inv_0020'],
    summary: 'wal: flush interval plumbing',
    ops: [
      {
        kind: 'write',
        path: p('internal/wal/segment.go'),
        content: append(`
// WithFlushInterval sets the coalescing window used by AppendGroup. Zero means
// fsync every append, which is the safe default.
func WithFlushInterval(d time.Duration) Option {
	return func(s *Segment) { s.flushInterval = d }
}
`),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_02/agent',
    gap_s: 118,
    session_id: 's_02',
    invocation_ids: ['inv_0021'],
    summary: 'httpapi: /v1/metrics endpoint',
    ops: [
      {
        kind: 'write',
        path: p('internal/httpapi/router.go'),
        content: replace(
          `	return mux
}`,
          `	mux.HandleFunc("GET /v1/metrics", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"depth":    r.Len(),
			"capacity": r.Capacity(),
			"tail":     r.Tail(),
		})
	})
	return mux
}`,
        ),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_02/agent',
    gap_s: 62,
    session_id: 's_02',
    invocation_ids: ['inv_0022'],
    summary: 'design: metrics surface',
    ops: [
      {
        kind: 'write',
        path: p('docs/design.md'),
        content: append(`## Metrics

\`GET /v1/metrics\` returns \`depth\`, \`capacity\` and \`tail\`. Depth is read under
the ring mutex; tail comes from the WAL. The two can disagree for one flush
interval and that disagreement is the point — it is the durability lag.
`),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_02/agent',
    gap_s: 240,
    session_id: 's_02',
    is_reversible: 0,
    invocation_ids: ['inv_0023'],
    summary: 'purge tmp/bench — irreversible',
    descriptor_json: JSON.stringify({
      kind: 'irreversible_fs',
      op: 'fs_rm_r',
      path: 'harbor/fs_1/tmp/bench',
      note: 'freed 1.4 GiB of probe artefacts; contents are not recoverable',
    }),
    ops: [],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_02/agent',
    gap_s: 66,
    session_id: 's_02',
    invocation_ids: ['inv_0024'],
    summary: 'AGENTS: invariant 4 — every write takes a lease epoch',
    ops: [
      {
        kind: 'write',
        path: p('AGENTS.md'),
        content: append(`4. Every write path takes a lease epoch; a write with no epoch is a bug,
   even when it would succeed.
`),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_03/agent',
    gap_s: 320,
    session_id: 's_03',
    invocation_ids: ['inv_0025'],
    summary: 'queue: reject overflow before WAL append',
    ops: [
      {
        kind: 'write',
        path: p('internal/queue/ring.go'),
        content: replace(
          `	if r.tail-r.head >= uint64(len(r.slots)) {
		return 0, ErrFull
	}`,
          `	// Reject before touching the WAL: a durable record the ring cannot hold
	// would desynchronise depth from the log on the next restart.
	if r.tail-r.head >= uint64(len(r.slots)) {
		return 0, ErrFull
	}`,
        ),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_03/agent',
    gap_s: 29,
    session_id: 's_03',
    invocation_ids: ['inv_0026', 'inv_0027'],
    summary: 'queue: overflow test + design note',
    ops: [
      {
        kind: 'write',
        path: p('internal/queue/ring_test.go'),
        content: append(`
func TestOverflowDoesNotAppend(t *testing.T) {
	r := NewRing(1)
	if _, err := r.Push([]byte("a")); err != nil {
		t.Fatalf("push: %v", err)
	}
	if _, err := r.Push([]byte("b")); err != ErrFull {
		t.Fatalf("err = %v, want ErrFull", err)
	}
	if got := r.Tail(); got != 1 {
		t.Fatalf("tail = %d, want 1 (a rejected push must not reach the WAL)", got)
	}
}
`),
      },
      {
        kind: 'write',
        path: p('docs/design.md'),
        content: append(`## Overflow ordering

Overflow is detected against ring occupancy *before* the WAL append. The reverse
order would leave a durable record with no slot, so a restart would replay an
entry the ring can never surface.
`),
      },
    ],
  },
  {
    branch_id: BRANCH_MAIN,
    writer_principal: 'session:s_03/agent',
    gap_s: 155,
    session_id: 's_03',
    invocation_ids: ['inv_0028'],
    summary: 'README: quickstart + build note',
    ops: [
      {
        kind: 'write',
        path: p('README.md'),
        content: append(`## Build

\`\`\`
go build ./...
go test ./... -count=1
\`\`\`
`),
      },
    ],
  },
];

export type { TreeOp };
