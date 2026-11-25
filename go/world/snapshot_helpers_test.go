package world

import (
	"sort"
	"testing"
)

func snapshotState(t *testing.T, w *World) []string {
	t.Helper()
	state, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(state))
	for path, content := range state {
		got = append(got, path+"="+string(content))
	}
	sort.Strings(got)
	return got
}
