package configuration_test

import "reassay/configuration"

func (__ractx *_ra348818c8Ctx) _ra348818c8If22() {
	if __ractx._ra348818c8Cond23() {
		__ractx._ra348818c8Then24()
	}
}
func (__ractx *_ra348818c8Ctx) _ra348818c8RangeValue27() {
	__ractx.t12 = []string{"low", "medium", "high"}
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Cond30() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra348818c8Ctx) _ra348818c8IfInit31() {
	_, _, __ractx.v9 = __ractx.v1.Create("Thinking",
		configuration.Revision{Params: configuration.Params{Thinking: __ractx.v8}})
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Step33() {
	__ractx.v0.Fatalf("Create thinking %q: %v", __ractx.v8, __ractx.v9)
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Then32() {
	__ractx._ra348818c8Step33()
}
func (__ractx *_ra348818c8Ctx) _ra348818c8If29() {
	__ractx._ra348818c8IfInit31()
	if __ractx._ra348818c8Cond30() {
		__ractx._ra348818c8Then32()
	}
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Loop28() {
	__ractx._ra348818c8If29()
}
func (__ractx *_ra348818c8Ctx) _ra348818c8Range26() {
	__ractx._ra348818c8RangeValue27()
	for _, __ractx.v8 = range __ractx.t12 {
		if _ra348818c8RunLoop(2, func() {
			__ractx._ra348818c8Loop28()
		}) {
			return
		}
	}
}
func (__ractx *_ra348818c8Ctx) execute() {
	__ractx._ra348818c8Step1()
	__ractx._ra348818c8Step2()
	__ractx._ra348818c8Range3()
	__ractx._ra348818c8Step7()
	__ractx._ra348818c8If8()
	__ractx._ra348818c8If12()
	__ractx._ra348818c8Step16()
	__ractx._ra348818c8Step17()
	__ractx._ra348818c8If18()
	__ractx._ra348818c8If22()
	__ractx._ra348818c8Range26()
}

var _ra348818c8Return = &struct{}{}

type _ra348818c8Loop struct {
	id        int
	breakLoop bool
}

func _ra348818c8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra348818c8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra348818c8Return {
		panic(value)
	}
}
func _ra348818c8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra348818c8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra348818c8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra348818c8Loop)
	if !_ra348818c8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
