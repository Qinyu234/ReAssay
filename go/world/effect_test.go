package world

// ext.effect 的两种 op 与「撤销到这里必须停住」。
//
// 这些测试要能红在真正重要的地方：正元改了世界、逆元悄悄成功、或者撤销把
// 已经撤掉的步骤留在半路上。

import (
	"errors"
	"strings"
	"testing"
)

// TestEffectPairRoundTrip 正逆对共用一份 Note，正元 Apply 什么都不做。
func TestEffectPairRoundTrip(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("before\n")); err != nil {
		t.Fatal(err)
	}
	filesBefore, err := w.List()
	if err != nil {
		t.Fatal(err)
	}

	want := Effect{
		Tier: 1, Resource: "git", Identity: "head-old",
		Before: "head-old", After: "head-new",
		Compensation: "git -C . reset --hard head-old",
		Why:          "跑之前工作区是脏的",
	}
	pair, err := EffectPair(want)
	if err != nil {
		t.Fatal(err)
	}
	if pair.Forward.Kind != KindExtEffect || pair.Inverse.Kind != KindExtEffectUndo {
		t.Fatalf("kind = %s / %s", pair.Forward.Kind, pair.Inverse.Kind)
	}
	if pair.Forward.Path != "" || pair.Inverse.Path != "" {
		t.Fatalf("ext.* 不该带世界路径：%q / %q", pair.Forward.Path, pair.Inverse.Path)
	}
	if pair.Forward.Note != pair.Inverse.Note {
		t.Fatal("正逆对的 Note 必须逐字节相同")
	}
	got, err := ParseEffect(pair.Forward)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("ParseEffect = %+v, want %+v", got, want)
	}

	// Apply 不改世界：效果已经在门外发生过了。
	if err := pair.Forward.Apply(w); err != nil {
		t.Fatalf("ext.effect Apply: %v", err)
	}
	filesAfter, err := w.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(filesAfter) != len(filesBefore) || filesAfter[0] != filesBefore[0] {
		t.Fatalf("ext.effect Apply 改了世界：%v -> %v", filesBefore, filesAfter)
	}
	// 也不该在世界里留下任何东西（没有路径可写）。
	if len(Record{Pairs: []Pair{pair}}.Paths()) != 0 {
		t.Fatal("ext.effect 的 footprint 必须是空的")
	}
}

// TestEffectUndoRefuses 逆元不执行，只交出一条带资源标识与补偿命令的拒绝。
func TestEffectUndoRefuses(t *testing.T) {
	w := tempWorld(t)
	pair, err := EffectPair(Effect{
		Tier: 1, Resource: "git", Identity: "head-old",
		Before: "head-old", After: "head-new",
		Compensation: "git -C . reset --hard head-old",
	})
	if err != nil {
		t.Fatal(err)
	}
	err = pair.Inverse.Apply(w)
	if err == nil {
		t.Fatal("ext.effect_undo 竟然成功了：它不该执行任何动作")
	}
	var irreversible ErrIrreversible
	if !errors.As(err, &irreversible) {
		t.Fatalf("错误类型 = %T，想要 ErrIrreversible：%v", err, err)
	}
	for _, want := range []string{"head-old", "git -C . reset --hard head-old", "没有字节级逆元"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("拒绝文案缺少 %q：\n%s", want, err)
		}
	}
}

// TestEffectTier2NeverPretends tier 2 不许写补偿动作，也不许省略 Why。
func TestEffectTier2NeverPretends(t *testing.T) {
	if _, err := EffectPair(Effect{
		Tier: 2, Resource: "net", Identity: "curl https://example.test",
		Why: "远端系统的改动我们既看不见也补不了",
	}); err != nil {
		t.Fatalf("tier 2 只有在写了 Why 时才该通过：%v", err)
	}
	if _, err := EffectPair(Effect{
		Tier: 2, Resource: "net", Identity: "curl x", Compensation: "再 curl 一次",
		Why: "远端不可见",
	}); err == nil {
		t.Fatal("tier 2 写了补偿动作却通过了：那是在假装能补")
	}
	if _, err := EffectPair(Effect{
		Tier: 2, Resource: "net", Identity: "curl x",
	}); err == nil {
		t.Fatal("tier 2 没写 Why 却通过了：补不了就要说清为什么")
	}
	if _, err := EffectPair(Effect{Tier: 1, Resource: "git", Identity: "x"}); err == nil {
		t.Fatal("tier 1 没写补偿动作却通过了：说不清怎么补，等于没说")
	}
	if _, err := EffectPair(Effect{Tier: 3, Resource: "x", Compensation: "y"}); err == nil {
		t.Fatal("tier 3 被接受了：只认 1 与 2")
	}
}

// TestUndoRefusesAtEffect 先撤掉一条真能撤的写记录，再把效果记录放到链尾，
// 撤销必须大声拒绝：世界不动、链不增长。效果记录不能悄悄跳过——那样
// undo 会看起来成功了，而门外的效果还留在那里。
func TestUndoRefusesAtEffect(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}

	writePair, err := applyOpPair(w, Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("after\n")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("write a.txt", []Pair{writePair}); err != nil {
		t.Fatal(err)
	}
	// 这一条真能撤：世界回到没有 a.txt。
	if _, err := chain.UndoN(w, 1); err != nil {
		t.Fatalf("撤写记录：%v", err)
	}
	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("写记录应当已经被撤销")
	}

	effectPair, err := EffectPair(Effect{
		Tier: 1, Resource: "git", Identity: "head-old",
		Before: "head-old", After: "head-new",
		Compensation: "git -C . reset --hard head-old",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("git commit -m two", []Pair{effectPair}); err != nil {
		t.Fatal(err)
	}
	headBefore, err := chain.Head()
	if err != nil {
		t.Fatal(err)
	}
	_, err = chain.UndoN(w, 1)
	if err == nil {
		t.Fatal("撤销在效果记录上竟然成功了")
	}
	var irreversible ErrIrreversible
	if !errors.As(err, &irreversible) {
		t.Fatalf("错误类型 = %T，想要 ErrIrreversible：%v", err, err)
	}
	for _, want := range []string{"head-old", "git -C . reset --hard head-old", "没有字节级逆元"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("拒绝文案缺少 %q：\n%s", want, err)
		}
	}
	headAfter, err := chain.Head()
	if err != nil {
		t.Fatal(err)
	}
	if headAfter != headBefore {
		t.Fatalf("撤销失败却往链里写了记录：%d -> %d", headBefore, headAfter)
	}
	// 效果的正元是 no-op，逆元不执行：世界停在撤销写记录之后的那一态。
	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("效果记录的撤销改了世界：a.txt 又出现了")
	}
}

// TestUndoBatchRollsBackBeforeEffect 一次撤两条：先撤写（真的撤了），再撞上
// 效果（拒绝），然后把已经撤掉的那一步抵消回去。
//
// 为什么回滚：世界与链必须一起走。留下「写了、但链上没有」的撤销，下一次
// undo 会再撤一次同一条写记录，等于重做——比拒绝更糟。
func TestUndoBatchRollsBackBeforeEffect(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}

	effectPair, err := EffectPair(Effect{
		Tier: 1, Resource: "git", Identity: "head-old",
		Before: "head-old", After: "head-new",
		Compensation: "git -C . reset --hard head-old",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("git commit -m two", []Pair{effectPair}); err != nil {
		t.Fatal(err)
	}
	writePair, err := applyOpPair(w, Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("after\n")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("write a.txt", []Pair{writePair}); err != nil {
		t.Fatal(err)
	}
	before, err := w.Read("a.txt")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := chain.UndoN(w, 2); err == nil {
		t.Fatal("一次撤两条撞上效果记录，却没有报错")
	} else if !strings.Contains(err.Error(), "git -C . reset --hard head-old") {
		t.Fatalf("拒绝文案没有给出补偿命令：\n%s", err)
	}
	// 写的那一步撤了又被抵消回去：世界必须与链一致。
	after, err := w.Read("a.txt")
	if err != nil {
		t.Fatalf("回滚后读不到 a.txt：%v", err)
	}
	if after != before {
		t.Fatalf("回滚后 a.txt = %q，想要 %q", after, before)
	}
	if head, err := chain.Head(); err != nil || head != 2 {
		t.Fatalf("失败的那次撤销往链里写了记录：head = %d, %v", head, err)
	}
}
