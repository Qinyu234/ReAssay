package perm

func _rae9a04ca6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae9a04ca6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae9a04ca6Return {
		panic(value)
	}
}
func _rae9a04ca6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae9a04ca6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae9a04ca6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae9a04ca6Loop)
	if !_rae9a04ca6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae9a04ca6LoopMatches(signal _rae9a04ca6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae9a04ca6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae9a04ca6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func scopeWithin(parent, child Scope) (result1 error) {
	__ractx := &_ra8e75bc19Ctx{v0: parent, v1: child}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra8e75bc19RecoverReturn(value)
	}()
	defer func() {
		_ra8e75bc19RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8e75bc19Ctx struct {
	v0     Scope
	v1     Scope
	t2     error
	v3     error
	v4     error
	v5     error
	v6     error
	defers []func()
}

func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19Step1() {
	__ractx.v0, __ractx.v3 = normalizeScope(__ractx.v0)
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19Then4() {
	{
		__ractx.t2 = __ractx.v3
		panic(_ra8e75bc19Return)
	}
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19If2() {
	if __ractx._ra8e75bc19Cond3() {
		__ractx._ra8e75bc19Then4()
	}
}
func (__ractx *_ra8e75bc19Ctx) _ra8e75bc19Step5() {
	__ractx.v1, __ractx.v3 = normalizeScope(__ractx.v1)
}
