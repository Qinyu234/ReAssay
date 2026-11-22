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
		t.Fatalf("开链：%v", err)
	}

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

	if _, err := chain.Append("echo done > done.txt", nil); err != nil {
		t.Fatalf("大记录之后追加失败：%v", err)
	}
	if records, err = chain.Records(); err != nil || len(records) != 2 {
		t.Fatalf("追加后读到 %d 条（err=%v），期望 2 条", len(records), err)
	}
}
