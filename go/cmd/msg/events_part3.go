package main

func (__ractx *_ra85dc77daCtx) _ra85dc77daStep35() {
	__ractx.v6[__ractx.v15-1].Input = __ractx.v1.Usage.Input
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daStep36() {
	__ractx.v6[__ractx.v15-1].Cached = __ractx.v1.Usage.CacheRead
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daStep37() {
	__ractx.v6[__ractx.v15-1].CacheWrite = __ractx.v1.Usage.CacheWrite
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daStep38() {
	__ractx.v6[__ractx.v15-1].Output = __ractx.v1.Usage.Output
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daThen32() {
	__ractx._ra85dc77daStep33()
	__ractx._ra85dc77daStep34()
	__ractx._ra85dc77daStep35()
	__ractx._ra85dc77daStep36()
	__ractx._ra85dc77daStep37()
	__ractx._ra85dc77daStep38()
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daIf29() {
	__ractx._ra85dc77daIfInit31()
	if __ractx._ra85dc77daCond30() {
		__ractx._ra85dc77daThen32()
	}
}
func (__ractx *_ra85dc77daCtx) execute() {
	__ractx._ra85dc77daStep1()
	__ractx._ra85dc77daRange2()
	__ractx._ra85dc77daIf29()
	{
		__ractx.t5 = __ractx.v6
		panic(_ra85dc77daReturn)
	}
}

var _ra85dc77daReturn = &struct{}{}

type _ra85dc77daLoop struct {
	id        int
	breakLoop bool
}

func _ra85dc77daRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra85dc77daRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra85dc77daReturn {
		panic(value)
	}
}
func _ra85dc77daRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra85dc77daRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra85dc77daRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra85dc77daLoop)
	if !_ra85dc77daLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra85dc77daLoopMatches(signal _ra85dc77daLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra85dc77daAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra85dc77daAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
