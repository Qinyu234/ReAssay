package bash

import (
	osexec "os/exec"
	"reassay/world"
	"strings"
	"testing"
)

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := osexec.LookPath("git"); err != nil {
		t.Skipf("git is not available on this machine: %v", err)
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
	runGit(t, dir, "-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "-m", "one")
	return runGit(t, dir, "rev-parse", "HEAD")
}
func TestEffectIsRecorded(t *testing.T) {
	__ractx := &_raf82e4b8Ctx{v0: t}
	defer func() {
		value := recover()
		_raf82e4b8RecoverReturn(value)
	}()
	defer func() {
		_raf82e4b8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf82e4b8Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     string
	v4     error
	v5     []string
	v6     int
	v7     []world.Pair
	v8     world.Op
	v9     world.Effect
	v10    string
	defers []func()
	t12    []string
}

func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step1() {
	requireGit(__ractx.v0)
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Then4() {
	__ractx._raf82e4b8Step5()
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8If2() {
	if __ractx._raf82e4b8Cond3() {
		__ractx._raf82e4b8Then4()
	}
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step6() {
	__ractx.v3 = initRepo(__ractx.v0, __ractx.v1)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Cond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8IfInit9() {
	__ractx.v4 = __ractx.v1.WriteBytes("b.txt", []byte("two\n"))
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_raf82e4b8Ctx) _raf82e4b8Then10() {
	__ractx._raf82e4b8Step11()
}
