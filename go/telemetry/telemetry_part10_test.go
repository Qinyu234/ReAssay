package telemetry

func (__ractx *_ra6dec83bcCtx) execute() {
	__ractx._ra6dec83bcStep1()
	__ractx._ra6dec83bcStep2()
	__ractx._ra6dec83bcIf3()
	__ractx._ra6dec83bcStep7()
	__ractx._ra6dec83bcIf8()
	__ractx._ra6dec83bcStep13()
	__ractx._ra6dec83bcIf14()
	__ractx._ra6dec83bcStep18()
	__ractx._ra6dec83bcIf19()
	__ractx._ra6dec83bcRange23()
	__ractx._ra6dec83bcIf31()
	__ractx._ra6dec83bcStep36()
	__ractx._ra6dec83bcIf37()
	__ractx._ra6dec83bcStep41()
	__ractx._ra6dec83bcIf42()
	__ractx._ra6dec83bcStep46()
	__ractx._ra6dec83bcStep47()
	__ractx._ra6dec83bcStep48()
	__ractx._ra6dec83bcIf49()
	__ractx._ra6dec83bcStep54()
	__ractx._ra6dec83bcIf55()
	__ractx._ra6dec83bcStep59()
	__ractx._ra6dec83bcIf60()
	__ractx._ra6dec83bcIf65()
	__ractx._ra6dec83bcIf70()
	__ractx._ra6dec83bcIf75()
	__ractx._ra6dec83bcIf80()
	__ractx._ra6dec83bcStep85()
	__ractx._ra6dec83bcIf86()
	__ractx._ra6dec83bcStep90()
	__ractx._ra6dec83bcIf91()
	__ractx._ra6dec83bcIf95()
	__ractx._ra6dec83bcIf100()
	__ractx._ra6dec83bcIf105()
	__ractx._ra6dec83bcIf110()
	__ractx._ra6dec83bcStep115()
	__ractx._ra6dec83bcIf116()
	__ractx._ra6dec83bcStep120()
	__ractx._ra6dec83bcIf121()
	__ractx._ra6dec83bcIf125()
	__ractx._ra6dec83bcIf130()
}

var _ra6dec83bcReturn = &struct{}{}

type _ra6dec83bcLoop struct {
	id        int
	breakLoop bool
}

func _ra6dec83bcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6dec83bcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6dec83bcReturn {
		panic(value)
	}
}
func _ra6dec83bcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6dec83bcRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6dec83bcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6dec83bcLoop)
	if !_ra6dec83bcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6dec83bcLoopMatches(signal _ra6dec83bcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6dec83bcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6dec83bcAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
