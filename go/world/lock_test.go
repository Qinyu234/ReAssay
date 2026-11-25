package world

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLockIsHeldAcrossProcesses(t *testing.T) {
	__ractx := &_ra60095d2cCtx{v0: t}
	defer func() {
		value := recover()
		_ra60095d2cRecoverReturn(value)
	}()
	defer func() {
		_ra60095d2cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra60095d2cCtx struct {
	v0     *testing.T
	v1     string
	v2     *fileLock
	v3     error
	v4     *exec.Cmd
	v5     []byte
	v6     error
	defers []func()
}

func (__ractx *_ra60095d2cCtx) _ra60095d2cCond2() bool {
	return os.Getenv("WORLD_LOCK_HELPER") != ""
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cStep4() {
	__ractx.v0.Skip("helper test that runs in a subprocess")
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cThen3() {
	__ractx._ra60095d2cStep4()
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cIf1() {
	if __ractx._ra60095d2cCond2() {
		__ractx._ra60095d2cThen3()
	}
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cStep5() {
	__ractx.v1 = filepath.Join(__ractx.v0.TempDir(), "lock")
	__ractx.v2 = newFileLock(__ractx.v1)
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cCond7() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cIfInit8() {
	__ractx.v3 = __ractx.v2.acquire(time.Second)
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cStep10() {
	__ractx.v0.Fatalf("parent acquires lock: %v", __ractx.v3)
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cThen9() {
	__ractx._ra60095d2cStep10()
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cIf6() {
	__ractx._ra60095d2cIfInit8()
	if __ractx._ra60095d2cCond7() {
		__ractx._ra60095d2cThen9()
	}
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cStep11() {
	__ractx.v4 = exec.Command(os.Args[0], "-test.run=TestLockHelper", "-test.v")
	__ractx.v4.Env = append(os.Environ(), "WORLD_LOCK_HELPER=1", "WORLD_LOCK_PATH="+__ractx.v1)
	__ractx.v5, __ractx.v6 = __ractx.v4.CombinedOutput()
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cCond13() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cStep15() {
	__ractx.v0.Fatalf("child should report that the lock is unavailable, but failed: %v\n%s", __ractx.v6, __ractx.v5)
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cThen14() {
	__ractx._ra60095d2cStep15()
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cIf12() {
	if __ractx._ra60095d2cCond13() {
		__ractx._ra60095d2cThen14()
	}
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cCond17() bool {
	return !strings.Contains(string(__ractx.v5), "LOCKED")
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cStep19() {
	__ractx.v0.Fatalf("child output does not contain LOCKED:\n%s", __ractx.v5)
}
