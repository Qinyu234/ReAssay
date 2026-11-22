package filesystem

// 创建型写的逆元必须是真删除（fs.unlink），不能是 fs.rm。
//
// fs.rm 是「搬进隐藏集」，它会把同名路径的旧前像覆盖掉。踩过的坑：
//
//	rm p            字节进 hidden/p
//	echo NEW > p    p 原本不存在，逆元曾是 fs.rm p
//	undo 2          撤 echo 时把 hidden/p 覆盖成 NEW，再撤 rm 就还原成 NEW
//
// 结果是「撤销成功」但内容错了。这条测试钉住它。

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

// 同一个坑的 cp 版本：cp 到一个不存在的目标，逆元也必须是 unlink。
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

// rmdir 一个普通文件必须是错误：os.Remove 对它一样成功，逆元却是 mkdir，
// 撤销会在原地造出一个空目录——「撤销成功但内容/类型全错」。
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
	// 失败的原子不该留下可撤销的记录：世界与链都不动。
	if records, err := chain.Records(); err != nil || len(records) != 0 {
		t.Fatalf("链上多出了记录：%d, %v", len(records), err)
	}
}

// 真删除不该在隐藏集里留下东西：unlink 之后 hidden 里不该有这条路径。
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
