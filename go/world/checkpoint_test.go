package world

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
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
		t.Fatalf("Records 不该被残行打断：%v", err)
	}
	if len(records) != 2 {
		t.Fatalf("Records 返回 %d 条，期望前缀 2 条", len(records))
	}
	head, err := chain.Head()
	if err != nil {
		t.Fatalf("Head 不该被残行打断：%v", err)
	}
	if head != 2 {
		t.Fatalf("Head = %d，期望前缀最后一条的序号 2", head)
	}
	if err := chain.Verify(); err == nil || !strings.Contains(err.Error(), "残行") {
		t.Fatalf("Verify = %v，期望拒绝残行", err)
	}
	if _, err := chain.Append("ext", []Pair{pair}); err == nil || !strings.Contains(err.Error(), "残行") {
		t.Fatalf("append = %v，期望拒绝残行", err)
	}
}

func TestCheckpointAcceptsValidPairs(t *testing.T) {
	sum := sha256.Sum256([]byte("x"))
	pairs := []Pair{
		{Forward: Op{Kind: KindRm, Path: "a.txt"}, Inverse: Op{Kind: KindRmUndo, Path: "a.txt", Pre: sum[:]}},
		{Forward: Op{Kind: KindMv, Src: "a", Dst: "b"}, Inverse: Op{Kind: KindMv, Src: "b", Dst: "a"}},
		{Forward: Op{Kind: KindCp, Src: "a", Dst: "b"}, Inverse: Op{Kind: KindRedirect, Path: "b"}},
		{Forward: Op{Kind: KindMkdir, Path: "d"}, Inverse: Op{Kind: KindRmdir, Path: "d"}},
		{Forward: Op{Kind: KindSedSubst, Path: "s"}, Inverse: Op{Kind: KindSedRestore, Path: "s"}},
		{Forward: Op{Kind: KindExtEffect, Path: "git push"}, Inverse: Op{Kind: KindExtEffectUndo, Path: "git push"}},
	}
	if err := Checkpoint(pairs); err != nil {
		t.Fatalf("Checkpoint: %v", err)
	}
}

func TestCheckpointRejectsMissingDigest(t *testing.T) {
	pair := Pair{
		Forward: Op{Kind: KindRm, Path: "a.txt"},
		Inverse: Op{Kind: KindRmUndo, Path: "a.txt"},
	}
	err := Checkpoint([]Pair{pair})
	if !errors.Is(err, ErrUnrecoverablePair) {
		t.Fatalf("Checkpoint error = %v, want ErrUnrecoverablePair", err)
	}
}

func TestCheckpointRejectsWrongInverse(t *testing.T) {
	pair := Pair{
		Forward: Op{Kind: KindRm, Path: "a.txt"},
		Inverse: Op{Kind: KindRedirect, Path: "a.txt"},
	}
	err := Checkpoint([]Pair{pair})
	if !errors.Is(err, ErrUnrecoverablePair) {
		t.Fatalf("Checkpoint error = %v, want ErrUnrecoverablePair", err)
	}
}

func TestCheckpointRejectsUnswappedMove(t *testing.T) {
	pair := Pair{
		Forward: Op{Kind: KindMv, Src: "a", Dst: "b"},
		Inverse: Op{Kind: KindMv, Src: "a", Dst: "b"},
	}
	err := Checkpoint([]Pair{pair})
	if !errors.Is(err, ErrUnrecoverablePair) {
		t.Fatalf("Checkpoint error = %v, want ErrUnrecoverablePair", err)
	}
}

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
