package world

import (
	"strings"
	"testing"
)

func TestVerifyRejectsEditedHashField(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")

	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	records[0].Hash = strings.Repeat("0", 64)
	rewriteChain(t, chain, records)

	if err := chain.Verify(); err == nil {
		t.Fatal("verify accepted a record with an edited hash")
	}
}
