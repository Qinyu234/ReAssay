package main

func (__ractx *_ra3415f256Ctx) _ra3415f256If15() {
	if __ractx._ra3415f256Cond16() {
		__ractx._ra3415f256Then17()
	}
}
func (__ractx *_ra3415f256Ctx) _ra3415f256RangeValue20() {
	__ractx.t11 = __ractx.v3
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Cond23() bool {
	return __ractx.v8.Type != "read"
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Then24() {
	panic(_ra3415f256Loop{id: 2, breakLoop: false})
}
func (__ractx *_ra3415f256Ctx) _ra3415f256If22() {
	if __ractx._ra3415f256Cond23() {
		__ractx._ra3415f256Then24()
	}
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Cond26() bool {
	return _raAny(func() bool {
		return __ractx.v8.Read == nil
	}, func() bool {
		return __ractx.v8.Read.Path !=
			"a.txt"
	}, func() bool {
		return __ractx.v8.Read.Via != "read"
	}, func() bool {
		return __ractx.v8.Read.Call != "c1"
	})
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Step28() {
	__ractx.v0.Fatalf("read event mapping is wrong: %+v", __ractx.v8.Read)
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Then27() {
	__ractx._ra3415f256Step28()
}
func (__ractx *_ra3415f256Ctx) _ra3415f256If25() {
	if __ractx._ra3415f256Cond26() {
		__ractx._ra3415f256Then27()
	}
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Loop21() {
	__ractx._ra3415f256If22()
	__ractx._ra3415f256If25()
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Range19() {
	__ractx._ra3415f256RangeValue20()
	for _, __ractx.v8 = range __ractx.t11 {
		if _ra3415f256RunLoop(2, func() {
			__ractx._ra3415f256Loop21()
		}) {
			return
		}
	}
}
func (__ractx *_ra3415f256Ctx) execute() {
	__ractx._ra3415f256Step1()
	__ractx._ra3415f256Step2()
	__ractx._ra3415f256Step3()
	__ractx._ra3415f256Step4()
	__ractx._ra3415f256Range5()
	__ractx._ra3415f256Step14()
	__ractx._ra3415f256If15()
	__ractx._ra3415f256Range19()
}

var _ra3415f256Return = &struct{}{}

type _ra3415f256Loop struct {
	id        int
	breakLoop bool
}

func _ra3415f256RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3415f256RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3415f256Return {
		panic(value)
	}
}
func _ra3415f256RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3415f256RecoverLoop(id, recover())
	}()
	fn()
	return
}
