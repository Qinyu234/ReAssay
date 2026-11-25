package world

func (__ractx *_rae26cac2aCtx) _rae26cac2aIfInit15() {
	__ractx.v6 = fingerprintNow(__ractx.v0, __ractx.v1)
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aStep17() {
	__ractx.v0.Fatal("fingerprint unchanged after removing an empty directory")
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aThen16() {
	__ractx._rae26cac2aStep17()
}
func (__ractx *_rae26cac2aCtx) _rae26cac2aIf13() {
	__ractx._rae26cac2aIfInit15()
	if __ractx._rae26cac2aCond14() {
		__ractx._rae26cac2aThen16()
	}
}
func (__ractx *_rae26cac2aCtx) execute() {
	__ractx._rae26cac2aStep1()
	__ractx._rae26cac2aIf2()
	__ractx._rae26cac2aStep7()
	__ractx._rae26cac2aIf8()
	__ractx._rae26cac2aIf13()
}

var _rae26cac2aReturn = &struct{}{}

type _rae26cac2aLoop struct {
	id        int
	breakLoop bool
}

func _rae26cac2aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae26cac2aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae26cac2aReturn {
		panic(value)
	}
}
func _rae26cac2aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae26cac2aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae26cac2aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae26cac2aLoop)
	if !_rae26cac2aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae26cac2aLoopMatches(signal _rae26cac2aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae26cac2aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae26cac2aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
