package world

// 一条链记录不受「行长」限制。
//
// 这不是洁癖：一次 `npm install` 新增一万个文件就是一条十几 MB 的记录。以前的
// 实现用 bufio.Scanner 读行，上限 16 MiB，超了以后整条链从此刻读不出来——
// 而 Append、Undo、Verify、上下文推导全都先调 Records()，等于「装个依赖把工程
// 锁死」，连打开都打不开。上限只能去掉（流式解析），不能换成更大的常数。

import (
	"bytes"
	"os"
	"testing"
)

func TestChainReadsRecordLargerThanAnyLineLimit(t *testing.T) {
	dir := t.TempDir()
	chain, err := OpenChain(dir)
	if err != nil {
		t.Fatalf("开链：%v", err)
	}

	// 17 MiB 正好越过旧实现的 16 MiB 行上限；内容故意是压缩率极高的重复字节，
	// 所以这条用例的瓶颈是 JSON/base64 与解析，不是磁盘。
	content := bytes.Repeat([]byte("x"), 17<<20)
	pair := Pair{
		Forward: Op{Kind: KindRedirect, Path: "node_modules/pkg/index.js", Content: content},
		Inverse: Op{Kind: KindUnlink, Path: "node_modules/pkg/index.js"},
	}
	if _, err := chain.Append("npm install", []Pair{pair}); err != nil {
		t.Fatalf("写一条大记录：%v", err)
	}

	info, err := os.Stat(chain.Path())
	if err != nil {
		t.Fatalf("看链文件：%v", err)
	}
	if info.Size() <= 16<<20 {
		t.Fatalf("链只有 %d 字节，这条用例没越过旧上限，等于没验", info.Size())
	}

	records, err := chain.Records()
	if err != nil {
		t.Fatalf("读回大记录失败（这正是旧实现会死的地方）：%v", err)
	}
	if len(records) != 1 {
		t.Fatalf("读到 %d 条记录，期望 1 条", len(records))
	}
	if got := len(records[0].Pairs[0].Forward.Content); got != len(content) {
		t.Fatalf("内容读回 %d 字节，写入 %d 字节", got, len(content))
	}
	if err := chain.Verify(); err != nil {
		t.Fatalf("大记录让校验失败：%v", err)
	}

	// 追加应该接在后面，而不是从头重写或失败。
	if _, err := chain.Append("echo done > done.txt", nil); err != nil {
		t.Fatalf("大记录之后追加失败：%v", err)
	}
	if records, err = chain.Records(); err != nil || len(records) != 2 {
		t.Fatalf("追加后读到 %d 条（err=%v），期望 2 条", len(records), err)
	}
}
