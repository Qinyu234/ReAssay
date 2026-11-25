package bash

func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase30() {
	if __ractx._raf8b42cfaCase18() {
		__ractx._raf8b42cfaCaseBody19()
		return
	} else {
		__ractx._raf8b42cfaCase29()
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase31() {
	if __ractx._raf8b42cfaCase16() {
		__ractx._raf8b42cfaCaseBody17()
		return
	} else {
		__ractx._raf8b42cfaCase30()
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase32() {
	if __ractx._raf8b42cfaCase14() {
		__ractx._raf8b42cfaCaseBody15()
		return
	} else {
		__ractx._raf8b42cfaCase31()
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase33() {
	if __ractx._raf8b42cfaCase12() {
		__ractx._raf8b42cfaCaseBody13()
		return
	} else {
		__ractx._raf8b42cfaCase32()
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase34() {
	if __ractx._raf8b42cfaCase10() {
		__ractx._raf8b42cfaCaseBody11()
		return
	} else {
		__ractx._raf8b42cfaCase33()
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase35() {
	if __ractx._raf8b42cfaCase8() {
		__ractx._raf8b42cfaCaseBody9()
		return
	} else {
		__ractx._raf8b42cfaCase34()
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase36() {
	if __ractx._raf8b42cfaCase6() {
		__ractx._raf8b42cfaCaseBody7()
		return
	} else {
		__ractx._raf8b42cfaCase35()
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase37() {
	if __ractx._raf8b42cfaCase4() {
		__ractx._raf8b42cfaCaseBody5()
		return
	} else {
		__ractx._raf8b42cfaCase36()
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase38() {
	if __ractx._raf8b42cfaCase2() {
		__ractx._raf8b42cfaCaseBody3()
		return
	} else {
		__ractx._raf8b42cfaCase37()
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaSwitch1() {
	__ractx.t3 = __ractx.v0
	__ractx._raf8b42cfaCase38()
}
func (__ractx *_raf8b42cfaCtx) execute() {
	__ractx._raf8b42cfaSwitch1()
	{
		__ractx.t1 = "token"
		panic(_raf8b42cfaReturn)
	}
}

var _raf8b42cfaReturn = &struct{}{}

type _raf8b42cfaLoop struct {
	id        int
	breakLoop bool
}

func _raf8b42cfaRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
