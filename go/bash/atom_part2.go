package bash

func (__ractx *_ra42451709Ctx) _ra42451709Then15() {
	__ractx._ra42451709Step16()
}
func (__ractx *_ra42451709Ctx) _ra42451709If13() {
	if __ractx._ra42451709Cond14() {
		__ractx._ra42451709Then15()
	}
}
func (__ractx *_ra42451709Ctx) _ra42451709Cond18() bool {
	return __ractx.v16
}
func (__ractx *_ra42451709Ctx) _ra42451709Step20() {
	__ractx.v12 = 1
}
func (__ractx *_ra42451709Ctx) _ra42451709Then19() {
	__ractx._ra42451709Step20()
}
func (__ractx *_ra42451709Ctx) _ra42451709If17() {
	if __ractx._ra42451709Cond18() {
		__ractx._ra42451709Then19()
		return
	} else {
		__ractx._ra42451709Else21()
	}
}
func (__ractx *_ra42451709Ctx) _ra42451709Step22() {
	__ractx.v12 = 0
}
func (__ractx *_ra42451709Ctx) _ra42451709Else21() {
	__ractx._ra42451709Step22()
}
func (__ractx *_ra42451709Ctx) _ra42451709Then11() {
	__ractx._ra42451709Step12()
	__ractx._ra42451709If13()
	__ractx._ra42451709If17()
}
func (__ractx *_ra42451709Ctx) _ra42451709If9() {
	if __ractx._ra42451709Cond10() {
		__ractx._ra42451709Then11()
	}
}
func (__ractx *_ra42451709Ctx) _ra42451709Step23() {
	__ractx.v2.record(__ractx.v12, __ractx.v15)
}
func (__ractx *_ra42451709Ctx) execute() {
	__ractx._ra42451709If1()
	__ractx._ra42451709Range4()
	__ractx._ra42451709Step8()
	__ractx._ra42451709If9()
	__ractx._ra42451709Step23()
	{
		__ractx.t5, __ractx.t6, __ractx.t7, __ractx.t8,
			__ractx.t9 = __ractx.v11, __ractx.v12, __ractx.v13, __ractx.v14, __ractx.v15
		panic(_ra42451709Return)
	}
}

var _ra42451709Return = &struct{}{}

type _ra42451709Loop struct {
	id        int
	breakLoop bool
}

func _ra42451709RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra42451709RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra42451709Return {
		panic(value)
	}
}
func _ra42451709RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra42451709RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra42451709RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra42451709Loop)
	if !_ra42451709LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
