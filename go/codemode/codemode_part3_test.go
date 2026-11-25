package codemode

import "testing"

var _ra138900fReturn = &struct{}{}

type _ra138900fLoop struct {
	id        int
	breakLoop bool
}

func _ra138900fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra138900fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra138900fReturn {
		panic(value)
	}
}
func _ra138900fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra138900fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra138900fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra138900fLoop)
	if !_ra138900fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra138900fLoopMatches(signal _ra138900fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra138900fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra138900fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCompileDigestChangesWithPrincipalAndSource(t *testing.T) {
	__ractx := &_ra65e486b3Ctx{v0: t}
	defer func() {
		value := recover()
		_ra65e486b3RecoverReturn(value)
	}()
	defer func() {
		_ra65e486b3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra65e486b3Ctx struct {
	v0     *testing.T
	v1     *Program
	v2     error
	v3     *Program
	v4     *Program
	defers []func()
}

func (__ractx *_ra65e486b3Ctx) _ra65e486b3Step1() {
	__ractx.v1, __ractx.v2 = Compile("user-1", "echo hi > a.txt")
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3Then4() {
	__ractx._ra65e486b3Step5()
}
func (__ractx *_ra65e486b3Ctx) _ra65e486b3If2() {
	if __ractx._ra65e486b3Cond3() {
		__ractx._ra65e486b3Then4()
	}
}
