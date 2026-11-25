package world

func (__ractx *_ra4de2023bCtx) _ra4de2023bThen17() {
	__ractx._ra4de2023bStep18()
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bIf15() {
	if __ractx._ra4de2023bCond16() {
		__ractx._ra4de2023bThen17()
	}
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bLoop4() {
	__ractx._ra4de2023bIf5()
	__ractx._ra4de2023bStep10()
	__ractx._ra4de2023bIf11()
	__ractx._ra4de2023bIf15()
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bRange2() {
	__ractx._ra4de2023bRangeValue3()
	for _, __ractx.v3 = range __ractx.t10 {
		if _ra4de2023bRunLoop(1, func() {
			__ractx._ra4de2023bLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bStep19() {
	__ractx.v7, __ractx.v8 = __ractx.v1.List()
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bCond21() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bStep23() {
	__ractx.v0.Fatalf("list: %v", __ractx.v8)
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bThen22() {
	__ractx._ra4de2023bStep23()
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bIf20() {
	if __ractx._ra4de2023bCond21() {
		__ractx._ra4de2023bThen22()
	}
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bCond25() bool {
	return len(__ractx.v7) != len(__ractx.v2)
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bStep27() {
	__ractx.v0.Fatalf("list has %d files, want %d: %v", len(__ractx.v7), len(__ractx.v2), __ractx.v7)
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bThen26() {
	__ractx._ra4de2023bStep27()
}
func (__ractx *_ra4de2023bCtx) _ra4de2023bIf24() {
	if __ractx._ra4de2023bCond25() {
		__ractx._ra4de2023bThen26()
	}
}
func (__ractx *_ra4de2023bCtx) execute() {
	__ractx._ra4de2023bStep1()
	__ractx._ra4de2023bRange2()
	__ractx._ra4de2023bStep19()
	__ractx._ra4de2023bIf20()
	__ractx._ra4de2023bIf24()
}

var _ra4de2023bReturn = &struct{}{}

type _ra4de2023bLoop struct {
	id        int
	breakLoop bool
}

func _ra4de2023bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4de2023bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4de2023bReturn {
		panic(value)
	}
}
func _ra4de2023bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4de2023bRecoverLoop(id, recover())
	}()
	fn()
	return
}
