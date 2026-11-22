package filesystem

import (
	"strings"
	"testing"
)

// 新建文件写成一条链记录；撤销后文件消失。
func TestWriteCreatesAndUndoRemoves(t *testing.T) {
	manager, w, chain := newManager(t, nil)
	reply := manager.Write("a.txt", "hello", "")
	if reply.Err != nil {
		t.Fatalf("write: %v", reply.Err)
	}
	if reply.Output != "wrote 5 bytes to a.txt" {
		t.Fatalf("output = %q", reply.Output)
	}
	if reply.Seq != 1 || reply.Group == "" || len(reply.Atoms) != 1 {
		t.Fatalf("链指针没填：seq=%d group=%q atoms=%+v", reply.Seq, reply.Group, reply.Atoms)
	}
	if content, err := w.Read("a.txt"); err != nil || content != "hello" {
		t.Fatalf("content = %q, %v", content, err)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || len(records[0].Pairs) != 1 || records[0].Pairs[0].Forward.Kind != "fs.redirect" {
		t.Fatalf("记录不对：%+v", records)
	}

	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("撤销后新建的文件应当消失")
	}
}

// 覆盖已有文件；撤销后回到旧内容。
func TestWriteOverwritesAndUndoRestores(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"a.txt": "old"})
	reply := manager.Write("a.txt", "new", "")
	if reply.Err != nil {
		t.Fatalf("write: %v", reply.Err)
	}
	if content, _ := w.Read("a.txt"); content != "new" {
		t.Fatalf("content = %q", content)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if content, _ := w.Read("a.txt"); content != "old" {
		t.Fatalf("撤销后 content = %q", content)
	}
}

// 父目录按 mkdir -p 建出来。
func TestWriteCreatesParents(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	if reply := manager.Write("a/b/c.txt", "x", ""); reply.Err != nil {
		t.Fatalf("write: %v", reply.Err)
	}
	if content, err := w.Read("a/b/c.txt"); err != nil || content != "x" {
		t.Fatalf("content = %q, %v", content, err)
	}
}

// edit 唯一替换成功，撤销回到旧内容。
func TestEditReplacesUniqueTextAndUndoRestores(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"a.txt": "one two one"})
	reply := manager.Edit("a.txt", "two", "TWO", "")
	if reply.Err != nil {
		t.Fatalf("edit: %v", reply.Err)
	}
	if reply.Output != "edited a.txt" {
		t.Fatalf("output = %q", reply.Output)
	}
	if content, _ := w.Read("a.txt"); content != "one TWO one" {
		t.Fatalf("content = %q", content)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if content, _ := w.Read("a.txt"); content != "one two one" {
		t.Fatalf("撤销后 content = %q", content)
	}
}

// 旧文本不存在：报错，不写盘，不进链。
func TestEditRefusesMissingText(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"a.txt": "abc"})
	reply := manager.Edit("a.txt", "zzz", "x", "")
	if reply.Err == nil || reply.Err.Error() != "edit: old text not found in a.txt" {
		t.Fatalf("err = %v", reply.Err)
	}
	if reply.Exit != 1 {
		t.Fatalf("exit = %d", reply.Exit)
	}
	if content, _ := w.Read("a.txt"); content != "abc" {
		t.Fatalf("内容被改了：%q", content)
	}
	if records, _ := chain.Records(); len(records) != 0 {
		t.Fatalf("不该进链：%d 条", len(records))
	}
}

// 旧文本出现两次：报错，不写盘，不进链。
func TestEditRefusesDuplicateText(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"a.txt": "x x"})
	reply := manager.Edit("a.txt", "x", "y", "")
	if reply.Err == nil || reply.Err.Error() != "edit: old text occurs 2 times in a.txt; make it unique" {
		t.Fatalf("err = %v", reply.Err)
	}
	if content, _ := w.Read("a.txt"); content != "x x" {
		t.Fatalf("内容被改了：%q", content)
	}
	if records, _ := chain.Records(); len(records) != 0 {
		t.Fatalf("不该进链：%d 条", len(records))
	}
}

// edit 的 old 为空：直接拒绝。
func TestEditRefusesEmptyOld(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "abc"})
	reply := manager.Edit("a.txt", "", "x", "")
	if reply.Err == nil || reply.Err.Error() != "edit: old is empty" {
		t.Fatalf("err = %v", reply.Err)
	}
}

// read 给行号；只读，不产生链记录。
func TestReadNumbersLinesAndDoesNotRecord(t *testing.T) {
	manager, _, chain := newManager(t, map[string]string{"a.txt": "one\ntwo\n"})
	reply := manager.Read("a.txt", 0, 0)
	if reply.Err != nil {
		t.Fatalf("read: %v", reply.Err)
	}
	if reply.Output != "1\tone\n2\ttwo\n" {
		t.Fatalf("output = %q", reply.Output)
	}
	if reply.Seq != 0 || reply.Group != "" || len(reply.Atoms) != 0 {
		t.Fatalf("read 不该有链指针：%+v", reply)
	}
	if records, _ := chain.Records(); len(records) != 0 {
		t.Fatalf("read 进了链：%d 条", len(records))
	}
}

// offset / limit 与截断说明。
func TestReadOffsetLimitAndTruncationNote(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "a\nb\nc\nd\ne\n"})
	if got := manager.Read("a.txt", 3, 2).Output; got != "3\tc\n4\td\n…（共 5 行，从第 3 行起只给了 2 行）\n" {
		t.Fatalf("output = %q", got)
	}
	if got := manager.Read("a.txt", 1, 10).Output; strings.Contains(got, "…（") {
		t.Fatalf("没截断却写了说明：%q", got)
	}
}

// read 的错误带路径和原因，退出码 1。
func TestReadReportsError(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	reply := manager.Read("missing.txt", 1, 2000)
	if reply.Err == nil || !strings.HasPrefix(reply.Err.Error(), "read: missing.txt: ") {
		t.Fatalf("err = %v", reply.Err)
	}
	if reply.Exit != 1 {
		t.Fatalf("exit = %d", reply.Exit)
	}
}
