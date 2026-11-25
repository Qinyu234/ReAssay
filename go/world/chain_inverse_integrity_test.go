package world

import (
	"strings"
	"testing"
)

func TestVerifyRejectsInverseRewrite(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		if err := w.WriteBytes(name, []byte("old-"+name+"\n")); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		pair, err := applyOpPair(w, Op{Kind: KindRedirect, Path: name, Content: []byte("new-" + name + "\n")})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := chain.Append("write "+name, []Pair{pair}); err != nil {
			t.Fatal(err)
		}
	}
	if err := chain.Verify(); err != nil {
		t.Fatalf("setup chain should verify: %v", err)
	}

	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records[1].Pairs) == 0 || len(records[1].Pairs[0].Inverse.Content) == 0 {
		t.Fatal("test setup needs an inverse with content")
	}
	records[1].Pairs[0].Inverse.Content = []byte("attacker-bytes\n")
	rewriteChain(t, chain, records)

	if err := chain.Verify(); err == nil {
		t.Fatal("verify accepted a rewritten inverse")
	} else if !strings.Contains(err.Error(), "hash") {
		t.Fatalf("unexpected error: %v", err)
	}
}
