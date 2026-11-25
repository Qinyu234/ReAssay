package filesystem

func (__ractx *_ra51aaa636Ctx) _ra51aaa636Then18() {
	__ractx._ra51aaa636Step19()
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636If16() {
	if __ractx._ra51aaa636Cond17() {
		__ractx._ra51aaa636Then18()
	}
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Cond21() bool {
	return len(__ractx.v7.Files) != len(__ractx.v3.Files)
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Step23() {
	__ractx.v0.Fatalf("after undo there are %d files, seed had %d", len(__ractx.v7.Files), len(__ractx.v3.Files))
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Then22() {
	__ractx._ra51aaa636Step23()
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636If20() {
	if __ractx._ra51aaa636Cond21() {
		__ractx._ra51aaa636Then22()
	}
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636RangeValue25() {
	__ractx.t11 = __ractx.v3.Files
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Cond28() bool {
	return __ractx.v7.Files[__ractx.v8] != __ractx.v9
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Step30() {
	__ractx.v0.Fatalf("digest of %s changed after undo", __ractx.v8)
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Then29() {
	__ractx._ra51aaa636Step30()
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636If27() {
	if __ractx._ra51aaa636Cond28() {
		__ractx._ra51aaa636Then29()
	}
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Loop26() {
	__ractx._ra51aaa636If27()
}
func (__ractx *_ra51aaa636Ctx) _ra51aaa636Range24() {
	__ractx._ra51aaa636RangeValue25()
	for __ractx.v8, __ractx.v9 = range __ractx.t11 {
		if _ra51aaa636RunLoop(1, func() {
			__ractx._ra51aaa636Loop26()
		}) {
			return
		}
	}
}
func (__ractx *_ra51aaa636Ctx) execute() {
	__ractx._ra51aaa636Step1()
	__ractx._ra51aaa636If2()
	__ractx._ra51aaa636If6()
	__ractx._ra51aaa636If10()
	__ractx._ra51aaa636Step15()
	__ractx._ra51aaa636If16()
	__ractx._ra51aaa636If20()
	__ractx._ra51aaa636Range24()
}

var _ra51aaa636Return = &struct{}{}

type _ra51aaa636Loop struct {
	id        int
	breakLoop bool
}

func _ra51aaa636RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra51aaa636RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra51aaa636Return {
		panic(value)
	}
}
func _ra51aaa636RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra51aaa636RecoverLoop(id, recover())
	}()
	fn()
	return
}
