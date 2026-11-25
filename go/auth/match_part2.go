package auth

func (__ractx *_ra385a340aCtx) _ra385a340aLoop4() {
	__ractx._ra385a340aIf5()
	__ractx._ra385a340aIf9()
	__ractx._ra385a340aIf13()
	{
		__ractx.t2 = false
		panic(_ra385a340aReturn)
	}
}
func (__ractx *_ra385a340aCtx) _ra385a340aFor2() {
	for __ractx._ra385a340aCond3() {
		if _ra385a340aRunLoop(1, func() {
			__ractx._ra385a340aLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra385a340aCtx) _ra385a340aCond18() bool {
	return __ractx.v5 < len(__ractx.v3) && __ractx.v3[__ractx.v5] == '*'
}
func (__ractx *_ra385a340aCtx) _ra385a340aStep20() {
	__ractx.v5++
}
func (__ractx *_ra385a340aCtx) _ra385a340aLoop19() {
	__ractx._ra385a340aStep20()
}
func (__ractx *_ra385a340aCtx) _ra385a340aFor17() {
	for __ractx._ra385a340aCond18() {
		if _ra385a340aRunLoop(2, func() {
			__ractx._ra385a340aLoop19()
		}) {
			return
		}
	}
}
func (__ractx *_ra385a340aCtx) execute() {
	__ractx._ra385a340aStep1()
	__ractx._ra385a340aFor2()
	__ractx._ra385a340aFor17()
	{
		__ractx.t2 = __ractx.v5 == len(__ractx.v3)
		panic(_ra385a340aReturn)
	}
}

var _ra385a340aReturn = &struct{}{}

type _ra385a340aLoop struct {
	id        int
	breakLoop bool
}

func _ra385a340aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra385a340aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra385a340aReturn {
		panic(value)
	}
}
func _ra385a340aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra385a340aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra385a340aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra385a340aLoop)
	if !_ra385a340aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra385a340aLoopMatches(signal _ra385a340aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra385a340aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
