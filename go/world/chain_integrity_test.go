package world

import "testing"

func TestVerifyAcceptsThreeAppends(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	appendWrite(t, w, chain, "b.txt", "b", "g1")
	appendWrite(t, w, chain, "c.txt", "c", "g2")

	if err := chain.Verify(); err != nil {
		t.Fatalf("verify: %v", err)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 {
		t.Fatalf("records = %d, want 3", len(records))
	}
	if records[0].Prev != "" {
		t.Fatalf("first prev = %q, want empty", records[0].Prev)
	}
	for index, record := range records {
		if record.Seq != int64(index+1) {
			t.Fatalf("seq[%d] = %d", index, record.Seq)
		}
		if len(record.Hash) != 64 {
			t.Fatalf("hash[%d] = %q", index, record.Hash)
		}
		if index > 0 && record.Prev != records[index-1].Hash {
			t.Fatalf("prev[%d] does not point at previous hash", index)
		}
	}
	head, ok, err := chain.HeadHash()
	if err != nil || !ok {
		t.Fatalf("head hash: ok=%v err=%v", ok, err)
	}
	if head != records[len(records)-1].Hash {
		t.Fatalf("HeadHash = %q, want %q", head, records[len(records)-1].Hash)
	}
	if seq, err := chain.Head(); err != nil || seq != 3 {
		t.Fatalf("Head = %d, %v", seq, err)
	}
}
