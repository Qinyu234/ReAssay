package hlc

import (
	"math"
	"testing"
)

// ---------------------------------------------------------------------------
// Teeth demonstration
// ---------------------------------------------------------------------------
//
// docs/engineering/style.md §6.2 requires a demonstration that a deliberate defect
// makes the suite fail. Each case below is a *broken clock rule* implemented
// locally and run against the same invariant table the real clock is run against.
// If a broken rule passes, the table cannot see that class of defect and this test
// fails.
//
// The three rules chosen are the ones correctness actually rests on:
//   1. the counter increments within a millisecond;
//   2. the wall component never rewinds;
//   3. the persisted bound is consulted before serving after a restart.

// brokenTick reproduces Clock.tick with a defect selected by mode.
func brokenTick(last Timestamp, wallMs int64, mode int) Timestamp {
	switch mode {
	case defectNoCounterIncrement:
		// Defect: always returns the same timestamp for the same millisecond, so
		// two events collide.
		if wallMs >= last.WallMs {
			return Timestamp{WallMs: wallMs, Counter: 0}
		}
		return Timestamp{WallMs: last.WallMs, Counter: 0}
	case defectRewindsWall:
		// Defect: trusts the physical clock even when it steps backwards.
		if wallMs > last.WallMs {
			return Timestamp{WallMs: wallMs, Counter: 0}
		}
		return Timestamp{WallMs: wallMs, Counter: last.Counter + 1}
	default: // correct
		if wallMs > last.WallMs {
			return Timestamp{WallMs: wallMs, Counter: 0}
		}
		return advance(last)
	}
}

const (
	defectNoCounterIncrement = iota + 1
	defectRewindsWall
	correctTick
)

// TestTeethTickRulesInjectDefectsAndExpectFailure runs a hostile wall sequence
// against each broken rule and requires the monotonicity/uniqueness invariants to
// reject it.
func TestTeethTickRulesInjectDefectsAndExpectFailure(t *testing.T) {
	// A sequence that advances, repeats a millisecond, then steps backwards --
	// every branch of tick, in the order that exposes the most defects.
	seq := []int64{100, 100, 100, 50, 200, 200, 10}

	t.Run("correct rule passes", func(t *testing.T) {
		if !sequenceIsSound(seq, correctTick) {
			t.Fatal("the correct rule failed the invariant; the check is over-strict")
		}
	})

	mutants := map[string]int{
		"counter never increments": defectNoCounterIncrement,
		"wall rewinds":             defectRewindsWall,
	}
	for name, mode := range mutants {
		t.Run(name, func(t *testing.T) {
			if sequenceIsSound(seq, mode) {
				t.Fatalf("TEETH FAILURE: the invariant cannot see the defect %q", name)
			}
		})
	}
}

// sequenceIsSound reports whether a tick rule survives the sequence under the two
// invariants: strictly increasing output, and no re-issued timestamp.
func sequenceIsSound(seq []int64, mode int) bool {
	last := Timestamp{WallMs: math.MinInt64, Counter: 0}
	seen := make(map[Timestamp]bool, len(seq))
	for _, wall := range seq {
		next := brokenTick(last, wall, mode)
		if !next.After(last) {
			return false
		}
		if seen[next] {
			return false
		}
		seen[next] = true
		last = next
	}
	return true
}

// TestTeethPersistenceGuardIsDiscriminating proves the restart guard is not a
// no-op: a clock that ignores the loaded bound must be caught by the same property
// FuzzPersistenceGuard asserts.
func TestTeethPersistenceGuardIsDiscriminating(t *testing.T) {
	// A store that always reports "no bound" is exactly the defect of ignoring the
	// persisted value.
	ignoring := NewMemoryStore(Timestamp{})
	honest := NewMemoryStore(Timestamp{})

	// Pre-seed the honest store with a bound well ahead of the wall readings used
	// below, then serve from a clock that has loaded it.
	if err := honest.SaveBound(ts(10_000, 0)); err != nil {
		t.Fatal(err)
	}

	guarded := mustOpen(t, honest)
	unguarded := mustOpen(t, ignoring)

	// A wall reading far behind both bounds.
	g := mustNow(t, guarded, 100)
	u := mustNow(t, unguarded, 100)

	if g.WallMs <= 100 {
		t.Fatalf("guarded clock served wall %d; it should be held at or above the bound", g.WallMs)
	}
	if u.WallMs != 100 {
		t.Fatalf("unguarded clock served wall %d; expected the raw reading, so this fixture is wrong", u.WallMs)
	}
	if g.Compare(u) <= 0 {
		t.Fatalf("the guard made no difference: guarded %v vs unguarded %v", g, u)
	}
}

// TestTeethBoundIsPersistedBeforeServing proves the ordering that makes the guard
// sound: the value on disk after a serve must be at or above what was served, so a
// crash cannot leave a served timestamp unrecorded.
func TestTeethBoundIsPersistedBeforeServing(t *testing.T) {
	path := t.TempDir() + "/hlc.bound"
	c := mustOpen(t, NewFileStore(path), WithLeaseMs(1_000))

	served := mustNow(t, c, 5_000)
	persisted, err := NewFileStore(path).LoadBound()
	if err != nil {
		t.Fatalf("reload bound: %v", err)
	}
	if persisted.Before(served) {
		t.Fatalf("persisted bound %v is below the served timestamp %v; durability precedes publication is broken",
			persisted, served)
	}
}
