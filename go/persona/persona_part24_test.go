package persona

import "errors"

func (__ractx *_ra79b106a1Ctx) _ra79b106a1If20() {
	if __ractx._ra79b106a1Cond21() {
		__ractx._ra79b106a1Then22()
	}
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Cond25() bool {
	return __ractx.v9.Revision != 2 || __ractx.v9.Prompt != "directly edited hint"
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Step27() {
	__ractx.v0.Fatalf("persona after reload = %+v", __ractx.v9)
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Then26() {
	__ractx._ra79b106a1Step27()
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1If24() {
	if __ractx._ra79b106a1Cond25() {
		__ractx._ra79b106a1Then26()
	}
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Cond29() bool {
	return !errors.Is(__ractx.v10, ErrNotFound)
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1IfInit30() {
	_, __ractx.v10 = __ractx.v1.Persona("review", 0)
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Step32() {
	__ractx.v0.Fatalf("the old persona should disappear after a full replacement, got %v", __ractx.v10)
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1Then31() {
	__ractx._ra79b106a1Step32()
}
func (__ractx *_ra79b106a1Ctx) _ra79b106a1If28() {
	__ractx._ra79b106a1IfInit30()
	if __ractx._ra79b106a1Cond29() {
		__ractx._ra79b106a1Then31()
	}
}
func (__ractx *_ra79b106a1Ctx) execute() {
	__ractx._ra79b106a1Step1()
	__ractx._ra79b106a1Step2()
	__ractx._ra79b106a1Step3()
	__ractx._ra79b106a1Step4()
	__ractx._ra79b106a1If5()
	__ractx._ra79b106a1If9()
	__ractx._ra79b106a1If14()
	__ractx._ra79b106a1Step19()
	__ractx._ra79b106a1If20()
	__ractx._ra79b106a1If24()
	__ractx._ra79b106a1If28()
}

var _ra79b106a1Return = &struct{}{}

type _ra79b106a1Loop struct {
	id        int
	breakLoop bool
}

func _ra79b106a1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra79b106a1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra79b106a1Return {
		panic(value)
	}
}
func _ra79b106a1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra79b106a1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra79b106a1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra79b106a1Loop)
	if !_ra79b106a1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra79b106a1LoopMatches(signal _ra79b106a1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
