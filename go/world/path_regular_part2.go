package world

import "fmt"

func (__ractx *_rafbe6e84dCtx) execute() {
	__ractx._rafbe6e84dStep1()
	__ractx._rafbe6e84dIf2()
	__ractx._rafbe6e84dIf5()
	__ractx._rafbe6e84dStep8()
	__ractx._rafbe6e84dIf9()
	__ractx._rafbe6e84dIf12()
	{
		__ractx.t1 = nil
		panic(_rafbe6e84dReturn)
	}
}

var _rafbe6e84dReturn = &struct{}{}

type _rafbe6e84dLoop struct {
	id        int
	breakLoop bool
}

func _rafbe6e84dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafbe6e84dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafbe6e84dReturn {
		panic(value)
	}
}
func _rafbe6e84dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafbe6e84dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafbe6e84dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafbe6e84dLoop)
	if !_rafbe6e84dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafbe6e84dLoopMatches(signal _rafbe6e84dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafbe6e84dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafbe6e84dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func mkdirParentError(relative string) error {
	return fmt.Errorf("mkdir: %s: parent directory missing (bash needs mkdir -p)", relative)
}
