package bash

func (__ractx *_ra964b7a8cCtx) execute() {
	__ractx._ra964b7a8cStep1()
	__ractx._ra964b7a8cIf2()
	__ractx._ra964b7a8cStep5()
	__ractx._ra964b7a8cIf6()
	__ractx._ra964b7a8cStep9()
	{
		__ractx.t2 = __ractx.v6 != "" && __ractx.v5[__ractx.v6]
		panic(_ra964b7a8cReturn)
	}
}

var _ra964b7a8cReturn = &struct{}{}

type _ra964b7a8cLoop struct {
	id        int
	breakLoop bool
}

func _ra964b7a8cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra964b7a8cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra964b7a8cReturn {
		panic(value)
	}
}
func _ra964b7a8cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra964b7a8cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra964b7a8cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra964b7a8cLoop)
	if !_ra964b7a8cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra964b7a8cLoopMatches(signal _ra964b7a8cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra964b7a8cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra964b7a8cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func effectSubcommand(argv []string) (result1 string) {
	__ractx := &_ra68bea1dbCtx{v0: argv}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra68bea1dbRecoverReturn(value)
	}()
	defer func() {
		_ra68bea1dbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra68bea1dbCtx struct {
	v0     []string
	t1     string
	v2     int
	v3     string
	defers []func()
}

func (__ractx *_ra68bea1dbCtx) _ra68bea1dbInit2() {
	__ractx.v2 = 1
}
func (__ractx *_ra68bea1dbCtx) _ra68bea1dbCond3() bool {
	return __ractx.v2 < len(__ractx.v0)
}
func (__ractx *_ra68bea1dbCtx) _ra68bea1dbStep5() {
	__ractx.v3 = __ractx.v0[__ractx.v2]
}
