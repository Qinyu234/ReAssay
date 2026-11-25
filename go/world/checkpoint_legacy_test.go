package world

import (
	"encoding/json"
	"testing"
)

func TestLegacyRecordWithoutTraceStillVerifies(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	record := Record{
		Seq:   1,
		Cmd:   "write a.txt",
		Pairs: []Pair{{Forward: Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("a")}}},
	}
	hash, err := record.digest()
	if err != nil {
		t.Fatal(err)
	}
	record.Hash = hash
	line, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	writeChainRaw(t, chain, []string{string(line)})
	if err := chain.Verify(); err != nil {
		t.Fatalf("verify legacy record: %v", err)
	}
	if _, err := chain.Append("write b.txt", nil); err != nil {
		t.Fatalf("append after legacy record: %v", err)
	}
}
