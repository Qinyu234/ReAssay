package world

type _ra198a249bLoop struct {
	id        int
	breakLoop bool
}

func _ra198a249bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra198a249bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra198a249bReturn {
		panic(value)
	}
}
func _ra198a249bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra198a249bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra198a249bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra198a249bLoop)
	if !_ra198a249bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra198a249bLoopMatches(signal _ra198a249bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra198a249bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra198a249bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (w *World) WriteBytes(relative string, content []byte) (result1 error) {
	__ractx := &_ra7cce4c1aCtx{v0: w, v1: relative, v2: content}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra7cce4c1aRecoverReturn(value)
	}()
	defer func() {
		_ra7cce4c1aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra7cce4c1aCtx struct {
	v0     *World
	v1     string
	v2     []byte
	t3     error
	v4     string
	v5     error
	v6     error
	v7     error
	defers []func()
}

func (__ractx *_ra7cce4c1aCtx) _ra7cce4c1aStep1() {
	__ractx.v4, __ractx.v5 = __ractx.v0.resolve(__ractx.v1, true)
}
func (__ractx *_ra7cce4c1aCtx) _ra7cce4c1aCond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra7cce4c1aCtx) _ra7cce4c1aThen4() {
	{
		__ractx.t3 = __ractx.v5
		panic(_ra7cce4c1aReturn)
	}
}
func (__ractx *_ra7cce4c1aCtx) _ra7cce4c1aIf2() {
	if __ractx._ra7cce4c1aCond3() {
		__ractx._ra7cce4c1aThen4()
	}
}
