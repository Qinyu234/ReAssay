package hlc

import (
	"math"
	"testing"
)

func brokenTick(last Timestamp, wallMs int64, mode int) Timestamp {
	switch mode {
	case defectNoCounterIncrement:

		if wallMs >= last.WallMs {
			return Timestamp{WallMs: wallMs, Counter: 0}
		}
		return Timestamp{WallMs: last.WallMs, Counter: 0}
	case defectRewindsWall:

		if wallMs > last.WallMs {
			return Timestamp{WallMs: wallMs, Counter: 0}
		}
		return Timestamp{WallMs: wallMs, Counter: last.Counter + 1}
	default:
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

func TestTeethTickRulesInjectDefectsAndExpectFailure(t *testing.T) {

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

func TestTeethPersistenceGuardIsDiscriminating(t *testing.T) {

	ignoring := NewMemoryStore(Timestamp{})
	honest := NewMemoryStore(Timestamp{})

	if err := honest.SaveBound(ts(10_000, 0)); err != nil {
		t.Fatal(err)
	}

	guarded := mustOpen(t, honest)
	unguarded := mustOpen(t, ignoring)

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
