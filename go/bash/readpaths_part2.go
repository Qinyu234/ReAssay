package bash

import "sort"

func (__ractx *_rac005f248Ctx) _rac005f248Range13() {
	__ractx._rac005f248RangeValue14()
	for __ractx.v8 = range __ractx.t10 {
		if _rac005f248RunLoop(1, func() {
			__ractx._rac005f248Loop15()
		}) {
			return
		}
	}
}
func (__ractx *_rac005f248Ctx) _rac005f248Step17() {
	sort.Strings(__ractx.v7)
}
func (__ractx *_rac005f248Ctx) execute() {
	__ractx._rac005f248If1()
	__ractx._rac005f248Step4()
	__ractx._rac005f248If5()
	__ractx._rac005f248Step8()
	__ractx._rac005f248If9()
	__ractx._rac005f248Step12()
	__ractx._rac005f248Range13()
	__ractx._rac005f248Step17()
	{
		__ractx.t3 = __ractx.v7
		panic(_rac005f248Return)
	}
}

var _rac005f248Return = &struct{}{}

type _rac005f248Loop struct {
	id        int
	breakLoop bool
}

func _rac005f248RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac005f248RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac005f248Return {
		panic(value)
	}
}
func _rac005f248RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac005f248RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac005f248RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac005f248Loop)
	if !_rac005f248LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac005f248LoopMatches(signal _rac005f248Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac005f248All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac005f248Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func mountAt(cwd string) (result1 Mount, result2 bool) {
	__ractx := &_ra6bcaccbaCtx{v0: cwd}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra6bcaccbaRecoverReturn(value)
	}()
	defer func() {
		_ra6bcaccbaRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
