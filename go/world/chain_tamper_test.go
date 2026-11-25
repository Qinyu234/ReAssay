package world

import "testing"

func TestVerifyRejectsSwappedRecords(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	appendWrite(t, w, chain, "b.txt", "b", "g1")
	appendWrite(t, w, chain, "c.txt", "c", "g2")

	lines := chainRawLines(t, chain)
	lines[0], lines[1] = lines[1], lines[0]
	writeChainRaw(t, chain, lines)

	if err := chain.Verify(); err == nil {
		t.Fatal("verify accepted swapped records")
	}
}

func TestVerifyRejectsDeletedMiddleRecord(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	appendWrite(t, w, chain, "b.txt", "b", "g1")
	appendWrite(t, w, chain, "c.txt", "c", "g2")

	lines := chainRawLines(t, chain)
	writeChainRaw(t, chain, []string{lines[0], lines[2]})

	if err := chain.Verify(); err == nil {
		t.Fatal("verify accepted a chain with a missing middle record")
	}
}
