package bash

func (__ractx *_ra658bad95Ctx) _ra658bad95If20() {
	if __ractx._ra658bad95Cond21() {
		__ractx._ra658bad95Then22()
	}
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Cond25() bool {
	return __ractx.v7
}
func (__ractx *_ra658bad95Ctx) _ra658bad95IfInit26() {
	__ractx.v7, _ = __ractx.v2.ExistsFile("a/b")
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Step28() {
	__ractx.v0.Fatalf("%s: a/b must not be created", __ractx.v1)
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Then27() {
	__ractx._ra658bad95Step28()
}
func (__ractx *_ra658bad95Ctx) _ra658bad95If24() {
	__ractx._ra658bad95IfInit26()
	if __ractx._ra658bad95Cond25() {
		__ractx._ra658bad95Then27()
	}
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Cond30() bool {
	return __ractx.v8
}
func (__ractx *_ra658bad95Ctx) _ra658bad95IfInit31() {
	__ractx.v8, _ = __ractx.v2.IsDir("a")
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Step33() {
	__ractx.v0.Fatalf("%s: parent directory a must not be created", __ractx.v1)
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Then32() {
	__ractx._ra658bad95Step33()
}
func (__ractx *_ra658bad95Ctx) _ra658bad95If29() {
	__ractx._ra658bad95IfInit31()
	if __ractx._ra658bad95Cond30() {
		__ractx._ra658bad95Then32()
	}
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Loop3() {
	__ractx._ra658bad95Step4()
	__ractx._ra658bad95If5()
	__ractx._ra658bad95Step9()
	__ractx._ra658bad95If10()
	__ractx._ra658bad95Step14()
	__ractx._ra658bad95Step15()
	__ractx._ra658bad95If16()
	__ractx._ra658bad95If20()
	__ractx._ra658bad95If24()
	__ractx._ra658bad95If29()
}
func (__ractx *_ra658bad95Ctx) _ra658bad95Range1() {
	__ractx._ra658bad95RangeValue2()
	for _, __ractx.v1 = range __ractx.t10 {
		if _ra658bad95RunLoop(1, func() {
			__ractx._ra658bad95Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra658bad95Ctx) execute() {
	__ractx._ra658bad95Range1()
}

var _ra658bad95Return = &struct{}{}

type _ra658bad95Loop struct {
	id        int
	breakLoop bool
}

func _ra658bad95RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra658bad95RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra658bad95Return {
		panic(value)
	}
}
