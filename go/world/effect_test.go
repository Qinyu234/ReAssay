package world

import (
	"errors"
	"strings"
	"testing"
)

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
	if len(Record{Pairs: []Pair{pair}}.Paths()) != 0 {
		t.Fatal("ext.effect 的 footprint 必须是空的")
	}
}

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
	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("效果记录的撤销改了世界：a.txt 又出现了")
	}
}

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
