package bash

func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Step14() {
	__ractx.v0.Fatalf("mid-word ! was treated as an operator: %+v", __ractx.v1[0])
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Then13() {
	__ractx._ra50b9d0a6Step14()
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6If11() {
	if __ractx._ra50b9d0a6Cond12() {
		__ractx._ra50b9d0a6Then13()
	}
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Step15() {
	__ractx.v1 = parseAtoms(__ractx.v0, "! ( echo a )")
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Cond17() bool {
	return __ractx.v1[0].negate
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Step19() {
	__ractx.v0.Fatal("! before ( ) must not negate the first inner atom")
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Then18() {
	__ractx._ra50b9d0a6Step19()
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6If16() {
	if __ractx._ra50b9d0a6Cond17() {
		__ractx._ra50b9d0a6Then18()
	}
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Cond21() bool {
	return !__ractx.v1[1].leave.negate
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Step23() {
	__ractx.v0.Fatal("! before ( ) must negate the group marker")
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6Then22() {
	__ractx._ra50b9d0a6Step23()
}
func (__ractx *_ra50b9d0a6Ctx) _ra50b9d0a6If20() {
	if __ractx._ra50b9d0a6Cond21() {
		__ractx._ra50b9d0a6Then22()
	}
}
func (__ractx *_ra50b9d0a6Ctx) execute() {
	__ractx._ra50b9d0a6Step1()
	__ractx._ra50b9d0a6If2()
	__ractx._ra50b9d0a6If6()
	__ractx._ra50b9d0a6Step10()
	__ractx._ra50b9d0a6If11()
	__ractx._ra50b9d0a6Step15()
	__ractx._ra50b9d0a6If16()
	__ractx._ra50b9d0a6If20()
}

var _ra50b9d0a6Return = &struct{}{}

type _ra50b9d0a6Loop struct {
	id        int
	breakLoop bool
}

func _ra50b9d0a6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra50b9d0a6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra50b9d0a6Return {
		panic(value)
	}
}
func _ra50b9d0a6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra50b9d0a6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra50b9d0a6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra50b9d0a6Loop)
	if !_ra50b9d0a6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
