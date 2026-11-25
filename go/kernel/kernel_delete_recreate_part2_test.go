package kernel

func (__ractx *_ra800222dfCtx) _ra800222dfStep21() {
	__ractx.v0.Fatalf("content after recreation = %q", __ractx.v5)
}
func (__ractx *_ra800222dfCtx) _ra800222dfThen20() {
	__ractx._ra800222dfStep21()
}
func (__ractx *_ra800222dfCtx) _ra800222dfIf17() {
	__ractx._ra800222dfIfInit19()
	if __ractx._ra800222dfCond18() {
		__ractx._ra800222dfThen20()
	}
}
func (__ractx *_ra800222dfCtx) _ra800222dfCond23() bool {
	return __ractx.v1.World().IsHidden("a.txt")
}
func (__ractx *_ra800222dfCtx) _ra800222dfStep25() {
	__ractx.v0.Fatal("still in the hidden area after recreation")
}
func (__ractx *_ra800222dfCtx) _ra800222dfThen24() {
	__ractx._ra800222dfStep25()
}
func (__ractx *_ra800222dfCtx) _ra800222dfIf22() {
	if __ractx._ra800222dfCond23() {
		__ractx._ra800222dfThen24()
	}
}
func (__ractx *_ra800222dfCtx) execute() {
	__ractx._ra800222dfStep1()
	__ractx._ra800222dfIf2()
	__ractx._ra800222dfIf7()
	__ractx._ra800222dfIf12()
	__ractx._ra800222dfIf17()
	__ractx._ra800222dfIf22()
}

var _ra800222dfReturn = &struct{}{}

type _ra800222dfLoop struct {
	id        int
	breakLoop bool
}

func _ra800222dfRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra800222dfRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra800222dfReturn {
		panic(value)
	}
}
func _ra800222dfRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra800222dfRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra800222dfRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra800222dfLoop)
	if !_ra800222dfLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra800222dfLoopMatches(signal _ra800222dfLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra800222dfAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra800222dfAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
