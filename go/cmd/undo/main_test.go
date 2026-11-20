package main

// 命令行层的回归：连续两笔撤销之后，-last 只能选中链尾那一笔撤销。

import (
	"os"
	"path/filepath"
	"testing"

	"reassay/world"
)

func appendWrite(t *testing.T, w *world.World, chain *world.Chain, path, content, group string) {
	t.Helper()
	op := world.Op{Kind: world.KindRedirect, Path: path, Content: []byte(content)}
	inverse, err := op.Inverse(w)
	if err != nil {
		t.Fatalf("inverse %s: %v", path, err)
	}
	if err := op.Apply(w); err != nil {
		t.Fatalf("apply %s: %v", path, err)
	}
	if _, err := chain.AppendAtom("write "+path, "", group, 1, []world.Pair{{Forward: op, Inverse: inverse}}); err != nil {
		t.Fatalf("append %s: %v", path, err)
	}
}

// 旧实现把撤销记录的 Group 写成空串：连续两次 undo 之后，-last 会拿到 ""，
// 一次选中两笔撤销记录（"已撤销 2 条"），等于重做两步。
func TestLastGroupOnlyUndoesOneUndoRecord(t *testing.T) {
	dir := t.TempDir()
	w, err := world.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	chain, err := world.OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "a", "g1")
	appendWrite(t, w, chain, "b.txt", "b", "g1")

	if _, err := chain.UndoN(w, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := chain.UndoN(w, 1); err != nil {
		t.Fatal(err)
	}
	before, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}

	if err := run(dir, 1, false, "", true); err != nil {
		t.Fatalf("-last: %v", err)
	}

	after, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before)+1 {
		t.Fatalf("-last 应当只记一笔新的撤销：链 %d 条 → %d 条", len(before), len(after))
	}
	// 最后一笔 UndoN 把 b 恢复了；-last 撤这一笔（undo 的 undo）应当把 b 再删掉。
	// 旧实现把两笔撤销当成一组，b 会被「先删再恢复」，最后又回来。
	if _, err := os.Stat(filepath.Join(dir, "b.txt")); err == nil {
		t.Fatal("-last 把两笔撤销当成一组了：b.txt 又回来了")
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
}
