package bash

import "errors"

func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Then35() {
	{
		__ractx.t1, __ractx.t2 = stage{}, errors.New("cut needs -f")
		panic(_ra3377a2e9Return)
	}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9If33() {
	if __ractx._ra3377a2e9Cond34() {
		__ractx._ra3377a2e9Then35()
	}
}
func (__ractx *_ra3377a2e9Ctx) execute() {
	__ractx._ra3377a2e9Step1()
	__ractx._ra3377a2e9For2()
	__ractx._ra3377a2e9If33()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_ra3377a2e9Return)
	}
}

var _ra3377a2e9Return = &struct{}{}

type _ra3377a2e9Loop struct {
	id        int
	breakLoop bool
}

func _ra3377a2e9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3377a2e9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3377a2e9Return {
		panic(value)
	}
}
func _ra3377a2e9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3377a2e9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3377a2e9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3377a2e9Loop)
	if !_ra3377a2e9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3377a2e9LoopMatches(signal _ra3377a2e9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3377a2e9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3377a2e9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseFields(list string) (result1 []int, result2 error) {
	__ractx := &_raf4dcfcb1Ctx{v0: list}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_raf4dcfcb1RecoverReturn(value)
	}()
	defer func() {
		_raf4dcfcb1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
