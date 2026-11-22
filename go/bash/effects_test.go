package bash

import (
	"context"
	osexec "os/exec"
	"strings"
	"testing"

	"reassay/world"
)

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := osexec.LookPath("git"); err != nil {
		t.Skipf("这台机器上没有 git：%v", err)
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := osexec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}
	return strings.TrimSpace(string(output))
}

func initRepo(t *testing.T, w *world.World) string {
	t.Helper()
	dir := w.Root()
	runGit(t, dir, "init")
	if err := w.WriteBytes("a.txt", []byte("one\n")); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "-c", "user.email=test@example.invalid", "-c", "user.name=test",
		"commit", "-m", "one")
	return runGit(t, dir, "rev-parse", "HEAD")
}

func TestEffectIsRecorded(t *testing.T) {
	requireGit(t)
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	oldHead := initRepo(t, w)

	if err := w.WriteBytes("b.txt", []byte("two\n")); err != nil {
		t.Fatal(err)
	}
	runGit(t, w.Root(), "add", "b.txt")

	args := []string{"git", "-c", "user.email=test@example.invalid", "-c", "user.name=test",
		"commit", "-m", "two"}
	_, exit, pairs, err := runExternal(context.Background(), w, "", testMount(), args, nil)
	if err != nil {
		t.Fatalf("git commit 失败了：%v", err)
	}
	if exit != 0 {
		t.Fatalf("git commit exit = %d", exit)
	}
	if len(pairs) != 1 {
		t.Fatalf("要了 %d 条指令对，想要恰好 1 条效果记录：%+v", len(pairs), pairs)
	}
	forward := pairs[0].Forward
	if forward.Kind != world.KindExtEffect {
		t.Fatalf("正向 kind = %s，想要 %s", forward.Kind, world.KindExtEffect)
	}
	if pairs[0].Inverse.Kind != world.KindExtEffectUndo {
		t.Fatalf("逆元 kind = %s，想要 %s", pairs[0].Inverse.Kind, world.KindExtEffectUndo)
	}
	effect, err := world.ParseEffect(forward)
	if err != nil {
		t.Fatal(err)
	}
	if effect.Tier != 1 || effect.Resource != "git" {
		t.Fatalf("effect = %+v，想要 tier 1 的 git 效果", effect)
	}
	if effect.Before != oldHead {
		t.Fatalf("Before = %q，想要旧 HEAD %q", effect.Before, oldHead)
	}
	if effect.After == oldHead || effect.After == "" {
		t.Fatalf("After = %q，提交后 HEAD 应当变了", effect.After)
	}
	for _, want := range []string{"reset --hard", oldHead} {
		if !strings.Contains(effect.Compensation, want) {
			t.Fatalf("补偿命令 %q 里没有 %q", effect.Compensation, want)
		}
	}
}

func TestGitStatusRecordsNoEffect(t *testing.T) {
	requireGit(t)
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	initRepo(t, w)

	_, exit, pairs, err := runExternal(context.Background(), w, "", testMount(),
		[]string{"git", "status", "--porcelain"}, nil)
	if err != nil {
		t.Fatalf("git status 失败了：%v", err)
	}
	if exit != 0 {
		t.Fatalf("git status exit = %d", exit)
	}
	if len(pairs) != 0 {
		t.Fatalf("只读命令产出了 %d 条指令对：%+v", len(pairs), pairs)
	}
}

func TestEffectForCurlIsTier2(t *testing.T) {
	args := []string{"curl", "-X", "POST", "https://example.test/x"}
	effects := effectFor("curl", args, ".", resourceState{valid: true}, resourceState{valid: true})
	if len(effects) != 1 {
		t.Fatalf("effects = %+v，想要恰好 1 条", effects)
	}
	effect := effects[0]
	if effect.Tier != 2 || effect.Resource != "net" {
		t.Fatalf("effect = %+v，想要 tier 2 的 net", effect)
	}
	if effect.Compensation != "" {
		t.Fatalf("tier 2 不该有补偿动作：%q", effect.Compensation)
	}
	if !strings.Contains(effect.Identity, "curl") {
		t.Fatalf("Identity = %q，想要命令行原文", effect.Identity)
	}
	if effect.Why == "" {
		t.Fatal("tier 2 必须写 Why")
	}
}

func TestEffectForGitPushIsTier2(t *testing.T) {
	state := resourceState{valid: true, head: "head", dirty: ""}
	effects := effectFor("git", []string{"git", "push", "origin", "main"}, ".", state, state)
	if len(effects) != 1 {
		t.Fatalf("effects = %+v，想要 1 条 push 效果", effects)
	}
	if effects[0].Tier != 2 || effects[0].Compensation != "" {
		t.Fatalf("push 的效果 = %+v，想要 tier 2 且没有补偿", effects[0])
	}
	if !strings.Contains(effects[0].Why, "远端") {
		t.Fatalf("Why = %q，要说清远端不可见", effects[0].Why)
	}
}

func TestObservationsSwallowErrors(t *testing.T) {
	requireGit(t)
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	_, exit, pairs, err := runExternal(context.Background(), w, "", testMount(),
		[]string{"git", "status", "--porcelain"}, nil)
	if err != nil {
		t.Fatalf("观察失败把用户的命令变成了错误：%v", err)
	}
	if exit == 0 {
		t.Fatal("在没有仓库的目录里 git status 应当失败")
	}
	if len(pairs) != 0 {
		t.Fatalf("看不见仓库却记了 %d 条效果：%+v", len(pairs), pairs)
	}
}

func TestEffectForGitDirtyWarns(t *testing.T) {
	before := resourceState{valid: true, head: "old", dirty: " M a.txt\n"}
	after := resourceState{valid: true, head: "new", dirty: " M a.txt\n"}
	effects := effectFor("git", []string{"git", "commit", "-m", "x"}, "sub", before, after)
	if len(effects) != 1 {
		t.Fatalf("effects = %+v", effects)
	}
	if !strings.Contains(effects[0].Why, "reset --hard") {
		t.Fatalf("Why = %q，必须提醒 reset --hard 会冲掉未提交的改动", effects[0].Why)
	}
	if !strings.Contains(effects[0].Compensation, "sub") {
		t.Fatalf("Compensation = %q，应当带视角路径", effects[0].Compensation)
	}
}
