package world

import (
	"reflect"
	"testing"
)

func roundTrip(t *testing.T, op Op, setup map[string]string) {
	t.Helper()
	w := tempWorld(t)
	for name, content := range setup {
		if err := w.WriteBytes(name, []byte(content)); err != nil {
			t.Fatalf("setup %s: %v", name, err)
		}
	}
	before, err := w.snapshot()
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	inverse, err := op.Inverse(w)
	if err != nil {
		t.Fatalf("inverse: %v", err)
	}
	if err := op.Apply(w); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatalf("apply inverse: %v", err)
	}
	after, err := w.snapshot()
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("round trip changed the world:\nbefore %v\nafter  %v", keys(before), keys(after))
	}
}

func keys(world map[string][]byte) map[string]string {
	out := make(map[string]string, len(world))
	for name, content := range world {
		out[name] = string(content)
	}
	return out
}
