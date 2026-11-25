package store

import "testing"

func (__ractx *_rad4a4d484Ctx) execute() {
	__ractx._rad4a4d484Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rad4a4d484Step2()
	__ractx._rad4a4d484If3()
	__ractx._rad4a4d484Step7()
	__ractx._rad4a4d484If8()
	__ractx._rad4a4d484Step12()
	__ractx._rad4a4d484If13()
	__ractx._rad4a4d484Step17()
	__ractx._rad4a4d484If18()
	__ractx._rad4a4d484If22()
	__ractx._rad4a4d484Step26()
	__ractx._rad4a4d484If27()
	__ractx._rad4a4d484If31()
	__ractx._rad4a4d484Step35()
}

var _rad4a4d484Return = &struct{}{}

type _rad4a4d484Loop struct {
	id        int
	breakLoop bool
}

func _rad4a4d484RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad4a4d484RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad4a4d484Return {
		panic(value)
	}
}
func _rad4a4d484RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad4a4d484RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad4a4d484RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad4a4d484Loop)
	if !_rad4a4d484LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad4a4d484LoopMatches(signal _rad4a4d484Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad4a4d484All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad4a4d484Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCreateChildLineage(t *testing.T) {
	__ractx := &_rabbfe11bbCtx{v0: t}
	defer func() {
		value := recover()
		_rabbfe11bbRecoverReturn(value)
	}()
	defer func() {
		_rabbfe11bbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
