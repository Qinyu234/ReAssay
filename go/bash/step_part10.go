package bash

import (
	"errors"
	"fmt"
)

func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase54() {
	if __ractx._rabcf11a6dCase12() {
		__ractx._rabcf11a6dCaseBody13()
		return
	} else {
		__ractx._rabcf11a6dCase53()
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase55() {
	if __ractx._rabcf11a6dCase10() {
		__ractx._rabcf11a6dCaseBody11()
		return
	} else {
		__ractx._rabcf11a6dCase54()
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dSwitch9() {
	__ractx.t8 = __ractx.v5
	__ractx._rabcf11a6dCase55()
}
func (__ractx *_rabcf11a6dCtx) execute() {
	__ractx._rabcf11a6dStep1()
	__ractx._rabcf11a6dIf2()
	__ractx._rabcf11a6dIf5()
	__ractx._rabcf11a6dStep8()
	__ractx._rabcf11a6dSwitch9()
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("unknown intercepted command: %s", __ractx.v5)
		panic(_rabcf11a6dReturn)
	}
}

var _rabcf11a6dReturn = &struct{}{}

type _rabcf11a6dLoop struct {
	id        int
	breakLoop bool
}

func _rabcf11a6dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabcf11a6dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabcf11a6dReturn {
		panic(value)
	}
}
func _rabcf11a6dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabcf11a6dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabcf11a6dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabcf11a6dLoop)
	if !_rabcf11a6dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabcf11a6dLoopMatches(signal _rabcf11a6dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabcf11a6dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabcf11a6dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func oneArg(args []string, message string) (string, error) {
	if len(args) != 1 || args[0] == "" {
		return "", errors.New(message)
	}
	return args[0], nil
}
