package persona

func (__ractx *_ra9335b1afCtx) _ra9335b1afIfInit48() {
	_, __ractx.v10 = __ractx.v1.Skill("custom", 3)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep50() {
	__ractx.v0.Fatalf("a missing revision should return NotFound, got %v", __ractx.v10)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afThen49() {
	__ractx._ra9335b1afStep50()
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afIf46() {
	__ractx._ra9335b1afIfInit48()
	if __ractx._ra9335b1afCond47() {
		__ractx._ra9335b1afThen49()
	}
}
func (__ractx *_ra9335b1afCtx) execute() {
	__ractx._ra9335b1afStep1()
	__ractx._ra9335b1afStep2()
	__ractx._ra9335b1afIf3()
	__ractx._ra9335b1afIf7()
	__ractx._ra9335b1afStep11()
	__ractx._ra9335b1afStep12()
	__ractx._ra9335b1afStep13()
	__ractx._ra9335b1afIf14()
	__ractx._ra9335b1afIf18()
	__ractx._ra9335b1afStep22()
	__ractx._ra9335b1afIf23()
	__ractx._ra9335b1afIf27()
	__ractx._ra9335b1afStep31()
	__ractx._ra9335b1afIf32()
	__ractx._ra9335b1afIf36()
	__ractx._ra9335b1afIf41()
	__ractx._ra9335b1afIf46()
}

var _ra9335b1afReturn = &struct{}{}

type _ra9335b1afLoop struct {
	id        int
	breakLoop bool
}

func _ra9335b1afRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9335b1afRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9335b1afReturn {
		panic(value)
	}
}
func _ra9335b1afRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9335b1afRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9335b1afRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9335b1afLoop)
	if !_ra9335b1afLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9335b1afLoopMatches(signal _ra9335b1afLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9335b1afAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9335b1afAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
