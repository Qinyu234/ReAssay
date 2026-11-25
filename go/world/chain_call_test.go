package world

import "testing"

func TestChainKeepsCallAcrossReopen(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	pair, err := applyOpPair(w, Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("hi\n")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("echo hi > a.txt", "call_1", "g1", 1, []Pair{pair}); err != nil {
		t.Fatalf("append: %v", err)
	}

	reopened, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	tail, ok, err := reopened.Tail()
	if err != nil || !ok {
		t.Fatalf("tail: ok=%v err=%v", ok, err)
	}
	if tail.Call != "call_1" {
		t.Fatalf("call after reopen = %q, want call_1", tail.Call)
	}
	if err := reopened.Verify(); err != nil {
		t.Fatalf("verify: %v", err)
	}
}
