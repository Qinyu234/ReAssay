package desktop

import (
	"context"
	"strings"
	"testing"
)

func (__ractx *_ra78aefcfaCtx) _ra78aefcfaCond9() bool {
	return _raAny(func() bool {
		return __ractx.v4 != "msedge"
	}, func() bool {
		return len(__ractx.v5) != 1
	}, func() bool {
		return !strings.HasPrefix(__ractx.v5[0], "--app=http://127.0.0.1:")
	})
}
func (__ractx *_ra78aefcfaCtx) _ra78aefcfaStep11() {
	__ractx.v0.Fatalf("launch = %q %q", __ractx.v4, __ractx.v5)
}
func (__ractx *_ra78aefcfaCtx) _ra78aefcfaThen10() {
	__ractx._ra78aefcfaStep11()
}
func (__ractx *_ra78aefcfaCtx) _ra78aefcfaIf8() {
	if __ractx._ra78aefcfaCond9() {
		__ractx._ra78aefcfaThen10()
	}
}
func (__ractx *_ra78aefcfaCtx) execute() {
	__ractx._ra78aefcfaStep1()
	__ractx._ra78aefcfaStep2()
	{
		deferFn := __ractx.v3
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	{
		__ractx.v4 = *new(string)
	}
	{
		__ractx.v5 = *new([]string)
	}
	__ractx._ra78aefcfaStep3()
	__ractx._ra78aefcfaIf4()
	__ractx._ra78aefcfaIf8()
}

var _ra78aefcfaReturn = &struct{}{}

type _ra78aefcfaLoop struct {
	id        int
	breakLoop bool
}

func _ra78aefcfaRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra78aefcfaRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra78aefcfaReturn {
		panic(value)
	}
}
func _ra78aefcfaRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra78aefcfaRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra78aefcfaRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra78aefcfaLoop)
	if !_ra78aefcfaLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra78aefcfaLoopMatches(signal _ra78aefcfaLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra78aefcfaAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra78aefcfaAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRunRejectsNonLoopback(t *testing.T) {
	err := Run(context.Background(), Config{StaticDir: t.TempDir(), Addr: "0.0.0.0:0", NoBrowser: true})
	if err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("error = %v", err)
	}
}
