package bash

import (
	"reassay/world"
	"strings"
)

func (__ractx *_ra90f58311Ctx) _ra90f58311Case27() bool {
	return __ractx.t11 == "net"
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Step29() {
	__ractx.v9 = append(__ractx.v9, world.Effect{Tier: 2,
		Resource: "net", Identity: strings.Join(__ractx.v1, " "),
		Why: "changes on a remote system are neither observable nor compensable"})
}
func (__ractx *_ra90f58311Ctx) _ra90f58311CaseBody28() {
	__ractx._ra90f58311Step29()
}
func (__ractx *_ra90f58311Ctx) _ra90f58311SwitchEnd30() {
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Case31() {
	if __ractx._ra90f58311Case27() {
		__ractx._ra90f58311CaseBody28()
		return
	} else {
		__ractx._ra90f58311SwitchEnd30()
	}
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Case32() {
	if __ractx._ra90f58311Case21() {
		__ractx._ra90f58311CaseBody22()
		return
	} else {
		__ractx._ra90f58311Case31()
	}
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Case33() {
	if __ractx._ra90f58311Case11() {
		__ractx._ra90f58311CaseBody12()
		return
	} else {
		__ractx._ra90f58311Case32()
	}
}
func (__ractx *_ra90f58311Ctx) _ra90f58311Switch10() {
	__ractx.t11 = __ractx.v6
	__ractx._ra90f58311Case33()
}
func (__ractx *_ra90f58311Ctx) execute() {
	__ractx._ra90f58311Step1()
	__ractx._ra90f58311If2()
	__ractx._ra90f58311Step5()
	__ractx._ra90f58311If6()
	{
		__ractx.v9 = *new([]world.Effect)
	}
	__ractx._ra90f58311Switch10()
	{
		__ractx.t5 = __ractx.v9
		panic(_ra90f58311Return)
	}
}

var _ra90f58311Return = &struct{}{}

type _ra90f58311Loop struct {
	id        int
	breakLoop bool
}

func _ra90f58311RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra90f58311RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra90f58311Return {
		panic(value)
	}
}
func _ra90f58311RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra90f58311RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra90f58311RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra90f58311Loop)
	if !_ra90f58311LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
