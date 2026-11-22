package filesystem

// 读记录：读要留凭据，但凭据只在读方，链上一条都不能多。

import (
	"context"
	"testing"

	"reassay/world"
)

// chainLen 是当前链上的记录数。
func chainLen(t *testing.T, chain *world.Chain) int {
	t.Helper()
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	return len(records)
}

// read 工具：一条凭据，整文件摘要、实际返回行数，链长度不变。
func TestReadToolRecordsOneRead(t *testing.T) {
	manager, _, chain := newManager(t, map[string]string{"a.txt": "one\ntwo\n"})
	before := chainLen(t, chain)

	reply := manager.Read("a.txt", 0, 0)
	if reply.Err != nil {
		t.Fatalf("read: %v", reply.Err)
	}
	if len(reply.Reads) != 1 {
		t.Fatalf("reads = %+v, want exactly one", reply.Reads)
	}
	read := reply.Reads[0]
	if read.Path != "a.txt" || read.Digest != world.DigestOf([]byte("one\ntwo\n")) {
		t.Fatalf("read = %+v", read)
	}
	if read.Lines != 2 || read.Bytes != 8 || read.Offset != 1 || read.Limit != readDefaultLimit {
		t.Fatalf("计数不对：%+v", read)
	}
	if read.Via != "read" || read.Call != "" || read.Dir {
		t.Fatalf("来源不对：%+v", read)
	}
	if got := chainLen(t, chain); got != before {
		t.Fatalf("读进了链：%d → %d", before, got)
	}
}

// bash cat：每个现存参数一条，来源是 bash:cat，链不变。
func TestBashCatRecordsRead(t *testing.T) {
	manager, _, chain := newManager(t, map[string]string{"a.txt": "hello\n"})
	before := chainLen(t, chain)

	reply := manager.Run(context.Background(), "cat a.txt", "call-cat")
	if reply.Err != nil {
		t.Fatalf("cat: %v", reply.Err)
	}
	if len(reply.Reads) != 1 {
		t.Fatalf("reads = %+v", reply.Reads)
	}
	read := reply.Reads[0]
	if read.Path != "a.txt" || read.Via != "bash:cat" || read.Call != "call-cat" {
		t.Fatalf("read = %+v", read)
	}
	if read.Digest != world.DigestOf([]byte("hello\n")) || read.Dir {
		t.Fatalf("摘要不对：%+v", read)
	}
	if got := chainLen(t, chain); got != before {
		t.Fatalf("读进了链：%d → %d", before, got)
	}
}

// grep 的模式不是路径：只记真正被扫到的文件。
func TestBashGrepRecordsFileNotPattern(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "foo\nbar\n"})
	reply := manager.Run(context.Background(), "grep -n foo a.txt", "call-grep")
	if reply.Err != nil {
		t.Fatalf("grep: %v", reply.Err)
	}
	if len(reply.Reads) != 1 {
		t.Fatalf("reads = %+v", reply.Reads)
	}
	if reply.Reads[0].Path != "a.txt" || reply.Reads[0].Via != "bash:grep" {
		t.Fatalf("read = %+v", reply.Reads[0])
	}
}

// 不存在的路径不是读：没有凭据，命令照样失败。
func TestBashCatMissingRecordsNothing(t *testing.T) {
	manager, _, chain := newManager(t, nil)
	before := chainLen(t, chain)
	reply := manager.Run(context.Background(), "cat missing.txt", "")
	if reply.Exit == 0 || reply.Err == nil {
		t.Fatalf("cat missing 应当失败：exit=%d err=%v", reply.Exit, reply.Err)
	}
	if len(reply.Reads) != 0 {
		t.Fatalf("不存在的路径被记成了读：%+v", reply.Reads)
	}
	if got := chainLen(t, chain); got != before {
		t.Fatalf("链变了：%d → %d", before, got)
	}
}

// 同一路径改写之后再读，摘要必须变：凭据记的是那一刻的版本。
func TestReadDigestChangesAfterWrite(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "old\n"})
	first := manager.Read("a.txt", 0, 0)
	if first.Err != nil || len(first.Reads) != 1 {
		t.Fatalf("first read: %+v", first)
	}
	if reply := manager.Write("a.txt", "new\n", "call-write"); reply.Err != nil {
		t.Fatalf("write: %v", reply.Err)
	}
	second := manager.Read("a.txt", 0, 0)
	if second.Err != nil || len(second.Reads) != 1 {
		t.Fatalf("second read: %+v", second)
	}
	if first.Reads[0].Digest == second.Reads[0].Digest {
		t.Fatalf("改写后摘要没变：%s", first.Reads[0].Digest)
	}
	if second.Reads[0].Digest != world.DigestOf([]byte("new\n")) {
		t.Fatalf("摘要不是新内容：%s", second.Reads[0].Digest)
	}
}

// 目录读一条 Dir 凭据，摘要为空，链不变。
func TestBashLsRecordsDirRead(t *testing.T) {
	manager, _, chain := newManager(t, map[string]string{"d/a.txt": "x\n"})
	before := chainLen(t, chain)
	reply := manager.Run(context.Background(), "ls d", "")
	if reply.Err != nil {
		t.Fatalf("ls: %v", reply.Err)
	}
	if len(reply.Reads) != 1 {
		t.Fatalf("reads = %+v", reply.Reads)
	}
	read := reply.Reads[0]
	if read.Path != "d" || !read.Dir || read.Digest != "" || read.Via != "bash:ls" {
		t.Fatalf("read = %+v", read)
	}
	if got := chainLen(t, chain); got != before {
		t.Fatalf("读进了链：%d → %d", before, got)
	}
}
