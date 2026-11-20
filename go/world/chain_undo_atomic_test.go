package world

// 撤销回滚与分组的回归测试。
//
// 两个旧缺陷都在这里钉住：
//  1. UndoN 先 Begin 再逐条 Apply，中途失败就 return：已经应用的逆元不回滚，
//     世界停在「撤了一半」，链上一条没少，之后每次 undo 都卡在同一处。
//  2. 撤销记录的 Group 写成空串：连续两次 undo 之后，UndoGroup("") 会把两笔
//     撤销当成一组，一次撤两步。

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// 第二条逆元不可应用时，第一条虽然会先被应用，但必须被回滚掉；
// 世界、链、pending 最终都回到调用前。
func TestUndoNLeavesEverythingUntouchedWhenLaterInverseIsNotApplicable(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	// 两条「创建型写」的逆元都是 unlink；先应用的是 d，后应用的是 c。
	appendWrite(t, w, chain, "c.txt", "c", "g1")
	appendWrite(t, w, chain, "d.txt", "d", "g1")

	// 从世界外删掉 c：第二条逆元（unlink c）不可应用，第一条仍然可以。
	if err := os.Remove(filepath.Join(w.Root(), "c.txt")); err != nil {
		t.Fatal(err)
	}
	before, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	recordsBefore, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := chain.UndoN(w, 2); err == nil {
		t.Fatal("第二条逆元不可应用，撤销却成功了")
	}

	after, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("失败的撤销改动了世界：\nbefore %v\nafter  %v", keys(before), keys(after))
	}
	recordsAfter, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(recordsAfter) != len(recordsBefore) {
		t.Fatalf("失败的撤销往链上写了记录：%d 条 → %d 条", len(recordsBefore), len(recordsAfter))
	}
	if _, pending, err := chain.Interrupted(); err != nil {
		t.Fatal(err)
	} else if pending {
		t.Fatal("回滚成功后仍留下了 pending.json")
	}
}

// 每一笔撤销记录都有自己的组；UndoGroup("") 不能把它们当成一组。
func TestUndoRecordsGetDistinctGroupsAndEmptyGroupIsRefused(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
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

	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 4 {
		t.Fatalf("链上应当有 4 条，实际 %d 条", len(records))
	}
	first, second := records[2], records[3]
	if first.Kind != KindUndo || second.Kind != KindUndo {
		t.Fatalf("尾部两条应当都是撤销记录：%q, %q", first.Kind, second.Kind)
	}
	if first.Group == "" || second.Group == "" {
		t.Fatalf("撤销记录又落进了空组：%q, %q", first.Group, second.Group)
	}
	if first.Group == second.Group {
		t.Fatalf("两笔撤销共用组 %q", first.Group)
	}

	// 旧实现里 tail.Group 是空串，这里会一次选中 2 条撤销记录并成功重做两步。
	if count, err := chain.UndoGroup(w, ""); err == nil {
		t.Fatalf("UndoGroup(\"\") 撤掉了 %d 条，把撤销记录当成了一组", count)
	}
	after, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(records) {
		t.Fatalf("被拒绝的 UndoGroup 改动了链：%d 条 → %d 条", len(records), len(after))
	}
}

// 批量撤销里后一条逆元依赖前一条刚写出的路径：按顺序直接应用本来就能
// 处理（`echo > p` 的逆元是 unlink p，`rm p` 的逆元是 rm_undo p；撤销顺序
// 是「先恢复 p，再真删 p」）。这条测试防止将来又用静态预检把合法序列拒掉。
func TestUndoNHandlesInverseDependingOnEarlierInverse(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "p", "P\n", "g1")
	rmPair, err := applyOpPair(w, Op{Kind: KindRm, Path: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("rm p", "", "g1", 2, []Pair{rmPair}); err != nil {
		t.Fatal(err)
	}
	if !w.IsHidden("p") {
		t.Fatal("测试准备失败：rm 之后 p 应当在隐藏集里")
	}

	if _, err := chain.UndoN(w, 2); err != nil {
		t.Fatalf("依赖前一条逆元的撤销被误拒：%v", err)
	}
	if exists, err := w.ExistsFile("p"); err != nil {
		t.Fatal(err)
	} else if exists {
		t.Fatal("撤销之后 p 不应当存在")
	}
	if w.IsHidden("p") {
		t.Fatal("撤销之后 p 不应当留在隐藏集里")
	}
}

// 目录版本：mkdir d 的逆元是 rmdir d，后者依赖前一步重新建出目录。
func TestUndoNHandlesInverseDependingOnEarlierDirectoryInverse(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	mkdirPair, err := applyOpPair(w, Op{Kind: KindMkdir, Path: "d"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("mkdir d", "", "g1", 1, []Pair{mkdirPair}); err != nil {
		t.Fatal(err)
	}
	rmdirPair, err := applyOpPair(w, Op{Kind: KindRmdir, Path: "d"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("rmdir d", "", "g1", 2, []Pair{rmdirPair}); err != nil {
		t.Fatal(err)
	}

	if _, err := chain.UndoN(w, 2); err != nil {
		t.Fatalf("依赖前一条逆元的目录撤销被误拒：%v", err)
	}
	if ok, err := w.IsDir("d"); err != nil {
		t.Fatal(err)
	} else if ok {
		t.Fatal("撤销之后 d 不应当存在")
	}
}

// 回滚用正向的 fs.rm 抵消已应用的 fs.rm_undo：hidden 标记与 hidden 里的
// 字节都必须回到撤销前的状态，否则「字节还在、却看不见」会和链分家。
func TestUndoNRollbackRestoresHiddenMarker(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("p", []byte("P\n")); err != nil {
		t.Fatal(err)
	}
	// record1 是创建型写 r，逆元 unlink r（稍后让它失败）。
	appendWrite(t, w, chain, "r", "R", "g1")
	// record2 是 rm p，逆元 rm_undo p（会先被成功应用）。
	rmPair, err := applyOpPair(w, Op{Kind: KindRm, Path: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("rm p", "", "g1", 2, []Pair{rmPair}); err != nil {
		t.Fatal(err)
	}
	// 让 record1 的逆元在 record2 的逆元之后失败。
	if err := os.Remove(filepath.Join(w.Root(), "r")); err != nil {
		t.Fatal(err)
	}

	before, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	hiddenPath := filepath.Join(w.State(), "hidden", "p")
	hiddenBefore, err := os.ReadFile(hiddenPath)
	if err != nil {
		t.Fatal(err)
	}
	if !w.IsHidden("p") {
		t.Fatal("测试准备失败：p 应当在隐藏集里")
	}

	if _, err := chain.UndoN(w, 2); err == nil {
		t.Fatal("第二条逆元不可应用，撤销却成功了")
	}

	after, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("回滚后世界与撤销前不同：\nbefore %v\nafter  %v", keys(before), keys(after))
	}
	if !w.IsHidden("p") {
		t.Fatal("回滚之后 p 的隐藏标记丢了")
	}
	hiddenAfter, err := os.ReadFile(hiddenPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(hiddenAfter) != string(hiddenBefore) {
		t.Fatalf("回滚之后 hidden/p 的字节变了：%q → %q", hiddenBefore, hiddenAfter)
	}
	if _, pending, err := chain.Interrupted(); err != nil {
		t.Fatal(err)
	} else if pending {
		t.Fatal("回滚成功后仍留下了 pending.json")
	}
}

// 同一件事的另一个方向：撤销前 hidden 标记已经被后来的写清掉了（rm_undo
// 走对象库分支）。回滚必须让标记继续缺席，不能凭空长出一个 hidden 来。
func TestUndoNRollbackKeepsClearedHiddenMarkerCleared(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("p", []byte("P\n")); err != nil {
		t.Fatal(err)
	}
	// record1 是创建型写 r，逆元 unlink r（稍后让它失败）。
	appendWrite(t, w, chain, "r", "R", "g1")
	// record2 是 rm p，把 P 搬进 hidden。
	rmPair, err := applyOpPair(w, Op{Kind: KindRm, Path: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("rm p", "", "g1", 2, []Pair{rmPair}); err != nil {
		t.Fatal(err)
	}
	// record3 重写 p：隐藏标记被清掉，撤销时 rm_undo 只能走对象库。
	writePair, err := applyOpPair(w, Op{Kind: KindRedirect, Path: "p", Content: []byte("NEW\n")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("write p", "", "g1", 3, []Pair{writePair}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(w.Root(), "r")); err != nil {
		t.Fatal(err)
	}

	before, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	hiddenPath := filepath.Join(w.State(), "hidden", "p")
	if w.IsHidden("p") {
		t.Fatal("测试准备失败：重写之后 p 不应当还在隐藏集里")
	}

	if _, err := chain.UndoN(w, 3); err == nil {
		t.Fatal("第三条逆元不可应用，撤销却成功了")
	}

	after, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("回滚后世界与撤销前不同：\nbefore %v\nafter  %v", keys(before), keys(after))
	}
	if w.IsHidden("p") {
		t.Fatal("回滚凭空给 p 造了一个隐藏标记")
	}
	if _, err := os.Stat(hiddenPath); !os.IsNotExist(err) {
		t.Fatalf("回滚之后 hidden/p 不该存在：%v", err)
	}
	if _, pending, err := chain.Interrupted(); err != nil {
		t.Fatal(err)
	} else if pending {
		t.Fatal("回滚成功后仍留下了 pending.json")
	}
}
