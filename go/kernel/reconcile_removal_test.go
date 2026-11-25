package kernel

import (
	"os"
	"testing"

	"reassay/world"
)

func TestReconcileRecordsRemoval(t *testing.T) {
	k := openK(t)
	prior := []byte("keep me\n")
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", prior, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := k.Reconcile(Meta{Actor: ActorExternal}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(hostPath(k, "a.txt")); err != nil {
		t.Fatal(err)
	}
	res, err := k.Reconcile(Meta{Actor: ActorExternal})
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if res.Removed != 1 || res.Pairs != 1 {
		t.Fatalf("reconcile result = %+v", res)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	last := records[len(records)-1]
	if got := last.Pairs[0].Forward.Kind; got != world.KindRm {
		t.Fatalf("forward instruction = %s, want %s", got, world.KindRm)
	}
	if _, pending, err := k.Interrupted(); err != nil {
		t.Fatal(err)
	} else if pending {
		t.Fatal("a successful reconcile must not leave an interruption marker")
	}
	if _, err := k.Chain().Undo(k.World()); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != string(prior) {
		t.Fatalf("content after undo = %q, want %q", got, prior)
	}
}
