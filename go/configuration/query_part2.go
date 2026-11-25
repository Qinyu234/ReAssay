package configuration

import "fmt"

func (__ractx *_rafa753030Ctx) _rafa753030Then11() {
	{
		__ractx.t3, __ractx.t4 = cloneRevision(__ractx.v7), nil
		panic(_rafa753030Return)
	}
}
func (__ractx *_rafa753030Ctx) _rafa753030If9() {
	if __ractx._rafa753030Cond10() {
		__ractx._rafa753030Then11()
	}
}
func (__ractx *_rafa753030Ctx) _rafa753030Loop8() {
	__ractx._rafa753030If9()
}
func (__ractx *_rafa753030Ctx) _rafa753030Range6() {
	__ractx._rafa753030RangeValue7()
	for _, __ractx.v7 = range __ractx.t9 {
		if _rafa753030RunLoop(1, func() {
			__ractx._rafa753030Loop8()
		}) {
			return
		}
	}
}
func (__ractx *_rafa753030Ctx) execute() {
	__ractx._rafa753030Step1()
	{
		deferFn := __ractx.v0.mu.RUnlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rafa753030Step2()
	__ractx._rafa753030If3()
	__ractx._rafa753030Range6()
	{
		__ractx.t3, __ractx.t4 = Revision{}, fmt.Errorf("%w: revision %d for %s", ErrNotFound, __ractx.v2, __ractx.v1)
		panic(_rafa753030Return)
	}
}

var _rafa753030Return = &struct{}{}

type _rafa753030Loop struct {
	id        int
	breakLoop bool
}

func _rafa753030RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafa753030RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafa753030Return {
		panic(value)
	}
}
func _rafa753030RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafa753030RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafa753030RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafa753030Loop)
	if !_rafa753030LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafa753030LoopMatches(signal _rafa753030Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafa753030All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafa753030Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
