package modelserver

type _raf1a530daCtx struct {
	v0     *ChatRequest
	t1     error
	defers []func()
}

func (__ractx *_raf1a530daCtx) _raf1a530daCond2() bool {
	return __ractx.v0.Provider == "" || __ractx.v0.Model == ""
}
func (__ractx *_raf1a530daCtx) _raf1a530daThen3() {
	{
		__ractx.t1 = fail(errInvalid, "provider and model are required")
		panic(_raf1a530daReturn)
	}
}
func (__ractx *_raf1a530daCtx) _raf1a530daIf1() {
	if __ractx._raf1a530daCond2() {
		__ractx._raf1a530daThen3()
	}
}
func (__ractx *_raf1a530daCtx) _raf1a530daCond5() bool {
	return len(__ractx.v0.Messages) == 0 && __ractx.v0.System == ""
}
func (__ractx *_raf1a530daCtx) _raf1a530daThen6() {
	{
		__ractx.t1 = fail(errInvalid, "messages or system are required")
		panic(_raf1a530daReturn)
	}
}
func (__ractx *_raf1a530daCtx) _raf1a530daIf4() {
	if __ractx._raf1a530daCond5() {
		__ractx._raf1a530daThen6()
	}
}
func (__ractx *_raf1a530daCtx) execute() {
	__ractx._raf1a530daIf1()
	__ractx._raf1a530daIf4()
	{
		__ractx.t1 = nil
		panic(_raf1a530daReturn)
	}
}

var _raf1a530daReturn = &struct{}{}

type _raf1a530daLoop struct {
	id        int
	breakLoop bool
}

func _raf1a530daRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf1a530daRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf1a530daReturn {
		panic(value)
	}
}
func _raf1a530daRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf1a530daRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf1a530daRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf1a530daLoop)
	if !_raf1a530daLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf1a530daLoopMatches(signal _raf1a530daLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf1a530daAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
