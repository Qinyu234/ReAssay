package world

func (__ractx *_ra380c9aeCtx) _ra380c9aeLoop26() {
	{
		__ractx.v13 = *new(Record)
	}
	__ractx._ra380c9aeIf27()
	__ractx._ra380c9aeIf31()
	__ractx._ra380c9aeStep34()
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeRange24() {
	__ractx._ra380c9aeRangeValue25()
	for __ractx.v11, __ractx.v12 = range __ractx.t16 {
		if _ra380c9aeRunLoop(1, func() {
			__ractx._ra380c9aeLoop26()
		}) {
			return
		}
	}
}
func (__ractx *_ra380c9aeCtx) execute() {
	__ractx._ra380c9aeStep1()
	__ractx._ra380c9aeIf2()
	__ractx._ra380c9aeIf5()
	__ractx._ra380c9aeStep8()
	__ractx._ra380c9aeIf9()
	__ractx._ra380c9aeStep12()
	__ractx._ra380c9aeIf13()
	__ractx._ra380c9aeIf20()
	__ractx._ra380c9aeStep23()
	__ractx._ra380c9aeRange24()
	{
		__ractx.t2, __ractx.t3 = __ractx.v10, nil
		panic(_ra380c9aeReturn)
	}
}

var _ra380c9aeReturn = &struct{}{}

type _ra380c9aeLoop struct {
	id        int
	breakLoop bool
}

func _ra380c9aeRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra380c9aeRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra380c9aeReturn {
		panic(value)
	}
}
func _ra380c9aeRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra380c9aeRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra380c9aeRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra380c9aeLoop)
	if !_ra380c9aeLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra380c9aeLoopMatches(signal _ra380c9aeLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra380c9aeAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra380c9aeAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
