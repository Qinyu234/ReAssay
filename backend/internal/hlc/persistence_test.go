package hlc

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// The persistence guard
// ---------------------------------------------------------------------------
//
// The guard is the whole reason this package is bespoke: a wall clock that steps
// backwards *across a restart* must not be able to re-issue a timestamp that was
// already handed out. Every test here simulates a restart by reopening a clock
// against the same store.

func TestPersistenceGuardRefusesRegressionAcrossRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hlc.bound")

	first := mustOpen(t, NewFileStore(path))
	if issued := mustNow(t, first, 5_000); issued != ts(5000, 0) {
		t.Fatalf("issued = %v, want 5000.0", issued)
	}
	last := mustNow(t, first, 5_000) // 5000.1

	// Simulate a restart where the OS clock has jumped backwards by an hour.
	second := mustOpen(t, NewFileStore(path))
	guard := mustNow(t, second, 1_400)

	if !guard.After(last) {
		t.Fatalf("post-restart timestamp %v is not above the persisted bound %v", guard, last)
	}
	if guard.WallMs < 5_000 {
		t.Fatalf("wall clock regressed to %d, must stay >= 5000", guard.WallMs)
	}
	if second.Regressions() != 1 {
		t.Fatalf("Regressions = %d, want 1", second.Regressions())
	}
}

func TestPersistenceGuardSurvivesForwardJump(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hlc.bound")

	a := mustNow(t, mustOpen(t, NewFileStore(path)), 1_000)
	b := mustNow(t, mustOpen(t, NewFileStore(path)), 1_000)
	if !b.After(a) {
		t.Fatalf("restart reused or regressed: %v then %v", a, b)
	}
}

// TestPersistenceGuardAcrossManyRestarts is the multi-generation form: N
// restarts, each with a deliberately hostile wall reading, must still produce a
// strictly increasing sequence with no duplicates.
func TestPersistenceGuardAcrossManyRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hlc.bound")
	seen := make(map[Timestamp]bool)
	walls := []int64{1000, 500, 2000, 10, 10, 3000, 1, 50, 50, 50}

	var prev Timestamp
	for i, wall := range walls {
		c := mustOpen(t, NewFileStore(path))
		got := mustNow(t, c, wall)
		if seen[got] {
			t.Fatalf("generation %d re-issued %v", i, got)
		}
		if i > 0 && !got.After(prev) {
			t.Fatalf("generation %d = %v did not advance past %v", i, got, prev)
		}
		seen[got] = true
		prev = got
	}
	if len(seen) != len(walls) {
		t.Fatalf("got %d unique timestamps, want %d", len(seen), len(walls))
	}
}

func TestOpenRejectsNilStore(t *testing.T) {
	if _, err := Open(nil); err == nil {
		t.Fatal("Open(nil) = nil error, want error")
	}
}

// failingLoadStore fails LoadBound with a fixed error.
type failingLoadStore struct{ err error }

func (f failingLoadStore) LoadBound() (Timestamp, error) { return Timestamp{}, f.err }
func (f failingLoadStore) SaveBound(Timestamp) error     { return nil }

func TestOpenPropagatesLoadError(t *testing.T) {
	sentinel := errors.New("disk on fire")
	_, err := Open(failingLoadStore{err: sentinel})
	if !errors.Is(err, sentinel) {
		t.Fatalf("Open error = %v, want wrapping %v", err, sentinel)
	}
}

func TestOpenRejectsNegativeBound(t *testing.T) {
	if _, err := Open(NewMemoryStore(ts(-1, 0))); err == nil {
		t.Fatal("Open with negative bound = nil error, want error")
	}
}

// failingSaveStore refuses every SaveBound.
type failingSaveStore struct {
	bound Timestamp
	err   error
}

func (f *failingSaveStore) LoadBound() (Timestamp, error) { return f.bound, nil }
func (f *failingSaveStore) SaveBound(Timestamp) error     { return f.err }

func TestNowRefusesWhenSaveFails(t *testing.T) {
	sentinel := errors.New("disk full")
	c := mustOpen(t, &failingSaveStore{err: sentinel})

	got, err := c.Now(1_000)
	if !errors.Is(err, sentinel) {
		t.Fatalf("Now error = %v, want wrapping %v", err, sentinel)
	}
	if !got.IsZero() {
		t.Fatalf("Now returned %v alongside an error, want zero", got)
	}
	// The clock must not have advanced, so a caller that ignored the error still
	// cannot get a timestamp that was never persisted.
	if !c.Last().IsZero() {
		t.Fatalf("Last = %v, clock advanced despite a failed save", c.Last())
	}
	// And a later successful save must not be poisoned by the failure.
	c.store.(*failingSaveStore).err = nil
	if _, err := c.Now(2_000); err != nil {
		t.Fatalf("Now after recovery: %v", err)
	}
}

// ---------------------------------------------------------------------------
// FileStore
// ---------------------------------------------------------------------------

func TestFileStoreMissingFileIsZero(t *testing.T) {
	got, err := NewFileStore(filepath.Join(t.TempDir(), "nope.bound")).LoadBound()
	if err != nil {
		t.Fatalf("LoadBound: %v", err)
	}
	if !got.IsZero() {
		t.Fatalf("missing file = %v, want zero", got)
	}
}

func TestFileStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "hlc.bound")
	store := NewFileStore(path)
	want := ts(12345, 67)
	if err := store.SaveBound(want); err != nil {
		t.Fatalf("SaveBound: %v", err)
	}
	got, err := store.LoadBound()
	if err != nil {
		t.Fatalf("LoadBound: %v", err)
	}
	if got != want {
		t.Fatalf("round trip = %v, want %v", got, want)
	}
}

func TestFileStoreOverwrites(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hlc.bound")
	store := NewFileStore(path)
	for _, b := range []Timestamp{ts(1, 0), ts(2, 5)} {
		if err := store.SaveBound(b); err != nil {
			t.Fatalf("SaveBound(%v): %v", b, err)
		}
	}
	got, err := store.LoadBound()
	if err != nil {
		t.Fatalf("LoadBound: %v", err)
	}
	if got != ts(2, 5) {
		t.Fatalf("got %v, want 2.5", got)
	}
	// The atomic-replace path must not leave temp files behind.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Fatalf("directory has %d entries %v, want exactly the bound file", len(entries), names)
	}
}

func TestFileStoreRejectsCorruptBound(t *testing.T) {
	// Corruption must be an error, never silently "no bound": treating a torn
	// file as zero is exactly the failure the guard exists to prevent.
	for name, content := range map[string]string{
		"garbage":     "not-a-timestamp",
		"empty file":  "",
		"half a pair": "1234",
		"bad counter": "1.zz",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "hlc.bound")
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				t.Fatalf("WriteFile: %v", err)
			}
			if _, err := NewFileStore(path).LoadBound(); err == nil {
				t.Fatalf("LoadBound on %q = nil error, want error", content)
			}
		})
	}
}

func TestFileStoreEmptyPathErrors(t *testing.T) {
	if _, err := (&FileStore{}).LoadBound(); err == nil {
		t.Fatal("LoadBound with empty path = nil error, want error")
	}
	if err := (&FileStore{}).SaveBound(ts(1, 0)); err == nil {
		t.Fatal("SaveBound with empty path = nil error, want error")
	}
	var nilStore *FileStore
	if _, err := nilStore.LoadBound(); err == nil {
		t.Fatal("nil FileStore LoadBound = nil error, want error")
	}
	if err := nilStore.SaveBound(ts(1, 0)); err == nil {
		t.Fatal("nil FileStore SaveBound = nil error, want error")
	}
}

// TestFileStoreSaveFailurePaths drives the error branches of the atomic write.
//
// Each case leaves a real file where the bound directory or the temp file should
// be, which is the only portable way to make os.CreateTemp / os.Rename fail
// without mocking the filesystem. Every branch must return an error and must not
// leave the destination containing a partial value.
func TestFileStoreSaveFailurePaths(t *testing.T) {
	t.Run("dir path is a file", func(t *testing.T) {
		base := t.TempDir()
		dir := filepath.Join(base, "not-a-dir")
		if err := os.WriteFile(dir, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		store := NewFileStore(filepath.Join(dir, "hlc.bound"))
		if err := store.SaveBound(ts(1, 0)); err == nil {
			t.Fatal("SaveBound under a file-as-directory = nil error, want error")
		}
	})

	t.Run("destination is a directory", func(t *testing.T) {
		// os.Rename onto a non-empty directory fails, which exercises the
		// rename-failure branch and its temp-file cleanup.
		dest := filepath.Join(t.TempDir(), "hlc.bound")
		if err := os.MkdirAll(filepath.Join(dest, "child"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dest, "child", "f"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		store := NewFileStore(dest)
		if err := store.SaveBound(ts(1, 0)); err == nil {
			t.Fatal("SaveBound onto a non-empty directory = nil error, want error")
		}
		// The temp file must be cleaned up, so the parent holds only the dir.
		entries, err := os.ReadDir(filepath.Dir(dest))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".hlc-bound-") {
				t.Fatalf("temp file %q left behind after a failed rename", e.Name())
			}
		}
	})
}

// TestFileStoreSurvivesUnwritableDirectory pins that a read-only directory is
// reported rather than silently ignored. Skipped on Windows, where the directory
// ACL does not map from the POSIX mode bits.
func TestFileStoreSurvivesUnwritableDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory write permissions are ACL-based on Windows")
	}
	dir := filepath.Join(t.TempDir(), "ro")
	if err := os.MkdirAll(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	store := NewFileStore(filepath.Join(dir, "hlc.bound"))
	if err := store.SaveBound(ts(1, 0)); err == nil {
		t.Fatal("SaveBound in a read-only directory = nil error, want error")
	}
}

// ---------------------------------------------------------------------------
// Store write reduction
// ---------------------------------------------------------------------------

// TestSavePerTickWithoutLease pins the documented cost of the un-leased clock: the
// persisted bound is exactly the served timestamp, so every new tick is a store
// write. Callers that cannot afford one fsync per event must pass WithLeaseMs.
func TestSavePerTickWithoutLease(t *testing.T) {
	store := NewMemoryStore(Timestamp{})
	c := mustOpen(t, store)
	for i := 0; i < 10; i++ {
		mustNow(t, c, 1_000)
	}
	if got := c.Saves(); got != 10 {
		t.Fatalf("Saves = %d, want 10 (no lease => one durable write per tick)", got)
	}
	if got := store.Saves(); got != 10 {
		t.Fatalf("store.Saves = %d, want 10", got)
	}
}

// TestNoSaveWhenBelowHorizon pins the other half: once the persisted horizon is
// ahead of the served timestamp, further ticks cost nothing.
func TestNoSaveWhenBelowHorizon(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}), WithLeaseMs(60_000))
	mustNow(t, c, 1_000)
	baseline := c.Saves()
	if baseline != 1 {
		t.Fatalf("Saves after the first serve = %d, want 1", baseline)
	}
	for i := int64(0); i < 200; i++ {
		mustNow(t, c, 1_000+i)
	}
	if got := c.Saves(); got != baseline {
		t.Fatalf("Saves = %d, want %d (all ticks are below the persisted bound)", got, baseline)
	}
	if !c.Bound().After(c.Last()) {
		t.Fatalf("bound %v is not ahead of last %v", c.Bound(), c.Last())
	}
}

func TestLeaseReducesSaves(t *testing.T) {
	plain := mustOpen(t, NewMemoryStore(Timestamp{}))
	leased := mustOpen(t, NewMemoryStore(Timestamp{}), WithLeaseMs(10_000))
	for i := int64(0); i < 50; i++ {
		mustNow(t, plain, 1000+i*10)
		mustNow(t, leased, 1000+i*10)
	}
	if leased.Saves() >= plain.Saves() {
		t.Fatalf("lease did not reduce saves: leased=%d plain=%d", leased.Saves(), plain.Saves())
	}
	if leased.Saves() != 1 {
		t.Fatalf("leased Saves = %d, want 1", leased.Saves())
	}
}

func TestLeaseBoundIsAheadOfServed(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}), WithLeaseMs(60_000))
	got := mustNow(t, c, 1_000)
	bound := c.Bound()
	if !bound.After(got) {
		t.Fatalf("bound %v is not ahead of served %v", bound, got)
	}
	if bound != ts(61_000, MaxCounter) {
		t.Fatalf("bound = %v, want 61000.MaxCounter", bound)
	}
}

func TestLeaseNearCeilingSaturates(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}), WithLeaseMs(10))
	got := mustNow(t, c, MaxWallMs-5)
	if !c.Bound().After(got) {
		t.Fatalf("bound %v not ahead of %v", c.Bound(), got)
	}
	if c.Bound().WallMs != MaxWallMs {
		t.Fatalf("bound wall = %d, want MaxWallMs", c.Bound().WallMs)
	}
}

func TestNegativeLeaseIgnored(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}), WithLeaseMs(-1))
	mustNow(t, c, 500)
	if got := c.Bound(); got != ts(500, 0) {
		t.Fatalf("bound = %v, want exactly the served value 500.0", got)
	}
}

// ---------------------------------------------------------------------------
// A lease must not weaken the guard
// ---------------------------------------------------------------------------

// TestLeaseStillGuardsRestart is the interaction test that matters: a lease makes
// the persisted bound jump *forward*, so a restart must refuse even more wall-clock
// readings than without one. Skipping this would let a "performance optimisation"
// silently disable the guard.
func TestLeaseStillGuardsRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hlc.bound")
	first := mustOpen(t, NewFileStore(path), WithLeaseMs(60_000))
	issued := mustNow(t, first, 5_000)
	horizon := first.Bound()

	// Restart with a wall clock anywhere inside the lease window. The bound is
	// ahead, so the served value must stay at or above the horizon's wall.
	second := mustOpen(t, NewFileStore(path), WithLeaseMs(60_000))
	for _, wall := range []int64{4_999, 5_001, 60_000, 64_000} {
		got := mustNow(t, second, wall)
		if !got.After(issued) {
			t.Fatalf("post-restart %d = %v is not above issued %v", wall, got, issued)
		}
		if got.WallMs < horizon.WallMs {
			t.Fatalf("post-restart %d served wall %d, below horizon %d", wall, got.WallMs, horizon.WallMs)
		}
	}
}

// TestManyTicksNeverDuplicate is a bounded exhaustive check over the interesting
// region of the counter, without leaning on fuzzing.
func TestManyTicksNeverDuplicate(t *testing.T) {
	c := mustOpen(t, NewMemoryStore(Timestamp{}))
	seen := make(map[Timestamp]struct{}, 1_000)
	for i := 0; i < 1_000; i++ {
		got := mustNow(t, c, 42)
		if _, dup := seen[got]; dup {
			t.Fatalf("duplicate %v at tick %d", got, i)
		}
		seen[got] = struct{}{}
	}
	if got := uint64(len(seen)); got != 1_000 {
		t.Fatalf("got %d distinct, want 1000", got)
	}
	// 1000 ticks in one millisecond must end at counter 999.
	if last := c.Last(); last != ts(42, 999) {
		t.Fatalf("last = %v, want 42.999", last)
	}
	_ = math.MaxInt64
}
