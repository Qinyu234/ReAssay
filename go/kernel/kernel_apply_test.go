package kernel

import (
	"errors"
	"testing"

	"reassay/world"
)

func TestApplyRollsBackWholeGroup(t *testing.T) {
	k := openK(t)
	ops := []world.Op{
		{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("one")},
		{Kind: world.KindSplice, Path: "a.txt", Off: 999, Drop: 1, Content: []byte("x")},
	}
	if _, err := k.Apply(Meta{Actor: ActorModel}, ops); err == nil {
		t.Fatal("an out-of-bounds splice should fail")
	}
	if _, err := k.World().ReadBytes("a.txt"); err == nil {
		t.Fatal("a.txt must not exist after rollback")
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("a failed group must not enter the chain, but there are %d records", len(records))
	}
	if _, interrupted, err := k.Interrupted(); err != nil {
		t.Fatal(err)
	} else if interrupted {
		t.Fatal("a successful rollback must not leave an interruption marker")
	}
}

func TestApplyRefusesAnonymousChange(t *testing.T) {
	k := openK(t)
	_, err := k.Apply(Meta{}, []world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("x")}})
	if !errors.Is(err, ErrNoActor) {
		t.Fatalf("an anonymous change should be rejected, got %v", err)
	}
}
