package bash

func _ra5f0df52dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5f0df52dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5f0df52dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5f0df52dLoop)
	if !_ra5f0df52dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5f0df52dLoopMatches(signal _ra5f0df52dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5f0df52dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5f0df52dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (m Mount) Virtual(relative string) string {
	base := m.Path()
	if relative == "" {
		return base
	}
	return base + "/" + relative
}
func (m Mount) Relative(cwd, arg, shown string) (result1 string, result2 error) {
	__ractx := &_ra8797ec6cCtx{v0: m, v1: cwd, v2: arg, v3: shown}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		_ra8797ec6cRecoverReturn(value)
	}()
	defer func() {
		_ra8797ec6cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8797ec6cCtx struct {
	v0     Mount
	v1     string
	v2     string
	v3     string
	t4     string
	t5     error
	v6     Layer
	v7     string
	v8     bool
	defers []func()
}

func (__ractx *_ra8797ec6cCtx) _ra8797ec6cStep1() {
	__ractx.v6, __ractx.v7, __ractx.v8 = __ractx.v0.Locate(__ractx.v0.Resolve(__ractx.v1, __ractx.v2))
}
func (__ractx *_ra8797ec6cCtx) _ra8797ec6cCond3() bool {
	return !__ractx.v8 || __ractx.v6 != LayerTree
}
func (__ractx *_ra8797ec6cCtx) _ra8797ec6cCond6() bool {
	return __ractx.v3 == ""
}
func (__ractx *_ra8797ec6cCtx) _ra8797ec6cStep8() {
	__ractx.v3 = __ractx.v2
}
func (__ractx *_ra8797ec6cCtx) _ra8797ec6cThen7() {
	__ractx._ra8797ec6cStep8()
}
func (__ractx *_ra8797ec6cCtx) _ra8797ec6cIf5() {
	if __ractx._ra8797ec6cCond6() {
		__ractx._ra8797ec6cThen7()
	}
}
