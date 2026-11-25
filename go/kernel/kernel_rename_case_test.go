package kernel

import (
	"os"
	"path/filepath"
	"testing"

	"reassay/world"
)

func TestRenameFileChangesOnlyCase(t *testing.T) {
	k := openK(t)
	if err := os.WriteFile(filepath.Join(k.World().Root(), "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "A.TXT"); err != nil {
		t.Fatalf("case-only RenameFile: %v", err)
	}
	if got := mustRead(t, k, "A.TXT"); got != "hello" {
		t.Fatalf("content after rename = %q", got)
	}
	if exists, err := k.World().ExistsFile("A.TXT"); err != nil || !exists {
		t.Fatalf("new name is not visible: %v, %v", exists, err)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("%d records on the chain, want 1", len(records))
	}
	pair := records[0].Pairs[0]
	if pair.Forward.Kind != world.KindMv || pair.Forward.Src != "a.txt" || pair.Forward.Dst != "A.TXT" {
		t.Fatalf("forward op is not a case-only mv: %+v", pair.Forward)
	}
}
