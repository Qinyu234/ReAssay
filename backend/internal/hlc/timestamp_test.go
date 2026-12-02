package hlc

import (
	"math"
	"testing"
)

// ---------------------------------------------------------------------------
// Timestamp ordering
// ---------------------------------------------------------------------------

func TestTimestampCompare(t *testing.T) {
	cases := []struct {
		name string
		a, b Timestamp
		want int
	}{
		{"equal zero", ts(0, 0), ts(0, 0), 0},
		{"wall less", ts(1, 0), ts(2, 0), -1},
		{"wall greater", ts(2, 0), ts(1, 0), 1},
		{"same wall counter less", ts(1, 1), ts(1, 2), -1},
		{"same wall counter greater", ts(1, 2), ts(1, 1), 1},
		{"same wall counter equal", ts(1, 7), ts(1, 7), 0},
		// A wall bump always outranks a saturated counter: this is what makes
		// rollover safe.
		{"rollover", ts(1, MaxCounter), ts(2, 0), -1},
		{"counter max vs zero same wall", ts(1, MaxCounter), ts(1, 0), 1},
		{"negative wall", ts(-5, 0), ts(0, 0), -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.a.Compare(tc.b); got != tc.want {
				t.Fatalf("Compare = %d, want %d", got, tc.want)
			}
			// Compare must be antisymmetric.
			if got := tc.b.Compare(tc.a); got != -tc.want {
				t.Fatalf("reverse Compare = %d, want %d", got, -tc.want)
			}
			if got, want := tc.a.Before(tc.b), tc.want < 0; got != want {
				t.Fatalf("Before = %v, want %v", got, want)
			}
			if got, want := tc.a.After(tc.b), tc.want > 0; got != want {
				t.Fatalf("After = %v, want %v", got, want)
			}
		})
	}
}

func TestTimestampZero(t *testing.T) {
	if !(Timestamp{}).IsZero() {
		t.Fatal("zero Timestamp must report IsZero")
	}
	if ts(0, 1).IsZero() {
		t.Fatal("counter 1 must not be zero")
	}
	if ts(1, 0).IsZero() {
		t.Fatal("wall 1 must not be zero")
	}
	// The zero value must be the minimum non-negative so the store layer can use
	// it as "never persisted".
	if (Timestamp{}).Compare(ts(0, 1)) >= 0 {
		t.Fatal("zero Timestamp must sort before every non-zero Timestamp")
	}
	if (Timestamp{}).Compare(ts(-1, 0)) <= 0 {
		t.Fatal("zero Timestamp must sort after a negative wall clock")
	}
}

// ---------------------------------------------------------------------------
// Timestamp text encoding
// ---------------------------------------------------------------------------

func TestTimestampStringRoundTrip(t *testing.T) {
	cases := []Timestamp{
		ts(0, 0),
		ts(1, 0),
		ts(1700000000000, 3),
		ts(math.MaxInt64, MaxCounter),
		ts(42, 0),
		ts(-1, 0),
	}
	for _, in := range cases {
		s := in.String()
		out, err := ParseTimestamp(s)
		if err != nil {
			t.Fatalf("ParseTimestamp(%q): %v", s, err)
		}
		if out != in {
			t.Fatalf("round trip %v -> %q -> %v", in, s, out)
		}

		text, err := in.MarshalText()
		if err != nil {
			t.Fatalf("MarshalText: %v", err)
		}
		if string(text) != s {
			t.Fatalf("MarshalText = %q, want %q", text, s)
		}
		var back Timestamp
		if err := back.UnmarshalText(text); err != nil {
			t.Fatalf("UnmarshalText: %v", err)
		}
		if back != in {
			t.Fatalf("UnmarshalText round trip = %v, want %v", back, in)
		}
	}
}

func TestTimestampStringFormat(t *testing.T) {
	cases := map[Timestamp]string{
		ts(7, 9):                      "7.9",
		ts(0, 0):                      "0.0",
		ts(math.MaxInt64, MaxCounter): "9223372036854775807.4294967295",
	}
	for in, want := range cases {
		if got := in.String(); got != want {
			t.Fatalf("String(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestParseTimestampRejects(t *testing.T) {
	bad := []string{
		"",             // empty
		"1234",         // no separator
		"abc.1",        // non-numeric wall
		"1.abc",        // non-numeric counter
		"1.-1",         // negative counter
		"0.4294967296", // counter does not fit uint32
		".1",           // empty wall
		"1.",           // empty counter
		"1.2.3",        // extra separator
	}
	for _, s := range bad {
		t.Run(s, func(t *testing.T) {
			if _, err := ParseTimestamp(s); err == nil {
				t.Fatalf("ParseTimestamp(%q) = nil error, want error", s)
			}
		})
	}
}

// TestParseTimestampAcceptsNegativeWall pins the contract the fuzzer forced us to
// state: Timestamp is a struct with an int64 wall, so every such value exists, and
// the text codec must round-trip all of them. Guarding against a negative
// *persisted bound* is Open's job, not the parser's.
func TestParseTimestampAcceptsNegativeWall(t *testing.T) {
	for _, in := range []Timestamp{ts(-1, 0), ts(-20, 0), ts(math.MinInt64, MaxCounter)} {
		got, err := ParseTimestamp(in.String())
		if err != nil {
			t.Fatalf("ParseTimestamp(%q) = %v, want accepted", in.String(), err)
		}
		if got != in {
			t.Fatalf("round trip %v -> %v", in, got)
		}
	}
}

func TestParseTimestampTrimsSpace(t *testing.T) {
	got, err := ParseTimestamp("  5.2\n")
	if err != nil {
		t.Fatalf("ParseTimestamp: %v", err)
	}
	if got != ts(5, 2) {
		t.Fatalf("got %v, want 5.2", got)
	}
}

// ---------------------------------------------------------------------------
// advance: the successor function
// ---------------------------------------------------------------------------

func TestAdvance(t *testing.T) {
	cases := []struct {
		name string
		in   Timestamp
		want Timestamp
	}{
		{"plain increment", ts(5, 0), ts(5, 1)},
		{"counter rollover", ts(5, MaxCounter), ts(6, 0)},
		{"ceiling saturates", ts(MaxWallMs, MaxCounter), ts(MaxWallMs, MaxCounter)},
		{"ceiling with counter room", ts(MaxWallMs, 0), ts(MaxWallMs, 1)},
		{"negative wall", ts(-5, 0), ts(-5, 1)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := advance(tc.in); got != tc.want {
				t.Fatalf("advance(%v) = %v, want %v", tc.in, got, tc.want)
			}
			// The successor must never sort before its input.
			if advance(tc.in).Before(tc.in) {
				t.Fatalf("advance(%v) regressed", tc.in)
			}
		})
	}
}

func TestLaterWall(t *testing.T) {
	cases := []struct{ a, b, want int64 }{
		{1, 2, 2},
		{2, 1, 2},
		{3, 3, 3},
		{-5, -1, -1},
		{math.MinInt64, math.MaxInt64, math.MaxInt64},
	}
	for _, tc := range cases {
		if got := laterWall(tc.a, tc.b); got != tc.want {
			t.Fatalf("laterWall(%d,%d) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}
