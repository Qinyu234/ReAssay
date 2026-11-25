package bash

import "errors"

func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeIf25() {
	if __ractx._raa7c5eaeeCond26() {
		__ractx._raa7c5eaeeThen27()
	}
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeStep34() {
	__ractx.v9 = append(__ractx.v9, __ractx.v12)
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeLoop23() {
	__ractx._raa7c5eaeeStep24()
	__ractx._raa7c5eaeeIf25()
	__ractx._raa7c5eaeeStep34()
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeePost35() {
	__ractx.v11++
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeFor20() {
	__ractx._raa7c5eaeeInit21()
	for __ractx._raa7c5eaeeCond22() {
		if _raa7c5eaeeRunLoop(1, func() {
			__ractx._raa7c5eaeeLoop23()
		}) {
			return
		}
		__ractx._raa7c5eaeePost35()
	}
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeStep36() {
	__ractx.v10()
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeCond38() bool {
	return len(__ractx.v5) == 0
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeThen39() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("sed -i needs SCRIPT FILE")
		panic(_raa7c5eaeeReturn)
	}
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeIf37() {
	if __ractx._raa7c5eaeeCond38() {
		__ractx._raa7c5eaeeThen39()
	}
}
func (__ractx *_raa7c5eaeeCtx) execute() {
	__ractx._raa7c5eaeeIf1()
	__ractx._raa7c5eaeeStep4()
	__ractx._raa7c5eaeeStep5()
	{
		__ractx.v5 = *new([]string)
	}
	__ractx._raa7c5eaeeIf6()
	__ractx._raa7c5eaeeIf11()
	__ractx._raa7c5eaeeStep14()
	__ractx._raa7c5eaeeIf15()
	__ractx._raa7c5eaeeStep18()
	{
		__ractx.v9 = *new([]string)
	}
	__ractx._raa7c5eaeeStep19()
	__ractx._raa7c5eaeeFor20()
	__ractx._raa7c5eaeeStep36()
	__ractx._raa7c5eaeeIf37()
	{
		__ractx.t1, __ractx.t2 = &step{kind: stepSed, path: __ractx.v7, scripts: __ractx.v5}, nil
		panic(_raa7c5eaeeReturn)
	}
}

var _raa7c5eaeeReturn = &struct{}{}

type _raa7c5eaeeLoop struct {
	id        int
	breakLoop bool
}

func _raa7c5eaeeRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa7c5eaeeRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa7c5eaeeReturn {
		panic(value)
	}
}
func _raa7c5eaeeRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa7c5eaeeRecoverLoop(id, recover())
	}()
	fn()
	return
}
