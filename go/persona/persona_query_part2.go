package persona

import "fmt"

func (__ractx *_ra6c951489Ctx) _ra6c951489Then13() {
	__ractx._ra6c951489Step14()
}
func (__ractx *_ra6c951489Ctx) _ra6c951489If11() {
	if __ractx._ra6c951489Cond12() {
		__ractx._ra6c951489Then13()
	}
}
func (__ractx *_ra6c951489Ctx) _ra6c951489Cond16() bool {
	return __ractx.v2 > int64(len(__ractx.v5))
}
func (__ractx *_ra6c951489Ctx) _ra6c951489Then17() {
	{
		__ractx.t3, __ractx.t4 = Persona{}, fmt.Errorf("%w: persona %q revision %d", ErrNotFound, __ractx.v1, __ractx.v2)
		panic(_ra6c951489Return)
	}
}
func (__ractx *_ra6c951489Ctx) _ra6c951489If15() {
	if __ractx._ra6c951489Cond16() {
		__ractx._ra6c951489Then17()
	}
}
func (__ractx *_ra6c951489Ctx) execute() {
	__ractx._ra6c951489If1()
	__ractx._ra6c951489If4()
	__ractx._ra6c951489Step7()
	__ractx._ra6c951489If8()
	__ractx._ra6c951489If11()
	__ractx._ra6c951489If15()
	{
		__ractx.t3, __ractx.t4 = clonePersona(__ractx.v5[__ractx.v2-1]), nil
		panic(_ra6c951489Return)
	}
}

var _ra6c951489Return = &struct{}{}

type _ra6c951489Loop struct {
	id        int
	breakLoop bool
}

func _ra6c951489RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6c951489RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6c951489Return {
		panic(value)
	}
}
func _ra6c951489RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6c951489RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6c951489RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6c951489Loop)
	if !_ra6c951489LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6c951489LoopMatches(signal _ra6c951489Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6c951489All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6c951489Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
