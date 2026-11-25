package world

import "testing"

func tempWorld(t *testing.T) *World {
	t.Helper()
	w, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return w
}
