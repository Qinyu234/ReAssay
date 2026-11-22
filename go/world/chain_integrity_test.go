package world

// 哈希链与 rm 前像校验和的测试。
//
// 防护边界（先写在前面，免得把「通过」误读成「安全」）：
//   - 哈希链是**无密钥**的。能改 chain.jsonl 的人也能把整条链的 Hash/Prev
//     重算一遍，Verify 会通过。它挡的是「随手改一个字节」和传输/磁盘损坏，
//     不是有意的整链伪造。要挡伪造，哈希必须在进程外被签名或钉住。
//   - 截断尾部得到的是另一条同样自洽的链。Verify 通过是**预期行为**，
//     因为截断和「合法撤销后的链」在文件形状上无法区分。要发现截断，
//     必须把 HeadHash 存在链文件之外再比对。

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

// rewriteChain 把 records 原样写回链文件（测试里模拟外部篡改）。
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

// chainRawLines 读原始行，用来做截断/交换/删行。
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

// 正常追加 3 条：Hash/Prev 串成一条链，Verify 通过，链头拿得到。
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

// 截断尾部 → Verify **通过**。这是接受的，不是漏测：
//
// 撤销本来就是从尾巴开始，撤 2 条会追加一条 KindUndo 记录；而「直接截掉
// 后 2 行」得到的是一条更短但每一条都自洽的链。两者在 chain.jsonl 里无法
// 区分——除非链头被记在文件之外。所以当前实现明确接受截断，防护交给
// HeadHash + 外部钉子（例如会话日志里的 head）。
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
		// 这里失败说明实现把「更短的自洽前缀」误判成了损坏；
		// 但注意：这并不代表截断被防住了，只代表实现更严格。
		t.Fatalf("truncated prefix should still be a valid chain: %v", err)
	}
	newHead, ok, err := chain.HeadHash()
	if err != nil || !ok {
		t.Fatalf("head after truncate: ok=%v err=%v", ok, err)
	}
	if newHead == oldHead {
		t.Fatal("truncation did not change the head hash; test setup is wrong")
	}

	// 全部截光也是一条合法（空）链。
	writeChainRaw(t, chain, nil)
	if err := chain.Verify(); err != nil {
		t.Fatalf("empty chain: %v", err)
	}
	if _, ok, err := chain.HeadHash(); err != nil || ok {
		t.Fatalf("empty chain head: ok=%v err=%v", ok, err)
	}
}

// 改写某条记录的 Inverse.Content → Verify 失败（摘要对不上）。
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

// 交换两条记录 → Verify 失败（Seq 与 Prev 都会对不上）。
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

// 删掉中间一条 → Verify 失败（Seq 出现空洞、后续 Prev 也断）。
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

// 只改 Hash 字段（不重算）→ Verify 失败：Hash 不参与自己的摘要，
// 改了它只会让「记录值」与「重算值」分家。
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

// rm 的逆元带着隐藏前像的摘要；hidden 里的字节被换掉时，撤销必须拒绝，
// 且一个字节都不许写进世界。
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

	// 不许写入：文件仍然不可见，hidden 里仍是攻击者的字节，链上也没有
	// 多出一条 undo 记录。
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

// 摘要对得上时撤销照常工作。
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

// 迁移方案 (A)：旧格式（没有 Hash）的链整体拒绝，且 Append 不会改写它。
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

// 摘要输入必须覆盖 Record 的每一个字段（Hash 自己除外）。以后给 Record
// 加字段却忘了加进 recordDigestInput，这个测试会红。
func TestDigestInputCoversEveryRecordField(t *testing.T) {
	record := Record{
		Seq:   7,
		At:    time.Date(2026, 11, 21, 4, 0, 0, 0, time.UTC),
		Cmd:   "echo hi > a.txt",
		Pairs: []Pair{{Forward: Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("hi\n")}}},
		Group: "g1",
		Stage: 2,
		Call:  "call_1",
		Kind:  KindUndo,
		Actor: "model",
		Owner: "run_7",
		Stamp: "0000019000000000-0000000001-node",
		Prev:  strings.Repeat("a", 64),
		Hash:  strings.Repeat("b", 64),
	}
	recordJSON, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	inputJSON, err := json.Marshal(recordDigestInput{
		Seq: record.Seq, At: record.At, Cmd: record.Cmd, Pairs: record.Pairs,
		Group: record.Group, Stage: record.Stage, Call: record.Call, Kind: record.Kind,
		Actor: record.Actor, Owner: record.Owner, Stamp: record.Stamp, Prev: record.Prev,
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

// 这个测试不是在要求「伪造应当通过」，而是把已知边界钉在测试里：
// 哈希链没有密钥，能改文件的人可以把所有 Hash/Prev 重算一遍，Verify
// 看不出区别。防护必须来自链外的签名或钉子，不能指望 Verify。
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
