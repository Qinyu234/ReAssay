package kernel

func (__ractx *_ra79d38aedCtx) _ra79d38aedStep16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedThen15() {
	__ractx._ra79d38aedStep16()
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedIf13() {
	if __ractx._ra79d38aedCond14() {
		__ractx._ra79d38aedThen15()
	}
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedCond18() bool {
	return len(__ractx.v4) != 1
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedStep20() {
	__ractx.v0.Fatalf("no change, but there are %d records", len(__ractx.v4))
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedThen19() {
	__ractx._ra79d38aedStep20()
}
func (__ractx *_ra79d38aedCtx) _ra79d38aedIf17() {
	if __ractx._ra79d38aedCond18() {
		__ractx._ra79d38aedThen19()
	}
}
func (__ractx *_ra79d38aedCtx) execute() {
	__ractx._ra79d38aedStep1()
	__ractx._ra79d38aedIf2()
	__ractx._ra79d38aedIf7()
	__ractx._ra79d38aedStep12()
	__ractx._ra79d38aedIf13()
	__ractx._ra79d38aedIf17()
}

var _ra79d38aedReturn = &struct{}{}

type _ra79d38aedLoop struct {
	id        int
	breakLoop bool
}

func _ra79d38aedRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra79d38aedRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra79d38aedReturn {
		panic(value)
	}
}
func _ra79d38aedRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra79d38aedRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra79d38aedRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra79d38aedLoop)
	if !_ra79d38aedLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra79d38aedLoopMatches(signal _ra79d38aedLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra79d38aedAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra79d38aedAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
