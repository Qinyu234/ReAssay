package bash

import (
	"context"
	"os"
	osexec "os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"reassay/world"
)

// stubFingerprints 把指纹接缝换成「第 n 次返回第 n 个摘要」。
func stubFingerprints(t *testing.T, digests ...string) *int {
	t.Helper()
	original := takeFingerprint
	t.Cleanup(func() { takeFingerprint = original })
	calls := 0
	takeFingerprint = func(*world.World) (world.StateFingerprint, error) {
		digest := digests[len(digests)-1]
		if calls < len(digests) {
			digest = digests[calls]
		}
		calls++
		return world.StateFingerprint{Digest: digest}, nil
	}
	return &calls
}

// 指纹前后不一致 → 外部程序的改动不许入链：没有 pairs，链尾不动。
func TestGuardRejectsWhenStateFingerprintChanges(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	chain, err := world.OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("echo before", nil); err != nil {
		t.Fatal(err)
	}
	beforeHead, err := chain.Head()
	if err != nil {
		t.Fatal(err)
	}

	calls := stubFingerprints(t, "AAAAAAAA", "BBBBBBBB")

	_, exit, pairs, err := runExternal(context.Background(), w, "", testMount(), []string{"go", "version"}, nil)
	if err == nil {
		t.Fatal("状态指纹变了，外部程序却没有被拒绝")
	}
	if *calls != 2 {
		t.Fatalf("指纹算了 %d 次，想在跑前跑后各一次", *calls)
	}
	if len(pairs) != 0 {
		t.Fatalf("被拒绝的外部程序仍然产出了 %d 条指令对", len(pairs))
	}
	if exit != 1 {
		t.Fatalf("exit = %d, want 1", exit)
	}
	after, headErr := chain.Head()
	if headErr != nil {
		t.Fatal(headErr)
	}
	if after != beforeHead {
		t.Fatalf("链增长了：head %d -> %d", beforeHead, after)
	}
	for _, want := range []string{"状态指纹变了", "没有记入指令链", "为什么危险", "恢复"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("拒绝文案缺少 %q：\n%s", want, err)
		}
	}
}

// 指纹没变 → 照旧记账（go version 不动世界，所以 pairs 为空、退出码为 0）。
func TestGuardAllowsExternalWhenStateIsStable(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	stubFingerprints(t, "SAME")

	_, exit, pairs, err := runExternal(context.Background(), w, "", testMount(), []string{"go", "version"}, nil)
	if err != nil {
		t.Fatalf("状态没变却拒绝了：%v", err)
	}
	if exit != 0 {
		t.Fatalf("exit = %d", exit)
	}
	if len(pairs) != 0 {
		t.Fatalf("go version 不该产生指令对：%v", pairs)
	}
}

// linkCommand 是各平台创建一个链接/目录联接的命令。
func linkCommand(link, target string) []string {
	if runtime.GOOS == "windows" {
		return []string{"cmd", "/c", "mklink", "/J", link, target}
	}
	return []string{"ln", "-s", target, link}
}

func makeLink(t *testing.T, w *world.World, name string) {
	t.Helper()
	target := filepath.Join(w.Root(), "target")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	args := linkCommand(filepath.Join(w.Root(), name), target)
	cmd := osexec.Command(args[0], args[1:]...)
	cmd.Dir = w.Root()
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("这个环境创建不了链接（%v）：%s", err, output)
	}
}

// scanLinks 是独立函数，测试可以直接调：普通目录里出现链接就报出来。
func TestScanLinksFindsLinks(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	links, err := scanLinks(w)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 0 {
		t.Fatalf("空世界里有链接：%v", links)
	}

	makeLink(t, w, "evil-link")
	links, err = scanLinks(w)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links[0] != "evil-link" {
		t.Fatalf("links = %v, want [evil-link]", links)
	}
}

// 外部程序里创建链接 → 即使状态指纹没变，也必须拒绝记账。
func TestGuardRejectsNewLinks(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(w.Root(), "target")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	stubFingerprints(t, "SAME")

	args := linkCommand(filepath.Join(w.Root(), "evil-link"), target)
	output, _, pairs, err := runExternal(context.Background(), w, "", testMount(), args, nil)
	if err == nil {
		if _, statErr := os.Lstat(filepath.Join(w.Root(), "evil-link")); statErr != nil {
			t.Skipf("这个环境创建不了链接：%s", output)
		}
		t.Fatal("外部程序创建了链接，却没有被拒绝")
	}
	if len(pairs) != 0 {
		t.Fatalf("被拒绝的链接改动仍然产出了 %d 条指令对", len(pairs))
	}
	if !strings.Contains(err.Error(), "evil-link") || !strings.Contains(err.Error(), "没有记入指令链") {
		t.Fatalf("拒绝文案没有指出链接：\n%s", err)
	}
}

// markerCommand 返回一个会写文件的命令：runExternal 若没在运行前拦住，它就
// 会落盘。
func markerCommand(marker string) []string {
	if runtime.GOOS == "windows" {
		return []string{"cmd", "/c", "echo marker>" + marker}
	}
	return []string{"sh", "-c", "echo marker > " + marker}
}

// 文件数超过 REASSAY_MAX_FILES 时，程序必须还没跑就被拒绝。
func TestExternalRefusesOverFileLimitBeforeRun(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := w.WriteBytes(name, []byte(name)); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("REASSAY_MAX_FILES", "1")

	marker := "program-ran.txt"
	_, exit, pairs, err := runExternal(context.Background(), w, "", testMount(), markerCommand(marker), nil)
	if err == nil {
		t.Fatal("文件数超过上限，外部程序却没有被拒绝")
	}
	if exit != 1 {
		t.Fatalf("exit = %d, want 1", exit)
	}
	if len(pairs) != 0 {
		t.Fatalf("被拒绝的外部程序仍然产出了 %d 条指令对", len(pairs))
	}
	if _, statErr := os.Stat(filepath.Join(w.Root(), marker)); !os.IsNotExist(statErr) {
		t.Fatalf("拒绝发生之前程序已经运行了，marker 存在（stat err = %v）", statErr)
	}
	for _, want := range []string{"REASSAY_MAX_FILES", "2", "1", "程序没有运行"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("拒绝文案缺少 %q：\n%s", want, err)
		}
	}
}
