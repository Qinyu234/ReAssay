package world

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLockIsHeldAcrossProcesses(t *testing.T) {
	if os.Getenv("WORLD_LOCK_HELPER") != "" {
		t.Skip("这是子进程里的辅助测试")
	}
	path := filepath.Join(t.TempDir(), "lock")
	held := newFileLock(path)
	if err := held.acquire(time.Second); err != nil {
		t.Fatalf("父进程拿锁：%v", err)
	}
	defer held.release()

	cmd := exec.Command(os.Args[0], "-test.run=TestLockHelper", "-test.v")
	cmd.Env = append(os.Environ(), "WORLD_LOCK_HELPER=1", "WORLD_LOCK_PATH="+path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("子进程应当报告拿不到锁，却失败了：%v\n%s", err, out)
	}
	if !strings.Contains(string(out), "LOCKED") {
		t.Fatalf("子进程输出里没有 LOCKED：\n%s", out)
	}
}

func TestLockHelper(t *testing.T) {
	if os.Getenv("WORLD_LOCK_HELPER") == "" {
		t.Skip("只在 TestLockIsHeldAcrossProcesses 起的子进程里跑")
	}
	other := newFileLock(os.Getenv("WORLD_LOCK_PATH"))
	if err := other.acquire(300 * time.Millisecond); err != nil {
		fmt.Println("LOCKED:", err)
		return
	}
	other.release()
	t.Fatal("父进程持锁时子进程不该拿到")
}
