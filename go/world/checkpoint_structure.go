package world

func checkpointMove(pair Pair) (result1 error) {
	__ractx := &_ra7a37ebceCtx{v0: pair}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra7a37ebceRecoverReturn(value)
	}()
	defer func() {
		_ra7a37ebceRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra7a37ebceCtx struct {
	v0     Pair
	t1     error
	v2     Op
	v3     Op
	defers []func()
}

func (__ractx *_ra7a37ebceCtx) _ra7a37ebceStep1() {
	__ractx.v2, __ractx.v3 = __ractx.v0.Forward, __ractx.v0.Inverse
}
func (__ractx *_ra7a37ebceCtx) _ra7a37ebceCond3() bool {
	return _raAny(func() bool {
		return __ractx.v3.Kind != KindMv
	}, func() bool {
		return __ractx.v2.Src == ""
	}, func() bool {
		return __ractx.v2.Dst == ""
	}, func() bool {
		return __ractx.v3.Src != __ractx.v2.Dst
	}, func() bool {
		return __ractx.v3.Dst != __ractx.v2.Src
	})
}
func (__ractx *_ra7a37ebceCtx) _ra7a37ebceThen4() {
	{
		__ractx.t1 = unrecoverablePair(__ractx.v0, __ractx.v2.Src+" -> "+__ractx.v2.Dst)
		panic(_ra7a37ebceReturn)
	}
}
func (__ractx *_ra7a37ebceCtx) _ra7a37ebceIf2() {
	if __ractx._ra7a37ebceCond3() {
		__ractx._ra7a37ebceThen4()
	}
}
func (__ractx *_ra7a37ebceCtx) execute() {
	__ractx._ra7a37ebceStep1()
	__ractx._ra7a37ebceIf2()
	{
		__ractx.t1 = nil
		panic(_ra7a37ebceReturn)
	}
}

var _ra7a37ebceReturn = &struct{}{}

type _ra7a37ebceLoop struct {
	id        int
	breakLoop bool
}

func _ra7a37ebceRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7a37ebceRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7a37ebceReturn {
		panic(value)
	}
}
func _ra7a37ebceRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7a37ebceRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7a37ebceRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7a37ebceLoop)
	if !_ra7a37ebceLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7a37ebceLoopMatches(signal _ra7a37ebceLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
