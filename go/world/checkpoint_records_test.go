package world

import (
	"os"
	"strings"
	"testing"
)

func TestRecordsIgnoresPartialTrailingLine(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	pair := Pair{Forward: Op{Kind: KindExtEffect, Path: "git push"}, Inverse: Op{Kind: KindExtEffectUndo, Path: "git push"}}
	for index := 0; index < 2; index++ {
		if _, err := chain.Append("ext", []Pair{pair}); err != nil {
			t.Fatal(err)
		}
	}
	f, err := os.OpenFile(chain.Path(), os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(`{"seq":3,"cmd":"half`); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	records, err := chain.Records()
	if err != nil {
		t.Fatalf("Records should not be disrupted by a partial line: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("Records returned %d, want the 2 prefix records", len(records))
	}
	head, err := chain.Head()
	if err != nil {
		t.Fatalf("Head should not be disrupted by a partial line: %v", err)
	}
	if head != 2 {
		t.Fatalf("Head = %d, want 2, the seq of the last prefix record", head)
	}
	if err := chain.Verify(); err == nil || !strings.Contains(err.Error(), "incomplete trailing line") {
		t.Fatalf("Verify = %v, want rejection of the partial line", err)
	}
	if _, err := chain.Append("ext", []Pair{pair}); err == nil || !strings.Contains(err.Error(), "incomplete trailing line") {
		t.Fatalf("append = %v, want rejection of the partial line", err)
	}
}
