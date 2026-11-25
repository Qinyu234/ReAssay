package store

func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbStep43() {
	__ractx.v0.Fatalf("session %s was not persisted: %v", __ractx.v7, __ractx.v8)
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbThen42() {
	__ractx._ra6e8e29bbStep43()
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbIf39() {
	__ractx._ra6e8e29bbIfInit41()
	if __ractx._ra6e8e29bbCond40() {
		__ractx._ra6e8e29bbThen42()
	}
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbLoop38() {
	__ractx._ra6e8e29bbIf39()
}
func (__ractx *_ra6e8e29bbCtx) _ra6e8e29bbRange36() {
	__ractx._ra6e8e29bbRangeValue37()
	for _, __ractx.v7 = range __ractx.t11 {
		if _ra6e8e29bbRunLoop(2, func() {
			__ractx._ra6e8e29bbLoop38()
		}) {
			return
		}
	}
}
func (__ractx *_ra6e8e29bbCtx) execute() {
	__ractx._ra6e8e29bbStep1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra6e8e29bbStep2()
	__ractx._ra6e8e29bbIf3()
	__ractx._ra6e8e29bbStep7()
	__ractx._ra6e8e29bbIf8()
	__ractx._ra6e8e29bbIf12()
	__ractx._ra6e8e29bbIf16()
	__ractx._ra6e8e29bbRange20()
	__ractx._ra6e8e29bbStep27()
	__ractx._ra6e8e29bbIf28()
	__ractx._ra6e8e29bbIf32()
	__ractx._ra6e8e29bbRange36()
}

var _ra6e8e29bbReturn = &struct{}{}

type _ra6e8e29bbLoop struct {
	id        int
	breakLoop bool
}

func _ra6e8e29bbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6e8e29bbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6e8e29bbReturn {
		panic(value)
	}
}
func _ra6e8e29bbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6e8e29bbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6e8e29bbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6e8e29bbLoop)
	if !_ra6e8e29bbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6e8e29bbLoopMatches(signal _ra6e8e29bbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6e8e29bbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
