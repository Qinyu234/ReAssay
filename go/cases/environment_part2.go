package cases

import "path/filepath"

func (__ractx *_rad13ea11dCtx) _rad13ea11dRange11() {
	__ractx._rad13ea11dRangeValue12()
	for __ractx.v9, __ractx.v10 = range __ractx.t15 {
		if _rad13ea11dRunLoop(2, func() {
			__ractx._rad13ea11dLoop13()
		}) {
			return
		}
	}
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dCond16() bool {
	return __ractx.v1 != ""
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dStep18() {
	setEnv(__ractx.v3, "CARGO_TARGET_DIR", filepath.Join(__ractx.v1, ".reassay-build", "cargo-target"))
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dThen17() {
	__ractx._rad13ea11dStep18()
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dIf15() {
	if __ractx._rad13ea11dCond16() {
		__ractx._rad13ea11dThen17()
	}
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dRangeValue20() {
	__ractx.t16 = __ractx.v0.Env
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dStep22() {
	setEnv(__ractx.v3, __ractx.v11, __ractx.v12)
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dLoop21() {
	__ractx._rad13ea11dStep22()
}
func (__ractx *_rad13ea11dCtx) _rad13ea11dRange19() {
	__ractx._rad13ea11dRangeValue20()
	for __ractx.v11, __ractx.v12 = range __ractx.t16 {
		if _rad13ea11dRunLoop(3, func() {
			__ractx._rad13ea11dLoop21()
		}) {
			return
		}
	}
}
func (__ractx *_rad13ea11dCtx) execute() {
	__ractx._rad13ea11dStep1()
	__ractx._rad13ea11dRange2()
	__ractx._rad13ea11dStep10()
	__ractx._rad13ea11dRange11()
	__ractx._rad13ea11dIf15()
	__ractx._rad13ea11dRange19()
	{
		__ractx.t2 = sortedEnv(__ractx.v3)
		panic(_rad13ea11dReturn)
	}
}

var _rad13ea11dReturn = &struct{}{}

type _rad13ea11dLoop struct {
	id        int
	breakLoop bool
}

func _rad13ea11dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad13ea11dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad13ea11dReturn {
		panic(value)
	}
}
func _rad13ea11dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad13ea11dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad13ea11dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad13ea11dLoop)
	if !_rad13ea11dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
