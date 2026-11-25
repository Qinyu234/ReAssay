package kernel

import (
	"testing"

	"reassay/world"
)

func TestWriteFileUsesMinimalSplice(t *testing.T) {
	k := openK(t)
	base := []byte("hello world\n")
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", base, ""); err != nil {
		t.Fatal(err)
	}
	next := []byte("hello brave world\n")
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", next, Digest(base)); err != nil {
		t.Fatal(err)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	last := records[len(records)-1]
	if got := last.Pairs[0].Forward.Kind; got != world.KindSplice {
		t.Fatalf("save used %s, want %s", got, world.KindSplice)
	}
	if got := mustRead(t, k, "a.txt"); got != string(next) {
		t.Fatalf("content = %q", got)
	}
}

func TestWriteFileNoOpProducesNoRecord(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("same"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("same"), Digest([]byte("same"))); err != nil {
		t.Fatal(err)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("no change, but there are %d records", len(records))
	}
}
