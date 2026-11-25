package auth

import "fmt"

func (__ractx *_ra757b6795Ctx) _ra757b6795Loop10() {
	__ractx._ra757b6795Step11()
	__ractx._ra757b6795If12()
	__ractx._ra757b6795If15()
}
func (__ractx *_ra757b6795Ctx) _ra757b6795Range8() {
	__ractx._ra757b6795RangeValue9()
	for _, __ractx.v5 = range __ractx.t9 {
		if _ra757b6795RunLoop(1, func() {
			__ractx._ra757b6795Loop10()
		}) {
			return
		}
	}
}
func (__ractx *_ra757b6795Ctx) execute() {
	__ractx._ra757b6795If1()
	__ractx._ra757b6795Step4()
	__ractx._ra757b6795If5()
	__ractx._ra757b6795Range8()
	{
		__ractx.t2 = fmt.Errorf("read denied for %q: does not match this session's read patterns %s",
			__ractx.v1, formatList(__ractx.v0.read))
		panic(_ra757b6795Return)
	}
}

var _ra757b6795Return = &struct{}{}

type _ra757b6795Loop struct {
	id        int
	breakLoop bool
}

func _ra757b6795RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra757b6795RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra757b6795Return {
		panic(value)
	}
}
func _ra757b6795RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra757b6795RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra757b6795RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra757b6795Loop)
	if !_ra757b6795LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra757b6795LoopMatches(signal _ra757b6795Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra757b6795All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra757b6795Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (r Rights) AllowsWrite(path string) (result1 error) {
	__ractx := &_ra403d870aCtx{v0: r, v1: path}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra403d870aRecoverReturn(value)
	}()
	defer func() {
		_ra403d870aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
