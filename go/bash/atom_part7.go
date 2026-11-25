package bash

func _raf18aea27RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf18aea27RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf18aea27RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf18aea27Loop)
	if !_raf18aea27LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf18aea27LoopMatches(signal _raf18aea27Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf18aea27All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf18aea27Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (a Atom) record(exit int, err error) {
	__ractx := &_ra6bc44249Ctx{v0: a, v1: exit, v2: err}
	defer func() {
		value := recover()
		_ra6bc44249RecoverReturn(value)
	}()
	defer func() {
		_ra6bc44249RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6bc44249Ctx struct {
	v0     Atom
	v1     int
	v2     error
	v3     *scope
	defers []func()
}

func (__ractx *_ra6bc44249Ctx) _ra6bc44249Cond2() bool {
	return __ractx.v0.scope != nil
}
func (__ractx *_ra6bc44249Ctx) _ra6bc44249Init5() {
	__ractx.v3 = __ractx.v0.scope
}
func (__ractx *_ra6bc44249Ctx) _ra6bc44249Cond6() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra6bc44249Ctx) _ra6bc44249Step8() {
	__ractx.v3.lastExit, __ractx.v3.lastErr = __ractx.v1, __ractx.v2
}
func (__ractx *_ra6bc44249Ctx) _ra6bc44249Loop7() {
	__ractx._ra6bc44249Step8()
}
func (__ractx *_ra6bc44249Ctx) _ra6bc44249Post9() {
	__ractx.v3 = __ractx.v3.parent
}
func (__ractx *_ra6bc44249Ctx) _ra6bc44249For4() {
	__ractx._ra6bc44249Init5()
	for __ractx._ra6bc44249Cond6() {
		if _ra6bc44249RunLoop(1, func() {
			__ractx._ra6bc44249Loop7()
		}) {
			return
		}
		__ractx._ra6bc44249Post9()
	}
}
func (__ractx *_ra6bc44249Ctx) _ra6bc44249Then3() {
	__ractx._ra6bc44249For4()
}
func (__ractx *_ra6bc44249Ctx) _ra6bc44249If1() {
	if __ractx._ra6bc44249Cond2() {
		__ractx._ra6bc44249Then3()
	}
}
