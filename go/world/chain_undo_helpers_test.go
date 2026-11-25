package world

import (
	"os"
	"reflect"
	"testing"
)

func appendWrite(t *testing.T, w *World, chain *Chain, path, content, group string) Record {
	t.Helper()
	pair, err := applyOpPair(w, Op{Kind: KindRedirect, Path: path, Content: []byte(content)})
	if err != nil {
		t.Fatalf("apply %s: %v", path, err)
	}
	record, err := chain.AppendAtom("write "+path, "", group, 1, []Pair{pair})
	if err != nil {
		t.Fatalf("append %s: %v", path, err)
	}
	return record
}

func assertNoPending(t *testing.T, chain *Chain) {
	t.Helper()
	if _, pending, err := chain.Interrupted(); err != nil {
		t.Fatal(err)
	} else if pending {
		t.Fatal("pending.json remains after a successful rollback")
	}
}

func assertSnapshotsEqual(t *testing.T, w *World, before, after map[string][]byte, label string) {
	t.Helper()
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("%s:\nbefore %v\nafter  %v", label, keys(before), keys(after))
	}
}

func assertHiddenBytes(t *testing.T, path string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("hidden/p bytes changed after rollback: %q → %q", want, got)
	}
}

func assertNoHiddenFile(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("hidden/p should not exist after rollback: %v", err)
	}
}
