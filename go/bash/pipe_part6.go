package bash

import "errors"

func (__ractx *_raceec8d5eCtx) _raceec8d5eCase26() {
	if __ractx._raceec8d5eCase20() {
		__ractx._raceec8d5eCaseBody21()
		return
	} else {
		__ractx._raceec8d5eCase25()
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase27() {
	if __ractx._raceec8d5eCase18() {
		__ractx._raceec8d5eCaseBody19()
		return
	} else {
		__ractx._raceec8d5eCase26()
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase28() {
	if __ractx._raceec8d5eCase16() {
		__ractx._raceec8d5eCaseBody17()
		return
	} else {
		__ractx._raceec8d5eCase27()
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase29() {
	if __ractx._raceec8d5eCase14() {
		__ractx._raceec8d5eCaseBody15()
		return
	} else {
		__ractx._raceec8d5eCase28()
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase30() {
	if __ractx._raceec8d5eCase12() {
		__ractx._raceec8d5eCaseBody13()
		return
	} else {
		__ractx._raceec8d5eCase29()
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase31() {
	if __ractx._raceec8d5eCase10() {
		__ractx._raceec8d5eCaseBody11()
		return
	} else {
		__ractx._raceec8d5eCase30()
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase32() {
	if __ractx._raceec8d5eCase5() {
		__ractx._raceec8d5eCaseBody6()
		return
	} else {
		__ractx._raceec8d5eCase31()
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eSwitch4() {
	__ractx.t4 = __ractx.v0[0]
	__ractx._raceec8d5eCase32()
}
func (__ractx *_raceec8d5eCtx) execute() {
	__ractx._raceec8d5eIf1()
	__ractx._raceec8d5eSwitch4()
	{
		__ractx.t1, __ractx.t2 = stage{}, errors.New("pipe stage must read stdin: cat/grep/sort/uniq/cut/head/tail/wc/tee")
		panic(_raceec8d5eReturn)
	}
}

var _raceec8d5eReturn = &struct{}{}

type _raceec8d5eLoop struct {
	id        int
	breakLoop bool
}

func _raceec8d5eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raceec8d5eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raceec8d5eReturn {
		panic(value)
	}
}
func _raceec8d5eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raceec8d5eRecoverLoop(id, recover())
	}()
	fn()
	return
}
