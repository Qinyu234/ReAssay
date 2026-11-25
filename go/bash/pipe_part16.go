package bash

import (
	"fmt"
	"strconv"
)

func _raf4dcfcb1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf4dcfcb1Return {
		panic(value)
	}
}
func _raf4dcfcb1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf4dcfcb1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf4dcfcb1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf4dcfcb1Loop)
	if !_raf4dcfcb1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf4dcfcb1LoopMatches(signal _raf4dcfcb1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf4dcfcb1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf4dcfcb1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseHeadTailFilter(verb string, args []string) (result1 stage, result2 error) {
	__ractx := &_ra8b9d1b51Ctx{v0: verb, v1: args}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra8b9d1b51RecoverReturn(value)
	}()
	defer func() {
		_ra8b9d1b51RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8b9d1b51Ctx struct {
	v0     string
	v1     []string
	t2     stage
	t3     error
	v4     stage
	v5     uint64
	v6     error
	defers []func()
}

func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51Step1() {
	__ractx.v4 = stage{verb: __ractx.v0, count: 10, tail: __ractx.v0 == "tail"}
}
func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51Case3() bool {
	return len(__ractx.v1) == 0
}
func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51CaseBody4() {
	{
		__ractx.t2, __ractx.t3 = __ractx.v4, nil
		panic(_ra8b9d1b51Return)
	}
}
func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51Case5() bool {
	return len(__ractx.v1) == 2 && __ractx.v1[0] == "-n"
}
func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51Step7() {
	__ractx.v5, __ractx.v6 = strconv.ParseUint(__ractx.v1[1], 10, 64)
}
func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51Then10() {
	{
		__ractx.t2, __ractx.t3 = stage{}, fmt.Errorf("%s needs a line count", __ractx.v0)
		panic(_ra8b9d1b51Return)
	}
}
