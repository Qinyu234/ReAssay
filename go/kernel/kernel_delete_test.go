package kernel

import (
	"errors"
	"io/fs"
	"testing"

	"reassay/world"
)

func TestDeleteFileHidesAndRecovers(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("hello"), ""); err != nil {
		t.Fatal(err)
	}
	receipt, err := k.DeleteFile(Meta{Actor: ActorHuman}, "a.txt")
	if err != nil {
		t.Fatalf("DeleteFile: %v", err)
	}
	if receipt.Seq != 2 || receipt.Hash == "" {
		t.Fatalf("incomplete receipt: %+v", receipt)
	}
	if exists, err := k.World().ExistsFile("a.txt"); err != nil || exists {
		t.Fatalf("still readable after deletion: %v %v", exists, err)
	}
	if !k.World().IsHidden("a.txt") {
		t.Fatal("the deleted file is not in the hidden area")
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	pair := records[len(records)-1].Pairs[0]
	if pair.Forward.Kind != world.KindRm {
		t.Fatalf("forward = %s, want %s", pair.Forward.Kind, world.KindRm)
	}
	if pair.Inverse.Kind != world.KindRmUndo || pair.Inverse.Path != "a.txt" || len(pair.Inverse.Pre) == 0 {
		t.Fatalf("inverse is not a recoverable rm_undo: %+v", pair.Inverse)
	}
	if _, err := k.Apply(Meta{Actor: ActorHuman}, []world.Op{pair.Inverse}); err != nil {
		t.Fatalf("apply inverse: %v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != "hello" {
		t.Fatalf("content after restore = %q", got)
	}
}
