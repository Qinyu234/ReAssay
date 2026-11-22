package filesystem

import (
	"context"
	"testing"
)

func TestUndoCreatedFileKeepsHiddenPreImage(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"p": "original\n"})

	runScript(t, manager, "rm p")
	runScript(t, manager, "echo NEW > p")

	if _, err := chain.UndoN(w, 2); err != nil {
		t.Fatalf("撤销两步：%v", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatalf("撤销后 p 读不到：%v", err)
	}
	if string(got) != "original\n" {
		t.Fatalf("撤销后内容错了：%q，应当是 %q（隐藏前像被踩掉了）", got, "original\n")
	}
}

func TestUndoCreatedByCpKeepsHiddenPreImage(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"src": "S\n", "d": "old\n"})

	runScript(t, manager, "rm d")
	runScript(t, manager, "cp src d")

	if _, err := chain.UndoN(w, 2); err != nil {
		t.Fatalf("撤销两步：%v", err)
	}
	got, err := w.ReadBytes("d")
	if err != nil {
		t.Fatalf("撤销后 d 读不到：%v", err)
	}
	if string(got) != "old\n" {
		t.Fatalf("撤销后内容错了：%q，应当是 %q", got, "old\n")
	}
}

func TestRmdirOnRegularFileFails(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"f.txt": "keep me\n"})

	reply := manager.Run(context.Background(), "rmdir f.txt", "")
	if reply.Err == nil && reply.Exit == 0 {
		t.Fatal("rmdir 对普通文件成功了")
	}
	got, err := w.ReadBytes("f.txt")
	if err != nil {
		t.Fatalf("文件被删掉了：%v", err)
	}
	if string(got) != "keep me\n" {
		t.Fatalf("文件被改了：%q", got)
	}
	if records, err := chain.Records(); err != nil || len(records) != 0 {
		t.Fatalf("链上多出了记录：%d, %v", len(records), err)
	}
}

func TestUnlinkLeavesNoHiddenCopy(t *testing.T) {
	manager, w, chain := newManager(t, nil)

	runScript(t, manager, "echo hi > fresh.txt")
	if w.IsHidden("fresh.txt") {
		t.Fatal("还没删，隐藏集里不该有 fresh.txt")
	}
	if _, err := chain.UndoN(w, 1); err != nil {
		t.Fatalf("撤销：%v", err)
	}
	if w.IsHidden("fresh.txt") {
		t.Fatal("撤销创建型写之后，hidden 里不该有 fresh.txt")
	}
	if _, err := w.ReadBytes("fresh.txt"); err == nil {
		t.Fatal("撤销创建型写之后，fresh.txt 应当不存在")
	}
}
