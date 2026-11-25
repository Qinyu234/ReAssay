package kernel

func (__ractx *_raaa02c83dCtx) execute() {
	__ractx._raaa02c83dStep1()
	__ractx._raaa02c83dIf2()
	__ractx._raaa02c83dIf5()
	__ractx._raaa02c83dStep8()
	__ractx._raaa02c83dIf9()
	__ractx._raaa02c83dStep12()
	__ractx._raaa02c83dIf13()
	__ractx._raaa02c83dIf17()
	__ractx._raaa02c83dStep21()
	__ractx._raaa02c83dIf22()
	__ractx._raaa02c83dStep26()
	__ractx._raaa02c83dIf27()
	__ractx._raaa02c83dStep30()
	__ractx._raaa02c83dIf31()
	{
		__ractx.t2, __ractx.t3 = __ractx.v0.recordReconcileLocked(__ractx.v1,
			__ractx.v12, __ractx.v7, __ractx.v13, __ractx.v9)
		panic(_raaa02c83dReturn)
	}
}

var _raaa02c83dReturn = &struct{}{}

type _raaa02c83dLoop struct {
	id        int
	breakLoop bool
}

func _raaa02c83dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raaa02c83dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raaa02c83dReturn {
		panic(value)
	}
}
func _raaa02c83dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raaa02c83dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raaa02c83dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raaa02c83dLoop)
	if !_raaa02c83dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raaa02c83dLoopMatches(signal _raaa02c83dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raaa02c83dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raaa02c83dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
