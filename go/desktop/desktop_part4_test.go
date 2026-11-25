package desktop

import (
	"bytes"
	"context"
	"testing"
)

func _rad1cdafdcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad1cdafdcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad1cdafdcReturn {
		panic(value)
	}
}
func _rad1cdafdcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad1cdafdcRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad1cdafdcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad1cdafdcLoop)
	if !_rad1cdafdcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad1cdafdcLoopMatches(signal _rad1cdafdcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad1cdafdcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad1cdafdcAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRunNoBrowser(t *testing.T) {
	__ractx := &_ra344d0bd7Ctx{v0: t}
	defer func() {
		value := recover()
		_ra344d0bd7RecoverReturn(value)
	}()
	defer func() {
		_ra344d0bd7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra344d0bd7Ctx struct {
	v0     *testing.T
	v1     string
	v2     context.Context
	v3     context.CancelFunc
	v4     bytes.Buffer
	v5     bytes.Buffer
	v6     error
	defers []func()
}

func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7Step1() {
	__ractx.v1 = __ractx.v0.TempDir()
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7Step2() {
	__ractx.v2, __ractx.v3 = context.WithCancel(context.Background())
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7Step3() {
	__ractx.v3()
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7Step4() {
	__ractx.v6 = Run(__ractx.v2, Config{StaticDir: __ractx.v1,
		Addr: "127.0.0.1:0", NoBrowser: true, Stdout: &__ractx.v4, Stderr: &__ractx.v5})
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7Cond6() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra344d0bd7Ctx) _ra344d0bd7Step8() {
	__ractx.v0.Fatal(__ractx.v6)
}
