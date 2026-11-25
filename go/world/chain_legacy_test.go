package world

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"
)

func TestLegacyChainWithoutHashesIsRejected(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := json.Marshal(Record{
		Seq: 1, At: time.Now(), Cmd: "write a.txt",
		Pairs: []Pair{{Forward: Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("a")}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(chain.Path(), append(legacy, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(chain.Path())
	if err != nil {
		t.Fatal(err)
	}

	if _, err := chain.Records(); !errors.Is(err, ErrLegacyChain) {
		t.Fatalf("Records error = %v, want ErrLegacyChain", err)
	}
	if err := chain.Verify(); !errors.Is(err, ErrLegacyChain) {
		t.Fatalf("Verify error = %v, want ErrLegacyChain", err)
	}
	if _, err := chain.Append("write b.txt", nil); !errors.Is(err, ErrLegacyChain) {
		t.Fatalf("Append error = %v, want ErrLegacyChain", err)
	}
	after, err := os.ReadFile(chain.Path())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("Append modified a legacy chain")
	}
}
