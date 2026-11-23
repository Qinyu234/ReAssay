package world

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func rewriteChain(t *testing.T, chain *Chain, records []Record) {
	t.Helper()
	var buffer strings.Builder
	for _, record := range records {
		line, err := json.Marshal(record)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		buffer.Write(line)
		buffer.WriteByte('\n')
	}
	if err := os.WriteFile(chain.Path(), []byte(buffer.String()), 0o644); err != nil {
		t.Fatalf("rewrite chain: %v", err)
	}
}

func chainRawLines(t *testing.T, chain *Chain) []string {
	t.Helper()
	raw, err := os.ReadFile(chain.Path())
	if err != nil {
		t.Fatalf("read chain: %v", err)
	}
	text := strings.TrimSuffix(string(raw), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

func writeChainRaw(t *testing.T, chain *Chain, lines []string) {
	t.Helper()
	content := ""
	if len(lines) > 0 {
		content = strings.Join(lines, "\n") + "\n"
	}
	if err := os.WriteFile(chain.Path(), []byte(content), 0o644); err != nil {
		t.Fatalf("write chain: %v", err)
	}
}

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

func TestVerifyRejectsInverseRewrite(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		if err := w.WriteBytes(name, []byte("old-"+name+"\n")); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		pair, err := applyOpPair(w, Op{Kind: KindRedirect, Path: name, Content: []byte("new-" + name + "\n")})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := chain.Append("write "+name, []Pair{pair}); err != nil {
			t.Fatal(err)
		}
	}
	if err := chain.Verify(); err != nil {
		t.Fatalf("setup chain should verify: %v", err)
	}

	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records[1].Pairs) == 0 || len(records[1].Pairs[0].Inverse.Content) == 0 {
		t.Fatal("test setup needs an inverse with content")
	}
	records[1].Pairs[0].Inverse.Content = []byte("attacker-bytes\n")
	rewriteChain(t, chain, records)

	if err := chain.Verify(); err == nil {
		t.Fatal("verify accepted a rewritten inverse")
	} else if !strings.Contains(err.Error(), "hash") {
		t.Fatalf("unexpected error: %v", err)
	}
}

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

func TestRmUndoRejectsTamperedHiddenPreImage(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a.txt", []byte("original\n")); err != nil {
		t.Fatal(err)
	}
	pair, err := applyOpPair(w, Op{Kind: KindRm, Path: "a.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pair.Inverse.Pre, func() []byte { sum := sha256.Sum256([]byte("original\n")); return sum[:] }()) {
		t.Fatalf("rm inverse pre = %x, want sha256(original)", pair.Inverse.Pre)
	}
	if _, err := chain.Append("rm a.txt", []Pair{pair}); err != nil {
		t.Fatal(err)
	}

	hidden := filepath.Join(w.State(), "hidden", "a.txt")
	if err := os.WriteFile(hidden, []byte("attacker-bytes\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := chain.Undo(w); err == nil {
		t.Fatal("undo accepted a tampered hidden pre-image")
	} else if !errors.Is(err, ErrHiddenDigestMismatch) {
		t.Fatalf("undo error = %v, want ErrHiddenDigestMismatch", err)
	}

	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("rm_undo wrote the discarded bytes back into the world")
	}
	got, err := os.ReadFile(hidden)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "attacker-bytes\n" {
		t.Fatalf("hidden bytes changed: %q", got)
	}
	if records, err := chain.Records(); err != nil || len(records) != 1 {
		t.Fatalf("chain should still have 1 record: %d, %v", len(records), err)
	}
}

func TestRmUndoRestoresMatchingPreImage(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a.txt", []byte("original\n")); err != nil {
		t.Fatal(err)
	}
	pair, err := applyOpPair(w, Op{Kind: KindRm, Path: "a.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("rm a.txt", []Pair{pair}); err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	got, err := w.Read("a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if got != "original\n" {
		t.Fatalf("restored %q", got)
	}
	if err := chain.Verify(); err != nil {
		t.Fatalf("verify after undo: %v", err)
	}
}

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

func TestDigestInputCoversEveryRecordField(t *testing.T) {
	record := Record{
		Seq:     7,
		At:      time.Date(2026, 11, 21, 4, 0, 0, 0, time.UTC),
		Cmd:     "echo hi > a.txt",
		Pairs:   []Pair{{Forward: Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("hi\n")}}},
		Group:   "g1",
		Stage:   2,
		Call:    "call_1",
		Kind:    KindUndo,
		Actor:   "model",
		Owner:   "run_7",
		Stamp:   "0000019000000000-0000000001-node",
		Prev:    strings.Repeat("a", 64),
		Hash:    strings.Repeat("b", 64),
		TraceID: "4bf92f3577b34da6a3ce929d0e0e4736",
		SpanID:  "00f067aa0ba902b7",
	}
	recordJSON, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	inputJSON, err := json.Marshal(recordDigestInput{
		Seq: record.Seq, At: record.At, Cmd: record.Cmd, Pairs: record.Pairs,
		Group: record.Group, Stage: record.Stage, Call: record.Call, Kind: record.Kind,
		Actor: record.Actor, Owner: record.Owner, Stamp: record.Stamp, Prev: record.Prev,
		TraceID: record.TraceID, SpanID: record.SpanID,
	})
	if err != nil {
		t.Fatal(err)
	}

	keysOf := func(raw []byte) map[string]bool {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}
		out := make(map[string]bool, len(fields))
		for key := range fields {
			out[key] = true
		}
		return out
	}
	recordKeys := keysOf(recordJSON)
	inputKeys := keysOf(inputJSON)

	delete(recordKeys, "hash")
	if len(recordKeys) != len(inputKeys) {
		t.Fatalf("digest input keys %v do not match record keys %v", inputKeys, recordKeys)
	}
	for key := range recordKeys {
		if !inputKeys[key] {
			t.Fatalf("digest input is missing record field %q (keys %v)", key, inputKeys)
		}
	}
	if inputKeys["hash"] {
		t.Fatal("digest input must not contain the hash field")
	}
}

func TestUnkeyedChainCanBeRecomputedByAttacker(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		appendWrite(t, w, chain, name, strings.TrimSuffix(name, ".txt"), "g1")
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	records[1].Pairs[0].Inverse.Path = "somewhere-else.txt"

	prev := ""
	for index := range records {
		records[index].Prev = prev
		hash, err := records[index].digest()
		if err != nil {
			t.Fatal(err)
		}
		records[index].Hash = hash
		prev = hash
	}
	rewriteChain(t, chain, records)

	if err := chain.Verify(); err != nil {
		t.Fatalf("recomputed chain should verify (this documents the boundary): %v", err)
	}
}
