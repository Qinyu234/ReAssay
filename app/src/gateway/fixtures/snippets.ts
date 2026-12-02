/**
 * Code snippets that later transactions introduce.
 *
 * Kept separate from `repo.ts` because these are *deltas to history*, not the
 * initial tree: each one belongs to exactly one `tx_log` row in `txMain.ts`.
 */

import { MAIN_GO } from './repo';
import { replace } from './ops';

/** `internal/queue/lease.go` — epoch fencing, added at tx 7. */
export const LEASE_GO = `package queue

import (
	"errors"
	"sync/atomic"
	"time"
)

var ErrStaleEpoch = errors.New("queue: stale lease epoch")

// Lease fences concurrent producers. A producer whose epoch is older than the
// current one has been superseded and must drop its work rather than retry.
type Lease struct {
	epoch    atomic.Uint64
	holder   string
	renewsAt time.Time
}

func NewLease(holder string) *Lease {
	l := &Lease{holder: holder}
	l.epoch.Store(1)
	return l
}

func (l *Lease) Epoch() uint64 { return l.epoch.Load() }

// Renew bumps the epoch and hands back the value the caller must present to
// Check on every subsequent write.
func (l *Lease) Renew(holder string) (uint64, error) {
	if holder != l.holder {
		return 0, ErrStaleEpoch
	}
	l.renewsAt = time.Now()
	return l.epoch.Add(1), nil
}

// Check reports whether an epoch may still write.
func (l *Lease) Check(epoch uint64) error {
	if epoch != l.epoch.Load() {
		return ErrStaleEpoch
	}
	return nil
}
`;

export const LEASE_TEST_GO = `package queue

import "testing"

func TestLeaseRenewInvalidatesOldEpoch(t *testing.T) {
	l := NewLease("slot-0")
	first := l.Epoch()
	if _, err := l.Renew("slot-0"); err != nil {
		t.Fatalf("renew: %v", err)
	}
	if err := l.Check(first); err != ErrStaleEpoch {
		t.Fatalf("old epoch check = %v, want ErrStaleEpoch", err)
	}
}

func TestLeaseRejectsForeignHolder(t *testing.T) {
	l := NewLease("slot-0")
	if _, err := l.Renew("slot-1"); err != ErrStaleEpoch {
		t.Fatalf("foreign renew = %v, want ErrStaleEpoch", err)
	}
}
`;

/** `Segment.Rollover` — appended at tx 11. */
export const ROLLOVER_BLOCK = `
// Rollover seals the current segment and opens the next one. The sealed file is
// renamed to segment-<n>.log.sealed so replay can skip it by name.
func (s *Segment) Rollover() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.f.Sync(); err != nil {
		return fmt.Errorf("wal: sync before rollover: %w", err)
	}
	sealed := fmt.Sprintf("%s/segment-%06d.log.sealed", s.dir, s.gen)
	if err := os.Rename(s.f.Name(), sealed); err != nil {
		return fmt.Errorf("wal: seal segment: %w", err)
	}
	if err := s.f.Close(); err != nil {
		return fmt.Errorf("wal: close sealed: %w", err)
	}
	s.gen++
	next, err := openSegment(s.dir, s.gen)
	if err != nil {
		return err
	}
	s.f = next
	s.size = 0
	return nil
}
`;

export const ROLLOVER_TEST = `
func TestRolloverSealsSegment(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()

	if err := s.Append(0, []byte("one")); err != nil {
		t.Fatalf("append: %v", err)
	}
	if err := s.Rollover(); err != nil {
		t.Fatalf("rollover: %v", err)
	}
	sealed := filepath.Join(dir, "segment-000001.log.sealed")
	if _, err := os.Stat(sealed); err != nil {
		t.Fatalf("sealed segment missing: %v", err)
	}
	if err := s.Append(1, []byte("two")); err != nil {
		t.Fatalf("append after rollover: %v", err)
	}
}
`;

/** `Ring.Drain` — appended at tx 15. */
export const DRAIN_BLOCK = `
// Drain empties the ring and returns every entry in sequence order. It is only
// safe while the lease holder is being shut down.
func (r *Ring) Drain() []Entry {
	r.mu.Lock()
	defer r.mu.Unlock()

	out := make([]Entry, 0, r.tail-r.head)
	for r.head != r.tail {
		out = append(out, r.slots[r.head%uint64(len(r.slots))])
		r.head++
	}
	return out
}
`;

export const DRAIN_TEST = `
func TestRingDrain(t *testing.T) {
	r := NewRing(4)
	for _, v := range []string{"a", "b", "c"} {
		if _, err := r.Push([]byte(v)); err != nil {
			t.Fatalf("push %q: %v", v, err)
		}
	}
	got := r.Drain()
	if len(got) != 3 {
		t.Fatalf("drained %d entries, want 3", len(got))
	}
	if r.Len() != 0 {
		t.Fatalf("len after drain = %d, want 0", r.Len())
	}
}
`;

/** `cmd/harbor/main.go` after the context-driven shutdown change (tx 6). */
export const MAIN_GO_V2 = withTimeImport(
  withContextImport(
    replace(
      `	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sig
		_ = srv.Close()
	}()`,
      `	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			log.Printf("harbor: shutdown: %v", err)
		}
	}()`,
    )(MAIN_GO),
  ),
);

function withContextImport(source: string): string {
  return replace(
    `import (
	"flag"`,
    `import (
	"context"
	"flag"`,
  )(source);
}

function withTimeImport(source: string): string {
  return replace(
    `	"syscall"

	"github.com/reassay/harbor/internal/httpapi"`,
    `	"syscall"
	"time"

	"github.com/reassay/harbor/internal/httpapi"`,
  )(source);
}

/** SPSC experiment, first revision (fork lane tx 1). */
export const SPSC_V1 = `package queue

import (
	"sync/atomic"
	"unsafe"
)

// SPSCRing is a single-producer/single-consumer ring: one atomic index per side,
// no mutex. It is only correct when the producer and consumer are different
// goroutines and nobody else touches the slots.
type SPSCRing struct {
	slots []unsafe.Pointer
	mask  uint64
	head  atomic.Uint64
	tail  atomic.Uint64
}

func NewSPSCRing(capacityPow2 int) *SPSCRing {
	n := uint64(capacityPow2)
	return &SPSCRing{slots: make([]unsafe.Pointer, n), mask: n - 1}
}

func (r *SPSCRing) TryPush(v any) bool {
	tail := r.tail.Load()
	if tail-r.head.Load() >= uint64(len(r.slots)) {
		return false
	}
	atomic.StorePointer(&r.slots[tail&r.mask], unsafe.Pointer(&v))
	r.tail.Store(tail + 1)
	return true
}
`;

/** SPSC experiment after the lifetime hazard is fixed (fork lane tx 2). */
export const SPSC_V2 = `package queue

import "sync/atomic"

// SPSCRing is a single-producer/single-consumer ring: one atomic index per side,
// no mutex. It is only correct when the producer and consumer are different
// goroutines and nobody else touches the slots.
//
// NOTE(experiment): storing an interface value through unsafe.Pointer requires
// the pointee to outlive the slot. That is not true for the stack-allocated
// values this branch started with, so each slot now holds a *boxed* value.
type boxed struct{ v any }

type SPSCRing struct {
	slots []atomic.Pointer[boxed]
	head  atomic.Uint64
	tail  atomic.Uint64
}

func NewSPSCRing(capacity int) *SPSCRing {
	return &SPSCRing{slots: make([]atomic.Pointer[boxed], capacity)}
}

func (r *SPSCRing) TryPush(v any) bool {
	tail := r.tail.Load()
	if tail-r.head.Load() >= uint64(len(r.slots)) {
		return false
	}
	r.slots[tail%uint64(len(r.slots))].Store(&boxed{v: v})
	r.tail.Store(tail + 1)
	return true
}

func (r *SPSCRing) TryPop() (any, bool) {
	head := r.head.Load()
	if head == r.tail.Load() {
		return nil, false
	}
	b := r.slots[head%uint64(len(r.slots))].Load()
	r.head.Store(head + 1)
	return b.v, true
}
`;
