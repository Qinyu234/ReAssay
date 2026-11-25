package bash

import "fmt"

func (__ractx *_ra5b25dafCtx) _ra5b25dafCaseBody60() {
	__ractx._ra5b25dafSwitch61()
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafSwitchEnd72() {
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase73() {
	if __ractx._ra5b25dafCase59() {
		__ractx._ra5b25dafCaseBody60()
		return
	} else {
		__ractx._ra5b25dafSwitchEnd72()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase74() {
	if __ractx._ra5b25dafCase57() {
		__ractx._ra5b25dafCaseBody58()
		return
	} else {
		__ractx._ra5b25dafCase73()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase75() {
	if __ractx._ra5b25dafCase43() {
		__ractx._ra5b25dafCaseBody44()
		return
	} else {
		__ractx._ra5b25dafCase74()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase76() {
	if __ractx._ra5b25dafCase28() {
		__ractx._ra5b25dafCaseBody29()
		return
	} else {
		__ractx._ra5b25dafCase75()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase77() {
	if __ractx._ra5b25dafCase14() {
		__ractx._ra5b25dafCaseBody15()
		return
	} else {
		__ractx._ra5b25dafCase76()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase78() {
	if __ractx._ra5b25dafCase5() {
		__ractx._ra5b25dafCaseBody6()
		return
	} else {
		__ractx._ra5b25dafCase77()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase79() {
	if __ractx._ra5b25dafCase3() {
		__ractx._ra5b25dafCaseBody4()
		return
	} else {
		__ractx._ra5b25dafCase78()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafSwitch2() {
	__ractx.t19 = __ractx.v1.verb
	__ractx._ra5b25dafCase79()
}
func (__ractx *_ra5b25dafCtx) execute() {
	__ractx._ra5b25dafStep1()
	__ractx._ra5b25dafSwitch2()
	{
		__ractx.t2, __ractx.t3 = "", fmt.Errorf("pipe stage must read stdin: cat/grep/sort/uniq/cut/head/tail/wc/tee")
		panic(_ra5b25dafReturn)
	}
}

var _ra5b25dafReturn = &struct{}{}

type _ra5b25dafLoop struct {
	id        int
	breakLoop bool
}

func _ra5b25dafRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5b25dafRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5b25dafReturn {
		panic(value)
	}
}
