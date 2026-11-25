package world

import "reflect"

func (__ractx *_raf76339f2Ctx) _raf76339f2Then19() {
	__ractx._raf76339f2Step20()
}
func (__ractx *_raf76339f2Ctx) _raf76339f2If17() {
	if __ractx._raf76339f2Cond18() {
		__ractx._raf76339f2Then19()
	}
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Cond22() bool {
	return !reflect.DeepEqual(__ractx.v4["z.bin"], []byte{1, 2}) || string(__ractx.v4["a/b.txt"]) != "hello"
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Step24() {
	__ractx.v0.Fatalf("snapshot = %v", __ractx.v4)
}
func (__ractx *_raf76339f2Ctx) _raf76339f2Then23() {
	__ractx._raf76339f2Step24()
}
func (__ractx *_raf76339f2Ctx) _raf76339f2If21() {
	if __ractx._raf76339f2Cond22() {
		__ractx._raf76339f2Then23()
	}
}
func (__ractx *_raf76339f2Ctx) execute() {
	__ractx._raf76339f2Step1()
	__ractx._raf76339f2If2()
	__ractx._raf76339f2If7()
	__ractx._raf76339f2Step12()
	__ractx._raf76339f2If13()
	__ractx._raf76339f2If17()
	__ractx._raf76339f2If21()
}

var _raf76339f2Return = &struct{}{}

type _raf76339f2Loop struct {
	id        int
	breakLoop bool
}

func _raf76339f2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf76339f2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf76339f2Return {
		panic(value)
	}
}
func _raf76339f2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf76339f2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf76339f2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf76339f2Loop)
	if !_raf76339f2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf76339f2LoopMatches(signal _raf76339f2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf76339f2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf76339f2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
