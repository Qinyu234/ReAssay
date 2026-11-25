package bash

import "reflect"

func (__ractx *_racc903eb9Ctx) _racc903eb9Cond29() bool {
	return !reflect.DeepEqual(__ractx.v9, []string{"a/b", "a/dst", "a/moved"})
}
func (__ractx *_racc903eb9Ctx) _racc903eb9IfInit30() {
	__ractx.v9, _ = __ractx.v1.List()
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Step32() {
	__ractx.v0.Fatalf("list = %v", __ractx.v9)
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Then31() {
	__ractx._racc903eb9Step32()
}
func (__ractx *_racc903eb9Ctx) _racc903eb9If28() {
	__ractx._racc903eb9IfInit30()
	if __ractx._racc903eb9Cond29() {
		__ractx._racc903eb9Then31()
	}
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Cond34() bool {
	return __ractx.v11 != nil || __ractx.v10 != "x"
}
func (__ractx *_racc903eb9Ctx) _racc903eb9IfInit35() {
	__ractx.v10, __ractx.v11 = __ractx.v1.Read("a/dst")
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Step37() {
	__ractx.v0.Fatalf("a/dst = %q, %v", __ractx.v10, __ractx.v11)
}
func (__ractx *_racc903eb9Ctx) _racc903eb9Then36() {
	__ractx._racc903eb9Step37()
}
func (__ractx *_racc903eb9Ctx) _racc903eb9If33() {
	__ractx._racc903eb9IfInit35()
	if __ractx._racc903eb9Cond34() {
		__ractx._racc903eb9Then36()
	}
}
func (__ractx *_racc903eb9Ctx) execute() {
	__ractx._racc903eb9Step1()
	__ractx._racc903eb9If2()
	__ractx._racc903eb9If6()
	__ractx._racc903eb9If11()
	__ractx._racc903eb9Range16()
	__ractx._racc903eb9If28()
	__ractx._racc903eb9If33()
}

var _racc903eb9Return = &struct{}{}

type _racc903eb9Loop struct {
	id        int
	breakLoop bool
}

func _racc903eb9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racc903eb9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racc903eb9Return {
		panic(value)
	}
}
func _racc903eb9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racc903eb9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _racc903eb9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racc903eb9Loop)
	if !_racc903eb9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racc903eb9LoopMatches(signal _racc903eb9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
