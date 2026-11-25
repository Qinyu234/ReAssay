package bash

import "strings"

func (__ractx *_rab0780e1Ctx) execute() {
	__ractx._rab0780e1If1()
	__ractx._rab0780e1If5()
	__ractx._rab0780e1If9()
	{
		__ractx.t3 = strings.TrimSpace(string(__ractx.v0[__ractx.v1:__ractx.v2]))
		panic(_rab0780e1Return)
	}
}

var _rab0780e1Return = &struct{}{}

type _rab0780e1Loop struct {
	id        int
	breakLoop bool
}

func _rab0780e1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab0780e1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab0780e1Return {
		panic(value)
	}
}
func _rab0780e1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab0780e1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab0780e1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab0780e1Loop)
	if !_rab0780e1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab0780e1LoopMatches(signal _rab0780e1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab0780e1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab0780e1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func operatorOf(kind Kind) (result1 Op, result2 bool) {
	__ractx := &_raef701ec4Ctx{v0: kind}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_raef701ec4RecoverReturn(value)
	}()
	defer func() {
		_raef701ec4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raef701ec4Ctx struct {
	v0     Kind
	t1     Op
	t2     bool
	defers []func()
	t4     Kind
}

func (__ractx *_raef701ec4Ctx) _raef701ec4Case2() bool {
	return __ractx.t4 == And
}
func (__ractx *_raef701ec4Ctx) _raef701ec4CaseBody3() {
	{
		__ractx.t1, __ractx.t2 = OpAnd, true
		panic(_raef701ec4Return)
	}
}
