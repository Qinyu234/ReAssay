package localtoken_test

import "reassay/localtoken"

func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Step19() {
	__ractx.v5, __ractx.v3 = localtoken.Ensure(__ractx.v1)
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Cond21() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Step23() {
	__ractx.v0.Fatalf("get token again: %v", __ractx.v3)
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Then22() {
	__ractx._ra780e8cb7Step23()
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7If20() {
	if __ractx._ra780e8cb7Cond21() {
		__ractx._ra780e8cb7Then22()
	}
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Cond25() bool {
	return __ractx.v5 != __ractx.v2
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Step27() {
	__ractx.v0.Fatalf("restart changed the token: %s -> %s", __ractx.v2, __ractx.v5)
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Then26() {
	__ractx._ra780e8cb7Step27()
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7If24() {
	if __ractx._ra780e8cb7Cond25() {
		__ractx._ra780e8cb7Then26()
	}
}
func (__ractx *_ra780e8cb7Ctx) execute() {
	__ractx._ra780e8cb7Step1()
	__ractx._ra780e8cb7If2()
	__ractx._ra780e8cb7If6()
	__ractx._ra780e8cb7Step10()
	__ractx._ra780e8cb7If11()
	__ractx._ra780e8cb7If15()
	__ractx._ra780e8cb7Step19()
	__ractx._ra780e8cb7If20()
	__ractx._ra780e8cb7If24()
}

var _ra780e8cb7Return = &struct{}{}

type _ra780e8cb7Loop struct {
	id        int
	breakLoop bool
}

func _ra780e8cb7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra780e8cb7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra780e8cb7Return {
		panic(value)
	}
}
func _ra780e8cb7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra780e8cb7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra780e8cb7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra780e8cb7Loop)
	if !_ra780e8cb7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra780e8cb7LoopMatches(signal _ra780e8cb7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra780e8cb7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
