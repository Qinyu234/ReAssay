package executor

import "reassay/world"

func (__ractx *_ra15e3049Ctx) _ra15e3049If32() {
	__ractx._ra15e3049IfInit34()
	if __ractx._ra15e3049Cond33() {
		__ractx._ra15e3049Then35()
	}
}
func (__ractx *_ra15e3049Ctx) _ra15e3049Then31() {
	__ractx._ra15e3049If32()
}
func (__ractx *_ra15e3049Ctx) _ra15e3049If29() {
	if __ractx._ra15e3049Cond30() {
		__ractx._ra15e3049Then31()
	}
}
func (__ractx *_ra15e3049Ctx) execute() {
	{
		__ractx.v5 = *new(struct {
			Command string `json:"command"`
		})
	}
	__ractx._ra15e3049If1()
	__ractx._ra15e3049If5()
	__ractx._ra15e3049Step8()
	__ractx._ra15e3049If9()
	{
		__ractx.v9 = *new([]world.Op)
	}
	__ractx._ra15e3049Range12()
	__ractx._ra15e3049Step20()
	__ractx._ra15e3049If21()
	__ractx._ra15e3049If25()
	__ractx._ra15e3049If29()
	{
		__ractx.t4 = *__ractx.v0
		panic(_ra15e3049Return)
	}
}

var _ra15e3049Return = &struct{}{}

type _ra15e3049Loop struct {
	id        int
	breakLoop bool
}

func _ra15e3049RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra15e3049RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra15e3049Return {
		panic(value)
	}
}
func _ra15e3049RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra15e3049RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra15e3049RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra15e3049Loop)
	if !_ra15e3049LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra15e3049LoopMatches(signal _ra15e3049Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra15e3049All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra15e3049Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
