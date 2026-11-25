package kernel

import (
	"errors"
	"testing"

	"reassay/world"
)

func TestRenameFileAppendsReversibleRecord(t *testing.T) {
	k := openK(t)
	if _, err := k.Apply(Meta{Actor: ActorHuman}, []world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("hello")}}); err != nil {
		t.Fatal(err)
	}
	receipt, err := k.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "b.txt")
	if err != nil {
		t.Fatalf("RenameFile: %v", err)
	}
	if receipt.Seq != 2 || receipt.Hash == "" {
		t.Fatalf("incomplete receipt: %+v", receipt)
	}
	if got := mustRead(t, k, "b.txt"); got != "hello" {
		t.Fatalf("content after rename = %q", got)
	}
	if exists, err := k.World().ExistsFile("a.txt"); err != nil || exists {
		t.Fatalf("old path still exists: %v %v", exists, err)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	pair := records[len(records)-1].Pairs[0]
	if pair.Forward.Kind != world.KindMv || pair.Forward.Src != "a.txt" || pair.Forward.Dst != "b.txt" {
		t.Fatalf("forward op is not an a→b mv: %+v", pair.Forward)
	}
	if pair.Inverse.Kind != world.KindMv || pair.Inverse.Src != "b.txt" || pair.Inverse.Dst != "a.txt" {
		t.Fatalf("inverse did not restore the original path: %+v", pair.Inverse)
	}
	if _, err := k.Apply(Meta{Actor: ActorHuman}, []world.Op{pair.Inverse}); err != nil {
		t.Fatalf("apply inverse: %v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != "hello" {
		t.Fatalf("content after inverse restore = %q", got)
	}
}
