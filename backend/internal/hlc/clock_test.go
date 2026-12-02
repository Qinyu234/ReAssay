package hlc

import (
	"math"
	"sync"
	"testing"
)

// ---------------------------------------------------------------------------
// Shared helpers for the hlc tests
// ---------------------------------------------------------------------------

// ts is shorthand for building a Timestamp in table tests.
func ts(wall int64, ctr uint32) Timestamp { return Timestamp{WallMs: wall, Counter: ctr} }

// mustOpen opens a clock against a store and fails the test on error.
func mustOpen(t *testing.T, store Store, opts ...Option) *Clock {
	t.Helper()
	c, err := Open(store, opts...)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return c
}

// mustNow fails the test if Now returns an error.
func mustNow(t *testing.T, c *Clock, wall int64) Timestamp {
	t.Helper()
	got, err := c.Now(wall)
	if err != nil {
		t.Fatalf("Now(%d): %v", wall, err)
	}
	return got
}

// mustRecv fails the test if Recv returns an error.
func mustRecv(t *testing.T, c *Clock, remote Timestamp, wall int64) Timestamp {
	t.Helper()
	got, err := c.Recv(remote, wall)
	if err != nil {
		t.Fatalf("Recv(%v,%d): %v", remote, wall, err)
	}
	return got
}

// ---------------------------------------------------------------------------
// Now: monotonicity, rollover, equal-wall ordering, regression
// ---------------------------------------------------------------------------

func TestNowMonotonic(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	walls := []int64{100, 100, 100, 101, 101, 200}
	prev := Timestamp{WallMs: math.MinInt64, Counter: 0}
	for _, w := range walls {
		got := mustNow(t, c, w)
		if !got.After(prev) {
			t.Fatalf("Now(%d) = %v did not advance past %v", w, got, prev)
		}
		prev = got
	}
	if prev != ts(200, 0) {
		t.Fatalf("final = %v, want 200.0", prev)
	}
}

func TestNowCounterIncrementsWithinMillisecond(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	want := []Timestamp{ts(500, 0), ts(500, 1), ts(500, 2)}
	for i, w := range want {
		if got := mustNow(t, c, 500); got != w {
			t.Fatalf("call %d = %v, want %v", i, got, w)
		}
	}
}

func TestNowResetsCounterWhenWallAdvances(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	mustNow(t, c, 500)
	mustNow(t, c, 500)
	if got := mustNow(t, c, 501); got != ts(501, 0) {
		t.Fatalf("got %v, want 501.0 (counter must reset on wall advance)", got)
	}
}

func TestNowEqualWallOrdering(t *testing.T) {
	// Repeatedly observing the same millisecond must never produce the same
	// timestamp twice.
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	seen := make(map[Timestamp]bool)
	for i := 0; i < 100; i++ {
		got := mustNow(t, c, 1000)
		if seen[got] {
			t.Fatalf("duplicate timestamp %v at iteration %d", got, i)
		}
		seen[got] = true
	}
	if len(seen) != 100 {
		t.Fatalf("got %d distinct timestamps, want 100", len(seen))
	}
}

func TestNowCounterRollover(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(ts(1000, MaxCounter)))
	got := mustNow(t, c, 1000)
	if got != ts(1001, 0) {
		t.Fatalf("rollover = %v, want 1001.0", got)
	}
	// The following call, still in the older millisecond, must move forward
	// rather than rewind into the saturated counter.
	if next := mustNow(t, c, 1000); !next.After(got) {
		t.Fatalf("after rollover Now(1000) = %v did not advance past %v", next, got)
	}
}

func TestNowSaturatesAtCeiling(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(ts(MaxWallMs, MaxCounter)))
	got := mustNow(t, c, 0)
	if got != ts(MaxWallMs, MaxCounter) {
		t.Fatalf("got %v, want saturation at MaxWallMs.MaxCounter", got)
	}
	// Saturation must still be non-decreasing: never a panic, never a wrap.
	if again := mustNow(t, c, 0); again != got {
		t.Fatalf("saturated clock moved: %v -> %v", got, again)
	}
}

func TestNowNeverRewindsOnClockStepBack(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	ahead := mustNow(t, c, 10_000)
	behind := mustNow(t, c, 5_000)

	if !behind.After(ahead) {
		t.Fatalf("clock rewound: %v then %v", ahead, behind)
	}
	if behind.WallMs != ahead.WallMs {
		t.Fatalf("wall component changed on regression: %v -> %v", ahead, behind)
	}
	if behind.Counter != ahead.Counter+1 {
		t.Fatalf("counter = %d, want %d", behind.Counter, ahead.Counter+1)
	}
	if c.Regressions() != 1 {
		t.Fatalf("Regressions = %d, want 1", c.Regressions())
	}
	// A second regression must also be counted.
	mustNow(t, c, 1)
	if c.Regressions() != 2 {
		t.Fatalf("Regressions = %d, want 2", c.Regressions())
	}
}

func TestNowEqualWallIsNotRegression(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	mustNow(t, c, 42)
	mustNow(t, c, 42)
	if c.Regressions() != 0 {
		t.Fatalf("Regressions = %d, want 0 for equal wall", c.Regressions())
	}
}

func TestNowReportsLastAndBound(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	before := c.Last()
	if !before.IsZero() {
		t.Fatalf("Last before any call = %v, want zero", before)
	}
	got := mustNow(t, c, 77)
	if c.Last() != got {
		t.Fatalf("Last = %v, want %v", c.Last(), got)
	}
	// Without a lease the bound equals what was served.
	if c.Bound() != got {
		t.Fatalf("Bound = %v, want %v", c.Bound(), got)
	}
}

// ---------------------------------------------------------------------------
// Concurrency
// ---------------------------------------------------------------------------

func TestConcurrentNowIsUnique(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	const goroutines, per = 8, 250

	var mu sync.Mutex
	seen := make(map[Timestamp]bool, goroutines*per)
	errs := make(chan error, goroutines)
	var wg sync.WaitGroup

	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := hammerClock(c, per, &mu, seen); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if len(seen) != goroutines*per {
		t.Fatalf("got %d unique timestamps, want %d", len(seen), goroutines*per)
	}
}

// hammerClock performs per Now calls, recording each result in seen under mu. It
// returns the first duplicate it observes.
func hammerClock(c *Clock, per int, mu *sync.Mutex, seen map[Timestamp]bool) error {
	for i := 0; i < per; i++ {
		got, err := c.Now(7_000)
		if err != nil {
			return err
		}
		mu.Lock()
		dup := seen[got]
		seen[got] = true
		mu.Unlock()
		if dup {
			return errDuplicate(got)
		}
	}
	return nil
}
