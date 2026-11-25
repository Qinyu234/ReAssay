package world

import "reflect"

func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Then19() {
	__ractx._raefcfdeb8Step20()
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8If17() {
	if __ractx._raefcfdeb8Cond18() {
		__ractx._raefcfdeb8Then19()
	}
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Cond22() bool {
	return !reflect.DeepEqual(__ractx.v5, __ractx.v6)
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8IfInit23() {
	__ractx.v6 = []string{"a/b.txt"}
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Step25() {
	__ractx.v0.Fatalf("list = %v, want %v", __ractx.v5, __ractx.v6)
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8Then24() {
	__ractx._raefcfdeb8Step25()
}
func (__ractx *_raefcfdeb8Ctx) _raefcfdeb8If21() {
	__ractx._raefcfdeb8IfInit23()
	if __ractx._raefcfdeb8Cond22() {
		__ractx._raefcfdeb8Then24()
	}
}
func (__ractx *_raefcfdeb8Ctx) execute() {
	__ractx._raefcfdeb8Step1()
	__ractx._raefcfdeb8If2()
	__ractx._raefcfdeb8Step7()
	__ractx._raefcfdeb8If8()
	__ractx._raefcfdeb8If12()
	__ractx._raefcfdeb8Step16()
	__ractx._raefcfdeb8If17()
	__ractx._raefcfdeb8If21()
}

var _raefcfdeb8Return = &struct{}{}

type _raefcfdeb8Loop struct {
	id        int
	breakLoop bool
}

func _raefcfdeb8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raefcfdeb8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raefcfdeb8Return {
		panic(value)
	}
}
func _raefcfdeb8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raefcfdeb8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raefcfdeb8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raefcfdeb8Loop)
	if !_raefcfdeb8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raefcfdeb8LoopMatches(signal _raefcfdeb8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raefcfdeb8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raefcfdeb8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
