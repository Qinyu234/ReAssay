/**
 * Repository fixture content: a realistic Go service ("harbor").
 *
 * The mock replays `tx_log.forward_ops_json` steps over these seeds, so the
 * fixtures are inputs to history, not pre-baked snapshots — which is what keeps
 * `eh.diff`, `fs_cat@snap` and the tree in agreement by construction.
 *
 * Split by concept: this file holds the *initial* tree only. Later edits live in
 * `txMain.ts` / `txProbe.ts` / `txFork.ts`.
 */

export interface FileSeed {
  path: string;
  content: string;
  exec?: boolean;
}

/** Two mounts: the repo itself, and a nested third-party tree. */
export const MOUNT_FS1 = 'harbor/fs_1';
export const MOUNT_FS2 = 'harbor/fs_1/third_party/probe-kit';

/** Copy-mount prefix, from the fork lane's `workspace_copy_mounts` row. */
export const MOUNT_FORK = 'harbor/fs_1/@fork-3f9c';
export const AGENTS_MD = `# AGENTS.md — harbor

Reassay project instructions. Read before editing.

## Scope
- Service: \`harbor\`, a single-writer append-only queue with a WAL tail.
- All edits land through \`fs_sed\` / \`fs_tee\`; no direct host writes.
- Tests must run under \`boxfile.run_probe\` with \`exec_offline\`.

## Invariants
1. \`Segment.Append\` never advances \`tail\` before the fsync barrier returns.
2. The ring buffer's producer index is fenced by \`lease_epoch\`; a stale epoch
   must be rejected, never repaired.
3. \`/compact\` may rewrite context, never \`tx_log\`.

## House style
- Errors are values; wrap with \`fmt.Errorf("queue: %w", err)\`.
- No panics outside \`cmd/\` startup.
- Benchmarks live next to the code as \`*_bench_test.go\`.
`;

export const README_MD = `# harbor

A single-writer append-only queue with a crash-safe WAL tail.

\`\`\`
harbor serve --root ./data --listen 127.0.0.1:7781
\`\`\`

## Layout

| Path | Purpose |
| --- | --- |
| \`cmd/harbor\` | process entry point, flag parsing, signal handling |
| \`internal/queue\` | ring buffer, leases, epoch fencing |
| \`internal/wal\` | segmented log, fsync barriers, replay |
| \`internal/httpapi\` | loopback JSON API used by the workbench |
`;

export const GO_MOD = `module github.com/reassay/harbor

go 1.26

require (
	github.com/klauspost/compress v1.17.9
	golang.org/x/sys v0.28.0
)
`;

export const MAIN_GO = `package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/reassay/harbor/internal/httpapi"
	"github.com/reassay/harbor/internal/queue"
	"github.com/reassay/harbor/internal/wal"
)

func main() {
	root := flag.String("root", "./data", "data directory")
	addr := flag.String("listen", "127.0.0.1:7781", "loopback listen address")
	flag.Parse()

	seg, err := wal.Open(*root + "/wal")
	if err != nil {
		log.Fatalf("harbor: open wal: %v", err)
	}
	defer seg.Close()

	ring := queue.NewRing(1024, queue.WithSegment(seg))
	srv := &http.Server{Handler: httpapi.New(ring), ReadHeaderTimeout: 5 * time.Second}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("harbor: listen: %v", err)
	}
	log.Printf("harbor: listening on %s", ln.Addr())

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		_ = srv.Close()
	}()
	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		log.Fatalf("harbor: serve: %v", err)
	}
}
`;

export const RING_GO = `package queue

import (
	"errors"
	"sync"

	"github.com/reassay/harbor/internal/wal"
)

var ErrFull = errors.New("queue: ring is full")

// Ring is a single-writer ring buffer whose entries are durable in seg.
type Ring struct {
	mu    sync.Mutex
	slots []Entry
	head  uint64
	tail  uint64
	seg   *wal.Segment
}

// Entry is one durable queue item.
type Entry struct {
	Seq     uint64
	Payload []byte
}

func NewRing(capacity int, opts ...Option) *Ring {
	r := &Ring{slots: make([]Entry, capacity)}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// Push appends payload and returns the assigned sequence.
func (r *Ring) Push(payload []byte) (uint64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.tail-r.head >= uint64(len(r.slots)) {
		return 0, ErrFull
	}
	seq := r.tail
	if err := r.seg.Append(seq, payload); err != nil {
		return 0, err
	}
	r.slots[seq%uint64(len(r.slots))] = Entry{Seq: seq, Payload: payload}
	r.tail++
	return seq, nil
}

// Pop removes and returns the oldest entry.
func (r *Ring) Pop() (Entry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.head == r.tail {
		return Entry{}, false
	}
	e := r.slots[r.head%uint64(len(r.slots))]
	r.slots[r.head%uint64(len(r.slots))] = Entry{}
	r.head++
	return e, true
}

func (r *Ring) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return int(r.tail - r.head)
}
`;

export const RING_TEST_GO = `package queue

import "testing"

func TestRingPushPop(t *testing.T) {
	r := NewRing(4)
	seq, err := r.Push([]byte("a"))
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	if seq != 0 {
		t.Fatalf("seq = %d, want 0", seq)
	}
	e, ok := r.Pop()
	if !ok || string(e.Payload) != "a" {
		t.Fatalf("pop = %+v, %v", e, ok)
	}
}

func TestRingFull(t *testing.T) {
	r := NewRing(1)
	if _, err := r.Push([]byte("a")); err != nil {
		t.Fatalf("push: %v", err)
	}
	if _, err := r.Push([]byte("b")); err != ErrFull {
		t.Fatalf("err = %v, want ErrFull", err)
	}
}
`;

export const SEGMENT_GO = `package wal

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Segment is an append-only log segment. One writer, many readers.
type Segment struct {
	mu   sync.Mutex
	dir  string
	f    *os.File
	size int64
	tail uint64
}

func Open(dir string) (*Segment, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("wal: mkdir: %w", err)
	}
	path := filepath.Join(dir, "segment-000001.log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("wal: open: %w", err)
	}
	st, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("wal: stat: %w", err)
	}
	return &Segment{dir: dir, f: f, size: st.Size()}, nil
}

// Append writes a length-prefixed record and advances the durable tail.
func (s *Segment) Append(seq uint64, payload []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var hdr [12]byte
	binary.LittleEndian.PutUint64(hdr[0:8], seq)
	binary.LittleEndian.PutUint32(hdr[8:12], uint32(len(payload)))
	if _, err := s.f.Write(hdr[:]); err != nil {
		return fmt.Errorf("wal: write header: %w", err)
	}
	if _, err := s.f.Write(payload); err != nil {
		return fmt.Errorf("wal: write payload: %w", err)
	}
	if err := s.f.Sync(); err != nil {
		return fmt.Errorf("wal: sync: %w", err)
	}
	s.size += int64(len(hdr) + len(payload))
	s.tail = seq + 1
	return nil
}

func (s *Segment) Tail() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tail
}

func (s *Segment) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.f.Close()
}
`;

export const SEGMENT_TEST_GO = `package wal

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAppendAdvancesTail(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()

	if err := s.Append(0, []byte("hello")); err != nil {
		t.Fatalf("append: %v", err)
	}
	if got := s.Tail(); got != 1 {
		t.Fatalf("tail = %d, want 1", got)
	}
	st, err := os.Stat(filepath.Join(dir, "segment-000001.log"))
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if st.Size() != 17 {
		t.Fatalf("size = %d, want 17", st.Size())
	}
}
`;

export const ROUTER_GO = `package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/reassay/harbor/internal/queue"
)

func New(r *queue.Ring) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "depth": r.Len()})
	})
	mux.HandleFunc("POST /v1/push", func(w http.ResponseWriter, req *http.Request) {
		var body struct {
			Payload []byte \`json:"payload"\`
		}
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
			return
		}
		seq, err := r.Push(body.Payload)
		if err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{"seq": seq})
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
`;

export const DESIGN_MD = `# harbor design notes

## Goal

A single-writer append-only queue that survives \`kill -9\` between any two
instructions it acknowledges.

## Shape

\`\`\`text
Push(payload) ──▶ wal.Append(seq, payload) ──▶ fsync ──▶ tail = seq + 1
                                                          │
Pop() ◀── slots[head % cap] ◀─────────────────────────────┘
\`\`\`

## Open questions

1. Segment rollover — when do we seal \`segment-N.log\` and start N+1?
2. Is \`tail\` allowed to advance before \`Sync\` returns? (No. See AGENTS.md.)
3. Ring capacity is fixed at construction; do we need a grow path for
   replay-after-compaction?
`;

/** The repo's first commit: the whole skeleton. */
export const INITIAL_FS1: FileSeed[] = [
  { path: 'AGENTS.md', content: AGENTS_MD },
  { path: 'README.md', content: README_MD },
  { path: 'go.mod', content: GO_MOD },
  { path: 'cmd/harbor/main.go', content: MAIN_GO },
  { path: 'internal/queue/ring.go', content: RING_GO },
  { path: 'internal/queue/ring_test.go', content: RING_TEST_GO },
  { path: 'internal/wal/segment.go', content: SEGMENT_GO },
  { path: 'internal/wal/segment_test.go', content: SEGMENT_TEST_GO },
  { path: 'internal/httpapi/router.go', content: ROUTER_GO },
  { path: 'docs/design.md', content: DESIGN_MD },
];

/** A second, nested mount: the probe harness. */
export const FS2_FILES: FileSeed[] = [
  {
    path: 'README.md',
    content: `# probe-kit

Minimal probe harness copied into \`harbor\` workspaces so \`boxfile.run_probe\`
can exercise a real binary without pulling the whole toolchain.

\`\`\`
go test ./... -run TestProbe -count=1
\`\`\`
`,
  },
  {
    path: 'probe/main.go',
    content: `package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: probe <path>")
		os.Exit(2)
	}
	fmt.Printf("probe: ok %s\n", os.Args[1])
}
`,
  },
  {
    path: 'probe/main_test.go',
    content: `package main

import "testing"

func TestUsage(t *testing.T) {
	t.Parallel()
	if 1+1 != 2 {
		t.Fatal("arithmetic is broken")
	}
}
`,
  },
];
