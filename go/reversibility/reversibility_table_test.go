package reversibility

import (
	"testing"

	"reassay/world"
)

func TestTableCoversAllWorldKinds(t *testing.T) {
	kinds := Kinds()
	worldKinds := world.Kinds()
	if len(kinds) != 17 {
		t.Fatalf("reversibility table has %d entries, want 17", len(kinds))
	}
	if len(kinds) != len(worldKinds) {
		t.Fatalf("reversibility table has %d entries, world vocabulary has %d", len(kinds), len(worldKinds))
	}
	seen := make(map[world.Kind]bool, len(kinds))
	for _, kind := range kinds {
		if seen[kind] {
			t.Fatalf("%s appears twice in the reversibility table", kind)
		}
		seen[kind] = true
	}
	for _, kind := range worldKinds {
		if !seen[kind] {
			t.Fatalf("%s is in the world vocabulary but not in the reversibility table", kind)
		}
	}

	reversible := []world.Kind{
		world.KindRedirect, world.KindRedirectAppend,
		world.KindSedSubst, world.KindSedInsert, world.KindSedDelete, world.KindSedRestore,
		world.KindSplice, world.KindSpliceRestore,
		world.KindUnlink, world.KindCp, world.KindMv, world.KindMkdir,
	}
	conditional := []world.Kind{world.KindRm, world.KindRmUndo, world.KindRmdir}
	irreversible := []world.Kind{world.KindExtEffect, world.KindExtEffectUndo}

	for _, kind := range reversible {
		if got := ClassOf(kind); got != Reversible {
			t.Fatalf("%s class = %s, want reversible", kind, got)
		}
	}
	for _, kind := range conditional {
		if got := ClassOf(kind); got != Conditional {
			t.Fatalf("%s class = %s, want conditional", kind, got)
		}
	}
	for _, kind := range irreversible {
		if got := ClassOf(kind); got != Irreversible {
			t.Fatalf("%s class = %s, want irreversible", kind, got)
		}
	}
}
