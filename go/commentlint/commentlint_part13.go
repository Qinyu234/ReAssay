package commentlint

func (__ractx *_radb82c5fdCtx) _radb82c5fdStep41() {
	__ractx.v4++
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdSwitchDefault40() {
	__ractx._radb82c5fdStep41()
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCase42() {
	if __ractx._radb82c5fdCase25() {
		__ractx._radb82c5fdCaseBody26()
		return
	} else {
		__ractx._radb82c5fdSwitchDefault40()
	}
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCase43() {
	if __ractx._radb82c5fdCase16() {
		__ractx._radb82c5fdCaseBody17()
		return
	} else {
		__ractx._radb82c5fdCase42()
	}
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCase44() {
	if __ractx._radb82c5fdCase13() {
		__ractx._radb82c5fdCaseBody14()
		return
	} else {
		__ractx._radb82c5fdCase43()
	}
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCase45() {
	if __ractx._radb82c5fdCase10() {
		__ractx._radb82c5fdCaseBody11()
		return
	} else {
		__ractx._radb82c5fdCase44()
	}
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCase46() {
	if __ractx._radb82c5fdCase7() {
		__ractx._radb82c5fdCaseBody8()
		return
	} else {
		__ractx._radb82c5fdCase45()
	}
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdSwitch6() {
	__ractx._radb82c5fdCase46()
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdLoop5() {
	__ractx._radb82c5fdSwitch6()
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdFor2() {
	__ractx._radb82c5fdInit3()
	for __ractx._radb82c5fdCond4() {
		if _radb82c5fdRunLoop(1, func() {
			__ractx._radb82c5fdLoop5()
		}) {
			return
		}
	}
}
func (__ractx *_radb82c5fdCtx) execute() {
	__ractx._radb82c5fdStep1()
	__ractx._radb82c5fdFor2()
	{
		__ractx.t2 = __ractx.v3
		panic(_radb82c5fdReturn)
	}
}

var _radb82c5fdReturn = &struct{}{}

type _radb82c5fdLoop struct {
	id        int
	breakLoop bool
}

func _radb82c5fdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _radb82c5fdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _radb82c5fdReturn {
		panic(value)
	}
}
