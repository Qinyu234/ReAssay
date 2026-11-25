package world

import (
	"bytes"
	"os"
	"testing"
)

func TestChainReadsRecordLargerThanAnyLineLimit(t *testing.T) {
	dir := t.TempDir()
	chain, err := OpenChain(dir)
	if err != nil {
		t.Fatalf("open chain: %v", err)
	}

	content := bytes.Repeat([]byte("x"), 17<<20)
	pair := Pair{
		Forward: Op{Kind: KindRedirect, Path: "node_modules/pkg/index.js", Content: content},
		Inverse: Op{Kind: KindUnlink, Path: "node_modules/pkg/index.js"},
	}
	if _, err := chain.Append("npm install", []Pair{pair}); err != nil {
		t.Fatalf("write one big record: %v", err)
	}

	info, err := os.Stat(chain.Path())
	if err != nil {
		t.Fatalf("stat chain file: %v", err)
	}
	if info.Size() <= 16<<20 {
		t.Fatalf("chain is only %d bytes; this case does not exceed the old limit, so it verifies nothing", info.Size())
	}

	records, err := chain.Records()
	if err != nil {
		t.Fatalf("reading back the big record failed (this is where the old implementation died): %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("read %d records, want 1", len(records))
	}
	if got := len(records[0].Pairs[0].Forward.Content); got != len(content) {
		t.Fatalf("read back %d content bytes, wrote %d bytes", got, len(content))
	}
	if err := chain.Verify(); err != nil {
		t.Fatalf("the big record made verification fail: %v", err)
	}

	if _, err := chain.Append("echo done > done.txt", nil); err != nil {
		t.Fatalf("append after the big record failed: %v", err)
	}
	if records, err = chain.Records(); err != nil || len(records) != 2 {
		t.Fatalf("read %d records after append (err=%v), want 2", len(records), err)
	}
}
