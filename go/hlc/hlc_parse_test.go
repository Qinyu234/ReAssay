package hlc

import "testing"

func TestParseStampRoundTrip(t *testing.T) {
	cases := []Stamp{
		{},
		{Wall: 1_700_000_000_000, Counter: 0, Node: "n1"},
		{Wall: 1_700_000_000_000, Counter: 42, Node: "node-with-dash"},
		{Wall: 1, Counter: maxCounter, Node: "node-unicode"},
		{Wall: 9999999999999, Counter: 0, Node: ""},
	}
	for _, want := range cases {
		encoded := want.String()
		got, err := ParseStamp(encoded)
		if err != nil {
			t.Fatalf("ParseStamp(%q) failed: %v", encoded, err)
		}
		if got != want {
			t.Fatalf("round trip mismatch: %+v -> %q -> %+v", want, encoded, got)
		}
	}

	bad := []string{
		"",
		"abc",
		"0000000000000_00000000-n",
		"0000000000000-0000000-n",
		"0000000000000-000000000-n",
		"00000000000000-00000000-n",
		"-000000000001-00000000-n",
		"0000000000000-0000000a-n",
		"0000000000000-9999999999-n",
	}
	for _, s := range bad {
		if got, err := ParseStamp(s); err == nil {
			t.Errorf("ParseStamp(%q) should fail, actual %+v", s, got)
		}
	}
}

func TestCounterOverflowRollsIntoWall(t *testing.T) {
	c := newClockAt(t, "node-overflow", 1000)
	c.mu.Lock()
	c.wall = 1000
	c.counter = maxCounter
	c.started = true
	c.mu.Unlock()

	got := c.Now()
	if got.Wall != 1001 || got.Counter != 0 {
		t.Fatalf("after counter overflow = %v, want Wall=1001 Counter=0", got)
	}
	if len(got.String()) != wallDigits+1+counterDigits+1+len(got.Node) {
		t.Fatalf("encoding width broken after overflow: %q", got.String())
	}
}
