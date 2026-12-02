/**
 * The probe lane: eight experiments forked from the main lane.
 *
 * Forked after the tx-18 snapshot. It writes to the *same* mount paths as main
 * (that is what a branch is: a divergent head over one mount), which is why the
 * fixture world applies it to its own base snapshot rather than a copy prefix.
 */

import { BRANCH_PROBE } from './ids';
import { MOUNT_FS1 } from './repo';
import { append, replace } from './ops';
import type { TxFixture } from './types';

const p = (rel: string) => `${MOUNT_FS1}/${rel}`;

export const PROBE_TXS: TxFixture[] = [
  {
    branch_id: BRANCH_PROBE,
    writer_principal: 'session:s_02/agent',
    gap_s: 95,
    session_id: 's_02',
    invocation_ids: ['inv_0101'],
    summary: 'probe: mmap segment writes',
    ops: [
      {
        kind: 'write',
        path: p('internal/wal/segment.go'),
        content: append(`
// mmapSegment is an experiment: map the segment file once and write through the
// mapping. Kept behind a build tag until the fsync story is settled.
//
//go:build linux
func mmapSegment(f *os.File) ([]byte, error) {
	return syscall.Mmap(int(f.Fd()), 0, 1<<20, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
}
`),
      },
    ],
  },
  {
    branch_id: BRANCH_PROBE,
    writer_principal: 'session:s_02/agent',
    gap_s: 63,
    session_id: 's_02',
    invocation_ids: ['inv_0102'],
    summary: 'probe: batched append of 1k records',
    ops: [
      {
        kind: 'write',
        path: p('internal/queue/ring.go'),
        content: append(`
// PushBatch appends payloads under one fsync. Returns the first sequence.
func (r *Ring) PushBatch(payloads [][]byte) (uint64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.tail-r.head+uint64(len(payloads)) > uint64(len(r.slots)) {
		return 0, ErrFull
	}
	first := r.tail
	for i, payload := range payloads {
		seq := first + uint64(i)
		if err := r.seg.Append(seq, payload); err != nil {
			return 0, err
		}
		r.slots[seq%uint64(len(r.slots))] = Entry{Seq: seq, Payload: payload}
	}
	r.tail += uint64(len(payloads))
	return first, nil
}
`),
      },
    ],
  },
  {
    branch_id: BRANCH_PROBE,
    writer_principal: 'session:s_02/agent',
    gap_s: 88,
    session_id: 's_02',
    invocation_ids: ['inv_0103'],
    summary: 'probe: batch append benchmark',
    ops: [
      {
        kind: 'write',
        path: p('internal/queue/ring_bench_test.go'),
        content: `package queue

import "testing"

func BenchmarkPushBatch1k(b *testing.B) {
	payloads := make([][]byte, 1000)
	for i := range payloads {
		payloads[i] = []byte("benchmark-payload-0123456789")
	}
	r := NewRing(2048)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := r.PushBatch(payloads); err != nil {
			b.Fatalf("push batch: %v", err)
		}
		r.Drain()
	}
}
`,
      },
    ],
  },
  {
    branch_id: BRANCH_PROBE,
    writer_principal: 'session:s_02/agent',
    gap_s: 210,
    session_id: 's_02',
    is_reversible: 0,
    invocation_ids: ['inv_0104'],
    summary: 'pkg_registry: fetch compress v1.17.10 (net widening)',
    descriptor_json: JSON.stringify({
      kind: 'egress_widening',
      op: 'pkg_registry',
      host: 'proxy.golang.org',
      data_tier: 'public_only',
      note: 'module proxy reached; irreversible because bytes crossed the private boundary',
    }),
    ops: [],
  },
  {
    branch_id: BRANCH_PROBE,
    writer_principal: 'session:s_02/agent',
    gap_s: 77,
    session_id: 's_02',
    invocation_ids: ['inv_0105'],
    summary: 'probe: compress batch payloads before WAL',
    ops: [
      {
        kind: 'write',
        path: p('internal/wal/segment.go'),
        content: append(`
// AppendCompressed stores the payload zstd-compressed and flags the record so
// replay knows to inflate. The flag lives in the record header, not the payload.
func (s *Segment) AppendCompressed(seq uint64, payload []byte) error {
	enc, err := zstd.NewWriter(nil)
	if err != nil {
		return fmt.Errorf("wal: zstd: %w", err)
	}
	defer enc.Close()
	return s.appendRecord(seq, enc.EncodeAll(payload, nil), flagCompressed)
}
`),
      },
    ],
  },
  {
    branch_id: BRANCH_PROBE,
    writer_principal: 'session:s_02/agent',
    gap_s: 51,
    session_id: 's_02',
    invocation_ids: ['inv_0106'],
    summary: 'design: probe results table',
    ops: [
      {
        kind: 'write',
        path: p('docs/design.md'),
        content: append(`## Probe results (branch \`probe\`)

| variant | 1k records | p99 |
| --- | --- | --- |
| one fsync per record | 41.2 ms | 51 ms |
| batched fsync (this branch) | 2.7 ms | 4 ms |
| zstd + batched | 3.1 ms | 5 ms |

Batching wins. Compression costs ~15% at this payload size and is not worth it
until records grow past 4 KiB.
`),
      },
    ],
  },
  {
    branch_id: BRANCH_PROBE,
    writer_principal: 'session:s_02/agent',
    gap_s: 133,
    session_id: 's_02',
    invocation_ids: ['inv_0107'],
    summary: 'httpapi: expose batch endpoint',
    ops: [
      {
        kind: 'write',
        path: p('internal/httpapi/router.go'),
        content: replace(
          `	return mux
}`,
          `	mux.HandleFunc("POST /v1/push_batch", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			Payloads [][]byte \`json:"payloads"\`
		}
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
			return
		}
		first, err := r.PushBatch(body.Payloads)
		if err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{"first_seq": first})
	})
	return mux
}`,
        ),
      },
    ],
  },
  {
    branch_id: BRANCH_PROBE,
    writer_principal: 'session:s_02/agent',
    gap_s: 62,
    session_id: 's_02',
    invocation_ids: ['inv_0108'],
    summary: 'cmd: --batch flag wiring',
    ops: [
      {
        kind: 'write',
        path: p('cmd/harbor/main.go'),
        content: replace(
          `	addr := flag.String("listen", "127.0.0.1:7781", "loopback listen address")`,
          `	addr := flag.String("listen", "127.0.0.1:7781", "loopback listen address")
	batch := flag.Bool("batch", false, "coalesce appends into one fsync (experimental)")`,
        ),
      },
    ],
  },
];
