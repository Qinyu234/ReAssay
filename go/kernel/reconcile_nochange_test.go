package kernel

import (
	"errors"
	"testing"
)

func TestReconcileNoChangeWritesNoRecord(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("same"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := k.Reconcile(Meta{Actor: ActorExternal}); err != nil {
		t.Fatal(err)
	}
	before, err := k.Chain().Head()
	if err != nil {
		t.Fatal(err)
	}
	res, err := k.Reconcile(Meta{Actor: ActorExternal})
	if err != nil {
		t.Fatal(err)
	}
	if res.Created || res.Pairs != 0 || res.Seq != 0 {
		t.Fatalf("recorded a change despite no modification: %+v", res)
	}
	after, err := k.Chain().Head()
	if err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("chain head changed from %d to %d despite no modification", before, after)
	}
}

func TestReconcileRefusesAnonymous(t *testing.T) {
	k := openK(t)
	if _, err := k.Reconcile(Meta{}); !errors.Is(err, ErrNoActor) {
		t.Fatalf("anonymous reconcile should be rejected, got %v", err)
	}
}
