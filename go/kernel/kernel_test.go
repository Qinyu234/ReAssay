package kernel

import (
	"testing"

	"reassay/hlc"
	"reassay/world"
)

func openK(t *testing.T) *K {
	t.Helper()
	k, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return k
}

func TestApplyWritesAttributedRecord(t *testing.T) {
	k := openK(t)
	receipt, err := k.Apply(Meta{Actor: ActorHuman, Cmd: "echo hi > a.txt"},
		[]world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("hi\n")}})
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if receipt.Seq != 1 {
		t.Fatalf("seq = %d, want 1", receipt.Seq)
	}
	if receipt.Stamp == "" {
		t.Fatal("receipt has no logical stamp")
	}
	if got := mustRead(t, k, "a.txt"); got != "hi\n" {
		t.Fatalf("content = %q", got)
	}

	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("%d records on the chain, want 1", len(records))
	}
	record := records[0]
	if record.Actor != string(ActorHuman) {
		t.Fatalf("actor = %q", record.Actor)
	}
	if record.Stamp != receipt.Stamp {
		t.Fatalf("receipt stamp %q does not match record stamp %q", receipt.Stamp, record.Stamp)
	}
	if _, err := hlc.ParseStamp(record.Stamp); err != nil {
		t.Fatalf("stamp is not a valid format: %v", err)
	}
}
