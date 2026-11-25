package bash

import (
	"os"
	osexec "os/exec"
	"path/filepath"
	"reassay/world"
	"runtime"
	"testing"
)

func _raedc44319RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raedc44319Loop)
	if !_raedc44319LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raedc44319LoopMatches(signal _raedc44319Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raedc44319All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raedc44319Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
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
		t.Skipf("this environment cannot create links (%v): %s", err, output)
	}
}
func TestScanLinksFindsLinks(t *testing.T) {
	__ractx := &_raf40752f5Ctx{v0: t}
	defer func() {
		value := recover()
		_raf40752f5RecoverReturn(value)
	}()
	defer func() {
		_raf40752f5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf40752f5Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     []string
	defers []func()
}

func (__ractx *_raf40752f5Ctx) _raf40752f5Step1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Then4() {
	__ractx._raf40752f5Step5()
}
func (__ractx *_raf40752f5Ctx) _raf40752f5If2() {
	if __ractx._raf40752f5Cond3() {
		__ractx._raf40752f5Then4()
	}
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Step6() {
	__ractx.v3, __ractx.v2 = scanLinks(__ractx.v1)
}
func (__ractx *_raf40752f5Ctx) _raf40752f5Cond8() bool {
	return __ractx.v2 != nil
}
