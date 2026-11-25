package world

import (
	"strings"
	"testing"
)

func TestUnkeyedChainCanBeRecomputedByAttacker(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		appendWrite(t, w, chain, name, strings.TrimSuffix(name, ".txt"), "g1")
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	records[1].Pairs[0].Inverse.Path = "somewhere-else.txt"

	prev := ""
	for index := range records {
		records[index].Prev = prev
		hash, err := records[index].digest()
		if err != nil {
			t.Fatal(err)
		}
		records[index].Hash = hash
		prev = hash
	}
	rewriteChain(t, chain, records)

	if err := chain.Verify(); err != nil {
		t.Fatalf("recomputed chain should verify (this documents the boundary): %v", err)
	}
}
