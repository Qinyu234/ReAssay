package world

import "testing"

func TestLoadBaselineMissing(t *testing.T) {
	w := tempWorld(t)
	snap, at, ok, err := w.LoadBaseline()
	if err != nil {
		t.Fatalf("a missing baseline is not an error: %v", err)
	}
	if snap != nil || at != 0 || ok {
		t.Fatalf("when missing = (%v, %d, %v), want (nil, 0, false)", snap, at, ok)
	}
}
