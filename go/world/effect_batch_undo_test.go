package world

import (
	"strings"
	"testing"
)

func TestUndoBatchRollsBackBeforeEffect(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}

	effectPair, err := EffectPair(Effect{
		Tier: 1, Resource: "git", Identity: "head-old",
		Before: "head-old", After: "head-new",
		Compensation: "git -C . reset --hard head-old",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("git commit -m two", []Pair{effectPair}); err != nil {
		t.Fatal(err)
	}
	writePair, err := applyOpPair(w, Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("after\n")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("write a.txt", []Pair{writePair}); err != nil {
		t.Fatal(err)
	}
	before, err := w.Read("a.txt")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := chain.UndoN(w, 2); err == nil {
		t.Fatal("undoing two records hit an effect record without reporting an error")
	} else if !strings.Contains(err.Error(), "git -C . reset --hard head-old") {
		t.Fatalf("rejection message does not provide the compensation command:\n%s", err)
	}
	after, err := w.Read("a.txt")
	if err != nil {
		t.Fatalf("cannot read a.txt after rollback: %v", err)
	}
	if after != before {
		t.Fatalf("a.txt after rollback = %q, want %q", after, before)
	}
	if head, err := chain.Head(); err != nil || head != 2 {
		t.Fatalf("the failed undo appended to the chain: head = %d, %v", head, err)
	}
}
