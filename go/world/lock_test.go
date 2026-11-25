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
		t.Skip("helper test that runs in a subprocess")
	}
	path := filepath.Join(t.TempDir(), "lock")
	held := newFileLock(path)
	if err := held.acquire(time.Second); err != nil {
		t.Fatalf("parent acquires lock: %v", err)
	}
	defer held.release()

	cmd := exec.Command(os.Args[0], "-test.run=TestLockHelper", "-test.v")
	cmd.Env = append(os.Environ(), "WORLD_LOCK_HELPER=1", "WORLD_LOCK_PATH="+path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child should report that the lock is unavailable, but failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "LOCKED") {
		t.Fatalf("child output does not contain LOCKED:\n%s", out)
	}
}

func TestLockHelper(t *testing.T) {
	if os.Getenv("WORLD_LOCK_HELPER") == "" {
		t.Skip("only runs in the subprocess started by TestLockIsHeldAcrossProcesses")
	}
	other := newFileLock(os.Getenv("WORLD_LOCK_PATH"))
	if err := other.acquire(300 * time.Millisecond); err != nil {
		fmt.Println("LOCKED:", err)
		return
	}
	other.release()
	t.Fatal("child should not acquire the lock while the parent holds it")
}
