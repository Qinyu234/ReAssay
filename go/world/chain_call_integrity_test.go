package world

import (
	"strings"
	"testing"
)

func TestVerifyRejectsEditedCall(t *testing.T) {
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

	lines := chainRawLines(t, chain)
	if len(lines) != 1 {
		t.Fatalf("chain line count = %d, want 1", len(lines))
	}
	edited := strings.Replace(lines[0], `"call":"call_1"`, `"call":"call_2"`, 1)
	if edited == lines[0] {
		t.Fatal("the test did not modify the call field")
	}
	writeChainRaw(t, chain, []string{edited})

	if err := chain.Verify(); err == nil {
		t.Fatal("Verify still passes after tampering with call")
	}
}
