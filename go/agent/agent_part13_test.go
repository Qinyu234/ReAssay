package agent

import (
	"os"
	"strings"
	"testing"
)

func _ra8bdea3ceRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8bdea3ceReturn {
		panic(value)
	}
}
func _ra8bdea3ceRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8bdea3ceRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8bdea3ceRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8bdea3ceLoop)
	if !_ra8bdea3ceLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8bdea3ceLoopMatches(signal _ra8bdea3ceLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8bdea3ceAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8bdea3ceAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestTruncateManyBytes(t *testing.T) {
	long := strings.Repeat("a", maxBytes*2)
	res := truncate(long)
	if !res.Truncated {
		t.Fatal("should truncate by bytes")
	}
	if len(res.Output) > maxBytes {
		t.Fatalf("kept %d bytes, over the limit", len(res.Output))
	}
	t.Cleanup(func() {
		os.Remove(res.FullPath)
	})
}
func TestTruncateKeepsShortOutput(t *testing.T) {
	__ractx := &_ra54867927Ctx{v0: t}
	defer func() {
		value := recover()
		_ra54867927RecoverReturn(value)
	}()
	defer func() {
		_ra54867927RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra54867927Ctx struct {
	v0     *testing.T
	v1     Result
	defers []func()
}

func (__ractx *_ra54867927Ctx) _ra54867927Step1() {
	__ractx.v1 = truncate("short")
}
func (__ractx *_ra54867927Ctx) _ra54867927Cond3() bool {
	return _raAny(func() bool {
		return __ractx.v1.Truncated
	}, func() bool {
		return __ractx.v1.Output != "short"
	}, func() bool {
		return __ractx.v1.FullPath != ""
	})
}
func (__ractx *_ra54867927Ctx) _ra54867927Step5() {
	__ractx.v0.Fatalf("should not be modified: %+v", __ractx.v1)
}
func (__ractx *_ra54867927Ctx) _ra54867927Then4() {
	__ractx._ra54867927Step5()
}
func (__ractx *_ra54867927Ctx) _ra54867927If2() {
	if __ractx._ra54867927Cond3() {
		__ractx._ra54867927Then4()
	}
}
func (__ractx *_ra54867927Ctx) execute() {
	__ractx._ra54867927Step1()
	__ractx._ra54867927If2()
}
