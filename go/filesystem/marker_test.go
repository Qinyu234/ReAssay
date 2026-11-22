package filesystem

// 写入路径要照顾好「记号」：成功就撤，一个字节没动也撤，
// 改了却没入链才留着。留着的那个记号是下次开机能说出来的唯一线索。

import (
	"testing"

	"reassay/world"
)

func noInterrupt(t *testing.T, chain *world.Chain, what string) {
	t.Helper()
	if interrupt, ok, err := chain.Interrupted(); err != nil {
		t.Fatalf("%s：读记号报错 %v", what, err)
	} else if ok {
		t.Fatalf("%s：不该留记号，留着的是 %q", what, interrupt.Cmd)
	}
}

func TestWriteLeavesNoMarker(t *testing.T) {
	manager, _, chain := newManager(t, nil)

	if reply := manager.Write("a.txt", "hello", ""); reply.Err != nil {
		t.Fatalf("write: %v", reply.Err)
	}
	noInterrupt(t, chain, "write 成功")

	// Edit 的三种拒绝都在动文件之前，不该留记号。
	if reply := manager.Edit("a.txt", "没有这段", "x", ""); reply.Err == nil {
		t.Fatal("edit 应当因找不到 old 而拒绝")
	}
	noInterrupt(t, chain, "edit 拒绝")

	if reply := manager.Edit("a.txt", "hello", "world", ""); reply.Err != nil {
		t.Fatalf("edit: %v", reply.Err)
	}
	noInterrupt(t, chain, "edit 成功")
}

func TestBashLeavesNoMarker(t *testing.T) {
	manager, _, chain := newManager(t, nil)

	runScript(t, manager, "echo hi > a.txt")
	noInterrupt(t, chain, "bash 成功")

	// 重定向到不存在的父目录：拒绝，而且世界没动。
	if reply := manager.Run(t.Context(), "echo hi > nope/b.txt", ""); reply.Err == nil && reply.Exit == 0 {
		t.Fatal("父目录不存在时应当失败")
	}
	noInterrupt(t, chain, "bash 失败但没改动")

	// 撤销也是一次改动，同样要收尾。
	runScript(t, manager, "echo two > a.txt")
	if _, err := chain.Undo(manager.world); err != nil {
		t.Fatalf("undo: %v", err)
	}
	noInterrupt(t, chain, "undo 成功")
}
