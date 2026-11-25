package executor

import "errors"

func (__ractx *_rac47696b3Ctx) _rac47696b3If9() {
	if __ractx._rac47696b3Cond10() {
		__ractx._rac47696b3Then11()
	}
}
func (__ractx *_rac47696b3Ctx) _rac47696b3Step13() {
	__ractx.v6.Denied = true
	__ractx.v6.Reason = __ractx.v7
}
func (__ractx *_rac47696b3Ctx) _rac47696b3Then7() {
	__ractx._rac47696b3Step8()
	__ractx._rac47696b3If9()
	__ractx._rac47696b3Step13()
	{
		__ractx.t4, __ractx.t5 = __ractx.v6, errors.New(__ractx.v7)
		panic(_rac47696b3Return)
	}
}
func (__ractx *_rac47696b3Ctx) _rac47696b3If5() {
	if __ractx._rac47696b3Cond6() {
		__ractx._rac47696b3Then7()
	}
}
func (__ractx *_rac47696b3Ctx) execute() {
	__ractx._rac47696b3Step1()
	__ractx._rac47696b3If2()
	__ractx._rac47696b3If5()
	{
		__ractx.t4, __ractx.t5 = __ractx.v6, nil
		panic(_rac47696b3Return)
	}
}

var _rac47696b3Return = &struct{}{}

type _rac47696b3Loop struct {
	id        int
	breakLoop bool
}

func _rac47696b3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac47696b3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac47696b3Return {
		panic(value)
	}
}
func _rac47696b3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac47696b3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac47696b3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac47696b3Loop)
	if !_rac47696b3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac47696b3LoopMatches(signal _rac47696b3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac47696b3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac47696b3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
