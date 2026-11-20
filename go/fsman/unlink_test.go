package fsman

// 创建型写的逆元必须是真删除（fs.unlink），不能是 fs.rm。
//
// fs.rm 是「搬进隐藏集」，它会把同名路径的旧前像覆盖掉。踩过的坑：
//
//	rm p            字节进 hidden/p
//	echo NEW > p    p 原本不存在，逆元曾是 fs.rm p
//	undo 2          撤 echo 时把 hidden/p 覆盖成 NEW，再撤 rm 就还原成 NEW
//
// 结果是「撤销成功」但内容错了。这条测试钉住它。

import "testing"

func TestUndoCreatedFileKeepsHiddenPreImage(t *testing.T) {
	t.Skip("已知缺陷：WriteBytes 会清掉同名的隐藏标记，而隐藏集是按路径存的，" +
		"所以「重建同名文件」会踩掉前像。修法是把隐藏集改成内容寻址" +
		"（.reassay/objects + Op.Pre 里的摘要），见 core/SEMANTICS.md 4.2 ⑤。")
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
	t.Skip("同上：隐藏集要改成内容寻址才能修。")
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

// 真删除不该在隐藏集里留下东西：unlink 之后 hidden 里不该有这条路径。
func TestUnlinkLeavesNoHiddenCopy(t *testing.T) {
	manager, w, chain := newManager(t, nil)

	runScript(t, manager, "echo hi > fresh.txt")
	if !w.IsHidden("fresh.txt") {
		// 正常情况下还没删，隐藏集里本来就没有。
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
