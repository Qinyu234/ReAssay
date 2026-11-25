package kernel

import (
	"testing"

	"reassay/hlc"
	"reassay/world"
)

func TestStampsIncrease(t *testing.T) {
	k := openK(t)
	first, err := k.Apply(Meta{Actor: ActorModel}, []world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("1")}})
	if err != nil {
		t.Fatal(err)
	}
	second, err := k.Apply(Meta{Actor: ActorModel}, []world.Op{{Kind: world.KindRedirect, Path: "b.txt", Content: []byte("2")}})
	if err != nil {
		t.Fatal(err)
	}
	a, err := hlc.ParseStamp(first.Stamp)
	if err != nil {
		t.Fatal(err)
	}
	b, err := hlc.ParseStamp(second.Stamp)
	if err != nil {
		t.Fatal(err)
	}
	if hlc.Compare(a, b) >= 0 {
		t.Fatalf("the second stamp is not greater: %s >= %s", a, b)
	}
}

func TestNodeIDIsStable(t *testing.T) {
	root := t.TempDir()
	first, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Apply(Meta{Actor: ActorHuman}, []world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("x")}}); err != nil {
		t.Fatal(err)
	}
	records, err := second.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	nodeOf := func(stamp string) string {
		s, err := hlc.ParseStamp(stamp)
		if err != nil {
			t.Fatal(err)
		}
		return s.Node
	}
	if got, want := nodeOf(records[0].Stamp), nodeOf(mustStamp(t, first)); got != want {
		t.Fatalf("opening twice produced different nodes: %q vs %q", got, want)
	}
}
