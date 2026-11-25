package world

import (
	"errors"
	"os/exec"
	"path/filepath"
	"testing"
)

func _ra5bc24b09RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5bc24b09RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5bc24b09RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5bc24b09Loop)
	if !_ra5bc24b09LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5bc24b09LoopMatches(signal _ra5bc24b09Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5bc24b09All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5bc24b09Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func assertFileSymlinkRejected(t *testing.T, w *World, outside string) {
	__ractx := &_rae64cb89bCtx{v0: t, v1: w, v2: outside}
	defer func() {
		value := recover()
		_rae64cb89bRecoverReturn(value)
	}()
	defer func() {
		_rae64cb89bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae64cb89bCtx struct {
	v0     *testing.T
	v1     *World
	v2     string
	v3     string
	v4     string
	v5     []byte
	v6     error
	v7     error
	v8     []string
	v9     error
	v10    string
	defers []func()
	t12    []string
}

func (__ractx *_rae64cb89bCtx) _rae64cb89bStep1() {
	__ractx.v0.Helper()
	__ractx.v3 = filepath.Join(__ractx.v2, "secret.txt")
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bStep2() {
	__ractx.v4 = filepath.Join(__ractx.v1.Root(), "file-link.txt")
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bCond4() bool {
	return __ractx.v6 == nil
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bIfInit5() {
	__ractx.v5, __ractx.v6 = exec.Command("cmd", "/c", "mklink", __ractx.v4, __ractx.v3).CombinedOutput()
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bCond8() bool {
	return !errors.Is(__ractx.v7, ErrEscapes)
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bIfInit9() {
	_, __ractx.v7 = __ractx.v1.Read("file-link.txt")
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bStep11() {
	__ractx.v0.Fatalf("Read(file symlink) = %v, want ErrEscapes", __ractx.v7)
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bThen10() {
	__ractx._rae64cb89bStep11()
}
