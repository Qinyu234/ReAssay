package bash

// 世界之外的效果：观察点、描述构造、以及「观察失败不许拖垮用户的命令」。
//
// 这些测试不联网：curl 只测描述构造（effectFor），不真的发请求。

import (
	"context"
	osexec "os/exec"
	"strings"
	"testing"

	"reassay/world"
)

// requireGit 在没有 git 的机器上跳过：效果观察依赖它，但这不该让别的测试红。
func requireGit(t *testing.T) {
	t.Helper()
	if _, err := osexec.LookPath("git"); err != nil {
		t.Skipf("这台机器上没有 git：%v", err)
	}
}

// runGit 在测试里直接跑 git（建仓库、提交），不走 runExternal：这些是布置，
// 不是被测的记账路径。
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

// initRepo 建一个有第一个提交的仓库，返回第一个提交的 HEAD。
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

// TestEffectIsRecorded 一次真的 git 提交 → 恰好一条 tier 1 效果记录，
// Before 是旧 HEAD，补偿里写着 reset --hard。
func TestEffectIsRecorded(t *testing.T) {
	requireGit(t)
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	oldHead := initRepo(t, w)

	// 第二个改动先在工作区里、并已 stage：这次只测 commit，不测 add。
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

// TestGitStatusRecordsNoEffect 只读的 git status 不产生任何效果记录。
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

// TestEffectForCurlIsTier2 描述构造：curl 一律 tier 2，补偿是空串。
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

// TestEffectForGitPushIsTier2 push 的第二重效果：即使 HEAD 没变也要记 tier 2。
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

// TestObservationsSwallowErrors 观察失败不能拖垮用户的命令：
// 在没有仓库的目录里跑 git，仍然返回 git 自己的退出码，err 为 nil。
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

// TestEffectForGitDirtyWarns 跑之前工作区是脏的：补偿必须说 reset --hard 会吃掉它。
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
