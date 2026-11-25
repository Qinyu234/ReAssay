package executor

func (__ractx *_rae5da76cdCtx) _rae5da76cdStep2() {
	__ractx.v2 = map[string]bool{}
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdRangeValue4() {
	__ractx.t6 = __ractx.v1.Tools()
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdStep6() {
	__ractx.v2[__ractx.v3.Name] = true
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdCond8() bool {
	return __ractx.v3.Description == "" || len(__ractx.v3.Parameters) == 0
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdStep10() {
	__ractx.v0.Fatalf("description or parameters are empty for tool %q", __ractx.v3.Name)
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdThen9() {
	__ractx._rae5da76cdStep10()
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdIf7() {
	if __ractx._rae5da76cdCond8() {
		__ractx._rae5da76cdThen9()
	}
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdLoop5() {
	__ractx._rae5da76cdStep6()
	__ractx._rae5da76cdIf7()
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdRange3() {
	__ractx._rae5da76cdRangeValue4()
	for _, __ractx.v3 = range __ractx.t6 {
		if _rae5da76cdRunLoop(1, func() {
			__ractx._rae5da76cdLoop5()
		}) {
			return
		}
	}
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdRangeValue12() {
	__ractx.t7 = []string{"bash", "read", "write", "edit", "todo"}
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdCond15() bool {
	return !__ractx.v2[__ractx.v4]
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdStep17() {
	__ractx.v0.Fatalf("tool catalog is missing %q: %v", __ractx.v4, __ractx.v2)
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdThen16() {
	__ractx._rae5da76cdStep17()
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdIf14() {
	if __ractx._rae5da76cdCond15() {
		__ractx._rae5da76cdThen16()
	}
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdLoop13() {
	__ractx._rae5da76cdIf14()
}
func (__ractx *_rae5da76cdCtx) _rae5da76cdRange11() {
	__ractx._rae5da76cdRangeValue12()
	for _, __ractx.v4 = range __ractx.t7 {
		if _rae5da76cdRunLoop(2, func() {
			__ractx._rae5da76cdLoop13()
		}) {
			return
		}
	}
}
func (__ractx *_rae5da76cdCtx) execute() {
	__ractx._rae5da76cdStep1()
	__ractx._rae5da76cdStep2()
	__ractx._rae5da76cdRange3()
	__ractx._rae5da76cdRange11()
}

var _rae5da76cdReturn = &struct{}{}

type _rae5da76cdLoop struct {
	id        int
	breakLoop bool
}

func _rae5da76cdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
