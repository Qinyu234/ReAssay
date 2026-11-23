package world

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
)

func TestUndoGroupNeverUndoesANewerGroup(t *testing.T) {
	for round := 0; round < 20; round++ {
		w := tempWorld(t)
		chain, err := OpenChain(w.State())
		if err != nil {
			t.Fatal(err)
		}
		appendWrite(t, w, chain, "a.txt", "a", "gA")
		appendWrite(t, w, chain, "b.txt", "b", "gB")

		newer := Pair{
			Forward: Op{Kind: KindRedirect, Path: "c.txt", Content: []byte("c")},
			Inverse: Op{Kind: KindUnlink, Path: "c.txt"},
		}
		start := make(chan struct{})
		var wait sync.WaitGroup
		wait.Add(2)
		var count int
		var undoErr error
		go func() {
			defer wait.Done()
			<-start
			count, undoErr = chain.UndoGroup(w, "gA")
		}()
		go func() {
			defer wait.Done()
			<-start
			_, _ = chain.AppendAtom("newer", "", "gC", 1, []Pair{newer})
		}()
		close(start)
		wait.Wait()

		if undoErr != nil {
			continue
		}
		if count != 1 {
			t.Fatalf("第 %d 轮撤销了 %d 条，期望 1 条", round, count)
		}
		records, err := chain.Records()
		if err != nil {
			t.Fatal(err)
		}
		for index := len(records) - 1; index >= 0; index-- {
			if records[index].Kind != KindUndo {
				continue
			}
			if len(records[index].Pairs) != 1 || records[index].Pairs[0].Forward.Path != "a.txt" {
				t.Fatalf("第 %d 轮撤错了记录：%+v", round, records[index])
			}
			break
		}
	}
}

func TestUndoRollsBackWorldWhenAppendFails(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "old", "g1")
	chain.appendFailure = errors.New("盘满了")

	if _, err := chain.UndoN(w, 1); err == nil {
		t.Fatal("入链失败却报告撤销成功")
	}
	content, err := w.Read("a.txt")
	if err != nil {
		t.Fatalf("回滚后 a.txt 不在了：%v", err)
	}
	if content != "old" {
		t.Fatalf("回滚后 a.txt = %q，期望 old", content)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("链里 %d 条记录，期望只有原先 1 条", len(records))
	}
	if _, pending, err := chain.Interrupted(); err != nil {
		t.Fatal(err)
	} else if pending {
		t.Fatal("回滚成功后还留着 pending.json")
	}
}

func TestUndoRecordCarriesMeta(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "a.txt", "old", "g1")
	meta := RecordMeta{Actor: "model", TraceID: "trace-1", SpanID: "span-1"}
	if _, err := chain.UndoNMeta(w, 1, meta); err != nil {
		t.Fatal(err)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	tail := records[len(records)-1]
	if tail.Kind != KindUndo {
		t.Fatalf("尾部记录 kind = %q，期望 %q", tail.Kind, KindUndo)
	}
	if tail.TraceID != "trace-1" || tail.SpanID != "span-1" {
		t.Fatalf("撤销记录没带 trace：%+v", tail)
	}
}

func TestUndoNLeavesEverythingUntouchedWhenLaterInverseIsNotApplicable(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "c.txt", "c", "g1")
	appendWrite(t, w, chain, "d.txt", "d", "g1")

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

func TestUndoNRollbackRestoresHiddenMarker(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("p", []byte("P\n")); err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "r", "R", "g1")
	rmPair, err := applyOpPair(w, Op{Kind: KindRm, Path: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("rm p", "", "g1", 2, []Pair{rmPair}); err != nil {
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

func TestUndoNRollbackKeepsClearedHiddenMarkerCleared(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("p", []byte("P\n")); err != nil {
		t.Fatal(err)
	}
	appendWrite(t, w, chain, "r", "R", "g1")
	rmPair, err := applyOpPair(w, Op{Kind: KindRm, Path: "p"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.AppendAtom("rm p", "", "g1", 2, []Pair{rmPair}); err != nil {
		t.Fatal(err)
	}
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
