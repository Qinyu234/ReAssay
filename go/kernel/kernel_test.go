package kernel

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"reassay/hlc"
	"reassay/world"
)

func openK(t *testing.T) *K {
	t.Helper()
	k, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open：%v", err)
	}
	return k
}

func TestApplyWritesAttributedRecord(t *testing.T) {
	k := openK(t)
	receipt, err := k.Apply(Meta{Actor: ActorHuman, Cmd: "echo hi > a.txt"},
		[]world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("hi\n")}})
	if err != nil {
		t.Fatalf("Apply：%v", err)
	}
	if receipt.Seq != 1 {
		t.Fatalf("seq = %d，想要 1", receipt.Seq)
	}
	if receipt.Stamp == "" {
		t.Fatal("回执里没有逻辑戳")
	}
	if got := mustRead(t, k, "a.txt"); got != "hi\n" {
		t.Fatalf("内容 = %q", got)
	}

	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("链上 %d 条记录，想要 1", len(records))
	}
	record := records[0]
	if record.Actor != string(ActorHuman) {
		t.Fatalf("actor = %q", record.Actor)
	}
	if record.Stamp != receipt.Stamp {
		t.Fatalf("回执的戳 %q 与记录里的 %q 不一致", receipt.Stamp, record.Stamp)
	}
	if _, err := hlc.ParseStamp(record.Stamp); err != nil {
		t.Fatalf("戳不是合法格式：%v", err)
	}
}

func TestApplyRollsBackWholeGroup(t *testing.T) {
	k := openK(t)
	ops := []world.Op{
		{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("one")},
		{Kind: world.KindSplice, Path: "a.txt", Off: 999, Drop: 1, Content: []byte("x")},
	}
	if _, err := k.Apply(Meta{Actor: ActorModel}, ops); err == nil {
		t.Fatal("越界的 splice 应当失败")
	}
	if _, err := k.World().ReadBytes("a.txt"); err == nil {
		t.Fatal("回滚之后 a.txt 不该存在")
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("失败的组不该入链，却有 %d 条", len(records))
	}
	if _, interrupted, err := k.Interrupted(); err != nil {
		t.Fatal(err)
	} else if interrupted {
		t.Fatal("回滚成功后不该留中断记号")
	}
}

func TestApplyRefusesAnonymousChange(t *testing.T) {
	k := openK(t)
	_, err := k.Apply(Meta{}, []world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("x")}})
	if !errors.Is(err, ErrNoActor) {
		t.Fatalf("匿名改动应当被拒，得到 %v", err)
	}
}

func TestWriteFileConflict(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v1"), ""); err != nil {
		t.Fatalf("首次保存：%v", err)
	}
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v2"), ""); !errors.Is(err, ErrConflict) {
		t.Fatalf("已存在的文件配空 base 应当冲突，得到 %v", err)
	}
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v2"), Digest([]byte("stale"))); !errors.Is(err, ErrConflict) {
		t.Fatalf("过期 base 应当冲突，得到 %v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != "v1" {
		t.Fatalf("冲突之后内容被改了：%q", got)
	}
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v2"), Digest([]byte("v1"))); err != nil {
		t.Fatalf("正确 base 应当成功：%v", err)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("两次成功保存应当有两条记录，实际 %d", len(records))
	}
}

func TestWriteFileUsesMinimalSplice(t *testing.T) {
	k := openK(t)
	base := []byte("hello world\n")
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", base, ""); err != nil {
		t.Fatal(err)
	}
	next := []byte("hello brave world\n")
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", next, Digest(base)); err != nil {
		t.Fatal(err)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	last := records[len(records)-1]
	if got := last.Pairs[0].Forward.Kind; got != world.KindSplice {
		t.Fatalf("保存用了 %s，想要 %s", got, world.KindSplice)
	}
	if got := mustRead(t, k, "a.txt"); got != string(next) {
		t.Fatalf("内容 = %q", got)
	}
}

func TestWriteFileNoOpProducesNoRecord(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("same"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("same"), Digest([]byte("same"))); err != nil {
		t.Fatal(err)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("没改动却有 %d 条记录", len(records))
	}
}

func TestRenameFileAppendsReversibleRecord(t *testing.T) {
	k := openK(t)
	if _, err := k.Apply(Meta{Actor: ActorHuman}, []world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("hello")}}); err != nil {
		t.Fatal(err)
	}
	receipt, err := k.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "b.txt")
	if err != nil {
		t.Fatalf("RenameFile：%v", err)
	}
	if receipt.Seq != 2 || receipt.Hash == "" {
		t.Fatalf("回执不完整：%+v", receipt)
	}
	if got := mustRead(t, k, "b.txt"); got != "hello" {
		t.Fatalf("重命名后内容 = %q", got)
	}
	if exists, err := k.World().ExistsFile("a.txt"); err != nil || exists {
		t.Fatalf("旧路径仍然存在：%v %v", exists, err)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	pair := records[len(records)-1].Pairs[0]
	if pair.Forward.Kind != world.KindMv || pair.Forward.Src != "a.txt" || pair.Forward.Dst != "b.txt" {
		t.Fatalf("正向不是 a→b 的 mv：%+v", pair.Forward)
	}
	if pair.Inverse.Kind != world.KindMv || pair.Inverse.Src != "b.txt" || pair.Inverse.Dst != "a.txt" {
		t.Fatalf("逆元没有换回原路径：%+v", pair.Inverse)
	}
	if _, err := k.Apply(Meta{Actor: ActorHuman}, []world.Op{pair.Inverse}); err != nil {
		t.Fatalf("应用逆元：%v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != "hello" {
		t.Fatalf("逆元恢复后内容 = %q", got)
	}
}

func TestRenameFileRejectsExistingTarget(t *testing.T) {
	k := openK(t)
	for path, text := range map[string]string{"a.txt": "one", "b.txt": "two"} {
		if _, err := k.WriteFile(Meta{Actor: ActorHuman}, path, []byte(text), ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "b.txt"); !errors.Is(err, ErrTargetExists) {
		t.Fatalf("已有目标应当被拒，得到 %v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != "one" {
		t.Fatalf("失败后源内容 = %q", got)
	}
	if got := mustRead(t, k, "b.txt"); got != "two" {
		t.Fatalf("失败后目标内容 = %q", got)
	}
}

func TestRenameFileChangesOnlyCase(t *testing.T) {
	k := openK(t)
	if err := os.WriteFile(filepath.Join(k.World().Root(), "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "A.TXT"); err != nil {
		t.Fatalf("case-only RenameFile：%v", err)
	}
	if got := mustRead(t, k, "A.TXT"); got != "hello" {
		t.Fatalf("重命名后内容 = %q", got)
	}
	if exists, err := k.World().ExistsFile("A.TXT"); err != nil || !exists {
		t.Fatalf("新名字不可见：%v, %v", exists, err)
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("链上 %d 条记录，想要 1", len(records))
	}
	pair := records[0].Pairs[0]
	if pair.Forward.Kind != world.KindMv || pair.Forward.Src != "a.txt" || pair.Forward.Dst != "A.TXT" {
		t.Fatalf("正向不是大小写 mv：%+v", pair.Forward)
	}
}

func TestRenameFileRejectsMissingSource(t *testing.T) {
	k := openK(t)
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "missing.txt", "b.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("缺失源应当返回 ErrNotExist，得到 %v", err)
	}
}

func TestRenameFileRejectsMissingParent(t *testing.T) {
	k := openK(t)
	if err := os.WriteFile(filepath.Join(k.World().Root(), "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "dir/b.txt"); !errors.Is(err, ErrNoParent) {
		t.Fatalf("缺失父目录应当返回 ErrNoParent，得到 %v", err)
	}
}

func TestRenameFileRejectsFileAsParent(t *testing.T) {
	k := openK(t)
	root := k.World().Root()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "blocker.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "blocker.txt/deep/b.txt"); !errors.Is(err, ErrNoParent) {
		t.Fatalf("父路径不是目录应当返回 ErrNoParent，得到 %v", err)
	}
}

func TestRenameFileRejectsDirectoryTarget(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("hello"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := k.Apply(Meta{Actor: ActorHuman}, []world.Op{{Kind: world.KindMkdir, Path: "dir"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := k.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "dir"); !errors.Is(err, ErrTargetExists) {
		t.Fatalf("目录目标应当被拒，得到 %v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != "hello" {
		t.Fatalf("失败后源内容 = %q", got)
	}
}

func TestDeleteFileHidesAndRecovers(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("hello"), ""); err != nil {
		t.Fatal(err)
	}
	receipt, err := k.DeleteFile(Meta{Actor: ActorHuman}, "a.txt")
	if err != nil {
		t.Fatalf("DeleteFile：%v", err)
	}
	if receipt.Seq != 2 || receipt.Hash == "" {
		t.Fatalf("回执不完整：%+v", receipt)
	}
	if exists, err := k.World().ExistsFile("a.txt"); err != nil || exists {
		t.Fatalf("删除后仍可读：%v %v", exists, err)
	}
	if !k.World().IsHidden("a.txt") {
		t.Fatal("删除后的文件不在隐藏区")
	}
	records, err := k.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	pair := records[len(records)-1].Pairs[0]
	if pair.Forward.Kind != world.KindRm {
		t.Fatalf("正向 = %s，想要 %s", pair.Forward.Kind, world.KindRm)
	}
	if pair.Inverse.Kind != world.KindRmUndo || pair.Inverse.Path != "a.txt" || len(pair.Inverse.Pre) == 0 {
		t.Fatalf("逆元不是可恢复的 rm_undo：%+v", pair.Inverse)
	}
	if _, err := k.Apply(Meta{Actor: ActorHuman}, []world.Op{pair.Inverse}); err != nil {
		t.Fatalf("应用逆元：%v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != "hello" {
		t.Fatalf("恢复后内容 = %q", got)
	}
}

func TestSaveRecreatesDeletedPath(t *testing.T) {
	k := openK(t)
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("old"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := k.DeleteFile(Meta{Actor: ActorHuman}, "a.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := k.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("new"), ""); err != nil {
		t.Fatalf("删除后重建：%v", err)
	}
	if got := mustRead(t, k, "a.txt"); got != "new" {
		t.Fatalf("重建后内容 = %q", got)
	}
	if k.World().IsHidden("a.txt") {
		t.Fatal("重建后仍留在隐藏区")
	}
}

func TestDeleteFileRejectsMissingAndDirectory(t *testing.T) {
	k := openK(t)
	if _, err := k.DeleteFile(Meta{Actor: ActorHuman}, "missing.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("缺失文件应当报不存在，得到 %v", err)
	}
	if _, err := k.Apply(Meta{Actor: ActorHuman}, []world.Op{{Kind: world.KindMkdir, Path: "dir"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := k.DeleteFile(Meta{Actor: ActorHuman}, "dir"); !errors.Is(err, world.ErrNotRegular) {
		t.Fatalf("目录应当被拒，得到 %v", err)
	}
}

func TestStampsIncrease(t *testing.T) {
	k := openK(t)
	first, err := k.Apply(Meta{Actor: ActorModel}, []world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("1")}})
	if err != nil {
		t.Fatal(err)
	}
	second, err := k.Apply(Meta{Actor: ActorModel}, []world.Op{{Kind: world.KindRedirect, Path: "b.txt", Content: []byte("2")}})
	if err != nil {
		t.Fatal(err)
	}
	a, err := hlc.ParseStamp(first.Stamp)
	if err != nil {
		t.Fatal(err)
	}
	b, err := hlc.ParseStamp(second.Stamp)
	if err != nil {
		t.Fatal(err)
	}
	if hlc.Compare(a, b) >= 0 {
		t.Fatalf("第二次的戳没有更大：%s >= %s", a, b)
	}
}

func TestNodeIDIsStable(t *testing.T) {
	root := t.TempDir()
	first, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Apply(Meta{Actor: ActorHuman}, []world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("x")}}); err != nil {
		t.Fatal(err)
	}
	records, err := second.Chain().Records()
	if err != nil {
		t.Fatal(err)
	}
	nodeOf := func(stamp string) string {
		s, err := hlc.ParseStamp(stamp)
		if err != nil {
			t.Fatal(err)
		}
		return s.Node
	}
	if got, want := nodeOf(records[0].Stamp), nodeOf(mustStamp(t, first)); got != want {
		t.Fatalf("两次打开拿到了不同节点：%q vs %q", got, want)
	}
}

func mustStamp(t *testing.T, k *K) string {
	t.Helper()
	return k.clock.Last().String()
}

func mustRead(t *testing.T, k *K, path string) string {
	t.Helper()
	b, err := k.World().ReadBytes(path)
	if err != nil {
		t.Fatalf("读 %s：%v", path, err)
	}
	return string(b)
}
