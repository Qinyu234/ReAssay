package world

import (
	"strings"
	"testing"
)

func appendWrite(t *testing.T, w *World, chain *Chain, path, content, group string) Record {
	t.Helper()
	pair, err := applyOpPair(w, Op{Kind: KindRedirect, Path: path, Content: []byte(content)})
	if err != nil {
		t.Fatalf("apply %s: %v", path, err)
	}
	record, err := chain.AppendAtom("write "+path, "", group, 1, []Pair{pair})
	if err != nil {
		t.Fatalf("append %s: %v", path, err)
	}
	return record
}

// 空链 Head 是 0；有记录返回尾号。
func TestHead(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if head, err := chain.Head(); err != nil || head != 0 {
		t.Fatalf("空链 Head = %d, %v", head, err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	appendWrite(t, w, chain, "b.txt", "b", "g1")
	if head, err := chain.Head(); err != nil || head != 2 {
		t.Fatalf("Head = %d, %v", head, err)
	}
}

// 空链没有 Tail；普通写 kind 留空；撤销那条 kind 是 undo。
func TestTailSeesUndoKind(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := chain.Tail(); err != nil || ok {
		t.Fatalf("空链 Tail ok = %v, %v", ok, err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	tail, ok, err := chain.Tail()
	if err != nil || !ok || tail.Seq != 1 || tail.Kind != "" {
		t.Fatalf("普通写 Tail = %+v, %v, %v", tail, ok, err)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatal(err)
	}
	tail, ok, err = chain.Tail()
	if err != nil || !ok || tail.Seq != 2 || tail.Kind != KindUndo {
		t.Fatalf("撤销后 Tail = %+v, %v, %v", tail, ok, err)
	}
}

// 尾部那一组能整组撤；撤完链尾又成了前一组。
func TestUndoGroupAtTail(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	appendWrite(t, w, chain, "b.txt", "b", "g1")
	appendWrite(t, w, chain, "c.txt", "c", "g2")

	count, err := chain.UndoGroup(w, "g2")
	if err != nil {
		t.Fatalf("UndoGroup g2: %v", err)
	}
	if count != 1 {
		t.Fatalf("undo g2 count = %d", count)
	}
	if exists, _ := w.ExistsFile("c.txt"); exists {
		t.Fatal("g2 的文件应当消失")
	}
	if exists, _ := w.ExistsFile("a.txt"); !exists {
		t.Fatal("g1 的文件不该被动")
	}

	// 撤销自己也是一条新记录，所以下一组重新成为链尾。
	appendWrite(t, w, chain, "c.txt", "c2", "g3")
	appendWrite(t, w, chain, "d.txt", "d", "g3")
	count, err = chain.UndoGroup(w, "g3")
	if err != nil {
		t.Fatalf("UndoGroup g3: %v", err)
	}
	if count != 2 {
		t.Fatalf("undo g3 count = %d", count)
	}
	for _, path := range []string{"c.txt", "d.txt"} {
		if exists, _ := w.ExistsFile(path); exists {
			t.Fatalf("%s 应当消失", path)
		}
	}
	if exists, _ := w.ExistsFile("a.txt"); !exists {
		t.Fatal("g1 的文件不该被动")
	}
}

// 不是链尾的组不能只撤它。
func TestUndoGroupRefusesNonTail(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	appendWrite(t, w, chain, "b.txt", "b", "g2")
	if _, err := chain.UndoGroup(w, "g1"); err == nil ||
		!strings.Contains(err.Error(), "组 g1 不在链尾，不能只撤它") {
		t.Fatalf("err = %v", err)
	}
	if exists, _ := w.ExistsFile("b.txt"); !exists {
		t.Fatal("拒绝之后世界不该动")
	}
}
