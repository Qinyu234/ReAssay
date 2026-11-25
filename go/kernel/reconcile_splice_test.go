package kernel

import (
	"os"
	"testing"

	"reassay/world"
)

func TestReconcileRecordsExternalSplice(t *testing.T) {
	k := openK(t)
	prior := []byte("hello world\n")
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", prior, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := k.Reconcile(Meta{Actor: ActorExternal}); err != nil {
		t.Fatal(err)
	}

	next := []byte("hello brave world\n")
	if err := os.WriteFile(hostPath(k, "a.txt"), next, 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := k.Reconcile(Meta{Actor: ActorExternal})
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if res.Created || res.Pairs != 1 || res.Changed != 1 || res.Added != 0 || res.Removed != 0 {
		t.Fatalf("reconcile result = %+v", res)
	}
	if res.Seq == 0 || res.Hash == "" {
		t.Fatalf("reconciling should write one record: %+v", res)
	}

	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	last := records[len(records)-1]
	if last.Actor != string(ActorExternal) {
		t.Fatalf("actor = %q, want %q", last.Actor, ActorExternal)
	}
	if last.Stamp == "" {
		t.Fatal("reconcile record has no logical stamp")
	}
	if got := last.Pairs[0].Forward.Kind; got != world.KindSplice {
		t.Fatalf("forward instruction = %s, want %s", got, world.KindSplice)
	}

	if _, err := k.Chain().Undo(k.World()); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != string(prior) {
		t.Fatalf("content after undo = %q, want %q", got, prior)
	}
}
