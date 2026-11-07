package main

import (
	"testing"
	"time"
)

// A hybrid logical clock is the answer to a wall clock that steps backwards. The
// tests below drive it with times it would never see in practice, because those
// are exactly the cases an id must survive.

func TestHLCCountsWhenTimeStandsStill(t *testing.T) {
	clock := &HLC{}
	first, firstCounter := clock.Next(1000)
	second, secondCounter := clock.Next(1000)
	if first != second {
		t.Fatalf("the physical part must hold, got %d then %d", first, second)
	}
	if secondCounter != firstCounter+1 {
		t.Fatalf("the counter must advance, got %d then %d", firstCounter, secondCounter)
	}
}

func TestHLCKeepsGoingWhenTimeGoesBack(t *testing.T) {
	clock := &HLC{}
	later, _ := clock.Next(2_000_000)
	earlier, earlierCounter := clock.Next(1_000_000)
	if earlier != later {
		t.Fatalf("a smaller reading must not move the clock back: %d vs %d", earlier, later)
	}
	if earlierCounter == 0 {
		t.Fatal("a backwards step must be carried by the counter")
	}
	if CompareHLC(FormatHLC(earlier, earlierCounter), FormatHLC(later, 0)) <= 0 {
		t.Fatal("the second stamp must order after the first")
	}
}

func TestHLCObserveCannotMoveTheClockBack(t *testing.T) {
	clock := &HLC{}
	clock.Next(5_000_000)

	// A remote stamp from the future is adopted; one from the past is not.
	clock.Observe(9_000_000, 3, 5_000_000)
	l, c := clock.Peek()
	if l != 9_000_000 || c != 4 {
		t.Fatalf("a later remote stamp must be adopted, got %d/%d", l, c)
	}

	clock.Observe(1_000_000, 0, 5_000_000)
	l2, _ := clock.Peek()
	if l2 < l {
		t.Fatalf("an earlier remote stamp must not move the clock back: %d < %d", l2, l)
	}
}

func TestHLCRoundTripsThroughItsText(t *testing.T) {
	l, c := int64(1_700_000_000_123_456_789), uint32(7)
	encoded := FormatHLC(l, c)
	backL, backC, ok := ParseHLC(encoded)
	if !ok || backL != l || backC != c {
		t.Fatalf("round trip failed: %q -> %d/%d ok=%v", encoded, backL, backC, ok)
	}
	// The stamp is fixed width, so two stamps compare by their text too.
	if CompareHLC(FormatHLC(l, 1), FormatHLC(l, 2)) >= 0 {
		t.Fatal("the counter must order two stamps in the same nanosecond")
	}
	if CompareHLC(FormatHLC(l, 9), FormatHLC(l+1, 0)) >= 0 {
		t.Fatal("the physical part must dominate the counter")
	}
}

func TestParseHLCRejectsWhatIsNotAStamp(t *testing.T) {
	for _, name := range []string{"", "combo-s2", "2026-11-07T20:57:11.123456789Z", "nonsense-0001"} {
		if _, _, ok := ParseHLC(name); ok {
			t.Fatalf("%q must not read as a hybrid stamp", name)
		}
	}
}

// TestSeededClockCannotReissueAnID: the log is the authority on what has been
// used, so reopening a journal must continue from it, not from the wall clock.
func TestSeededClockCannotReissueAnID(t *testing.T) {
	root := t.TempDir()
	server := newBareServer(t, root)

	out, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
	}, "", []string{"seed.md", "x\n"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	last := server.Journal.LastMessageID()
	if last != out.CallID {
		t.Fatalf("the log must remember its last id, got %q want %q", last, out.CallID)
	}
	server.Close()

	// Reopen with a wall clock that is an hour behind the last id.
	behind := time.Unix(0, 0).UnixNano()
	reopened, err := OpenServer(root, "", func() int64 { return behind / int64(time.Second) })
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if reopened.Clock == nil {
		t.Fatal("a reopened server must carry a clock")
	}
	l, c := reopened.Clock.Next(time.Unix(0, 0).UnixNano())
	if CompareHLC(FormatHLC(l, c), last) <= 0 {
		t.Fatalf("a restarted clock must continue past %q, got %q", last, FormatHLC(l, c))
	}
}

// TestMessageIDsInALogAreMonotonic: every id in one log orders after the one
// before it, whatever the wall clock did in between.
func TestMessageIDsInALogAreMonotonic(t *testing.T) {
	server := newBareServer(t, t.TempDir())
	for i := 0; i < 5; i++ {
		if _, err := server.invoke(Invocation{
			User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
		}, "", []string{"mono.md", "content\n"}, nil); err != nil {
			t.Fatal(err)
		}
	}
	pool := server.Journal.Pool()
	if len(pool) != 5 {
		t.Fatalf("want five instructions, got %d", len(pool))
	}
	for i := 1; i < len(pool); i++ {
		if CompareHLC(pool[i-1].CallID, pool[i].CallID) >= 0 {
			t.Fatalf("id %d (%s) must order before id %d (%s)",
				i-1, pool[i-1].CallID, i, pool[i].CallID)
		}
	}
}
