package kernel

import "testing"

func TestReconcileCreatesBaselineOnly(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v1"), ""); err != nil {
		t.Fatal(err)
	}
	res, err := k.Reconcile(Meta{Actor: ActorExternal})
	if err != nil {
		t.Fatalf("Reconcile: %v", err)
	}
	if !res.Created {
		t.Fatal("the first reconcile should create a baseline")
	}
	if res.Seq != 0 || res.Pairs != 0 {
		t.Fatalf("creating a baseline must not write the chain: seq=%d pairs=%d", res.Seq, res.Pairs)
	}
	if res.Time == 0 {
		t.Fatal("baseline time must not be 0")
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("the chain should contain only the save record, actual %d", len(records))
	}
}
