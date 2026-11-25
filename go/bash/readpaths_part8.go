package bash

func _rad90a9f7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad90a9f7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad90a9f7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad90a9f7Loop)
	if !_rad90a9f7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad90a9f7LoopMatches(signal _rad90a9f7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad90a9f7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad90a9f7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (r *readPaths) dir(arg string) {
	__ractx := &_ra867987f2Ctx{v0: r, v1: arg}
	defer func() {
		value := recover()
		_ra867987f2RecoverReturn(value)
	}()
	defer func() {
		_ra867987f2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra867987f2Ctx struct {
	v0     *readPaths
	v1     string
	v2     string
	v3     error
	v4     bool
	defers []func()
}

func (__ractx *_ra867987f2Ctx) _ra867987f2Step1() {
	__ractx.v2, __ractx.v3 = __ractx.v0.mount.Relative(__ractx.v0.cwd, __ractx.v1, __ractx.v1)
}
func (__ractx *_ra867987f2Ctx) _ra867987f2Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra867987f2Ctx) _ra867987f2Then4() {
	{
		panic(_ra867987f2Return)
	}
}
func (__ractx *_ra867987f2Ctx) _ra867987f2If2() {
	if __ractx._ra867987f2Cond3() {
		__ractx._ra867987f2Then4()
	}
}
func (__ractx *_ra867987f2Ctx) _ra867987f2Step5() {
	__ractx.v4, __ractx.v3 = __ractx.v0.world.IsDir(__ractx.v2)
}
func (__ractx *_ra867987f2Ctx) _ra867987f2Cond7() bool {
	return __ractx.v3 != nil || !__ractx.v4
}
func (__ractx *_ra867987f2Ctx) _ra867987f2Then8() {
	{
		panic(_ra867987f2Return)
	}
}
func (__ractx *_ra867987f2Ctx) _ra867987f2If6() {
	if __ractx._ra867987f2Cond7() {
		__ractx._ra867987f2Then8()
	}
}
func (__ractx *_ra867987f2Ctx) _ra867987f2Step9() {
	__ractx.v0.seen[__ractx.v2] = true
}
