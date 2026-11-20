package world

// Call 是模型那一次工具调用的身份。它必须进摘要（改了就 Verify 不过），
// 但空 call 必须和改动前逐字节相同，旧记录的 Hash 才不会变。

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// 带 call 追加后重新打开链：Call 还在，Verify 通过。
func TestChainKeepsCallAcrossReopen(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	pair, err := applyOpPair(w, Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("hi\n")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("echo hi > a.txt", "call_1", "g1", 1, []Pair{pair}); err != nil {
		t.Fatalf("append: %v", err)
	}

	reopened, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	tail, ok, err := reopened.Tail()
	if err != nil || !ok {
		t.Fatalf("tail: ok=%v err=%v", ok, err)
	}
	if tail.Call != "call_1" {
		t.Fatalf("重新打开后 call = %q, want call_1", tail.Call)
	}
	if err := reopened.Verify(); err != nil {
		t.Fatalf("verify: %v", err)
	}
}

// 手改 JSONL 里的 call 值：摘要对不上，Verify 失败。
func TestVerifyRejectsEditedCall(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	pair, err := applyOpPair(w, Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("hi\n")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("echo hi > a.txt", "call_1", "g1", 1, []Pair{pair}); err != nil {
		t.Fatalf("append: %v", err)
	}

	lines := chainRawLines(t, chain)
	if len(lines) != 1 {
		t.Fatalf("链行数 = %d, want 1", len(lines))
	}
	edited := strings.Replace(lines[0], `"call":"call_1"`, `"call":"call_2"`, 1)
	if edited == lines[0] {
		t.Fatal("测试没改到 call 字段")
	}
	writeChainRaw(t, chain, []string{edited})

	if err := chain.Verify(); err == nil {
		t.Fatal("改了 call 之后 Verify 仍然通过")
	}
}

// 空 call 的记录 marshal 后不含 "call" 键：旧格式逐字节兼容。
func TestEmptyCallKeepsLegacyBytes(t *testing.T) {
	record := Record{
		Seq:   1,
		At:    time.Date(2026, 11, 21, 4, 0, 0, 0, time.UTC),
		Cmd:   "echo hi",
		Group: "g1",
		Stage: 1,
		Hash:  strings.Repeat("a", 64),
	}
	line, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"seq":1,"at":"2026-11-21T04:00:00Z","cmd":"echo hi","pairs":null,"group":"g1","stage":1,"hash":"` +
		strings.Repeat("a", 64) + `"}`
	if string(line) != want {
		t.Fatalf("空 call 的记录字节变了：\n got %s\nwant %s", line, want)
	}
	if bytes.Contains(line, []byte(`"call"`)) {
		t.Fatalf("空 call 的记录不该含 call 键：%s", line)
	}

	// 摘要输入同样不能凭空多出 call：否则空 call 的 Hash 也会变。
	input, err := json.Marshal(recordDigestInput{
		Seq: record.Seq, At: record.At, Cmd: record.Cmd, Pairs: record.Pairs,
		Group: record.Group, Stage: record.Stage,
	})
	if err != nil {
		t.Fatal(err)
	}
	wantInput := `{"seq":1,"at":"2026-11-21T04:00:00Z","cmd":"echo hi","pairs":null,"group":"g1","stage":1}`
	if string(input) != wantInput {
		t.Fatalf("空 call 的摘要输入变了：\n got %s\nwant %s", input, wantInput)
	}

	// 真实的 Append 路径（空 call）也不能写出 call 键。
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("echo hi > a.txt", nil); err != nil {
		t.Fatalf("append: %v", err)
	}
	appended := chainRawLines(t, chain)
	if len(appended) != 1 {
		t.Fatalf("链行数 = %d, want 1", len(appended))
	}
	if bytes.Contains([]byte(appended[0]), []byte(`"call"`)) {
		t.Fatalf("Append 写出的旧格式记录含 call 键：%s", appended[0])
	}
}
