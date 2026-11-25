package world

import "testing"

func TestVerifyAcceptsTailTruncation(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	appendWrite(t, w, chain, "b.txt", "b", "g1")
	appendWrite(t, w, chain, "c.txt", "c", "g2")

	oldHead, ok, err := chain.HeadHash()
	if err != nil || !ok {
		t.Fatalf("head before truncate: ok=%v err=%v", ok, err)
	}

	lines := chainRawLines(t, chain)
	writeChainRaw(t, chain, lines[:2])

	if err := chain.Verify(); err != nil {
		t.Fatalf("truncated prefix should still be a valid chain: %v", err)
	}
	newHead, ok, err := chain.HeadHash()
	if err != nil || !ok {
		t.Fatalf("head after truncate: ok=%v err=%v", ok, err)
	}
	if newHead == oldHead {
		t.Fatal("truncation did not change the head hash; test setup is wrong")
	}

	writeChainRaw(t, chain, nil)
	if err := chain.Verify(); err != nil {
		t.Fatalf("empty chain: %v", err)
	}
	if _, ok, err := chain.HeadHash(); err != nil || ok {
		t.Fatalf("empty chain head: ok=%v err=%v", ok, err)
	}
}
