package world

func (__ractx *_ra401d42fdCtx) execute() {
	__ractx._ra401d42fdStep1()
	__ractx._ra401d42fdIf2()
	__ractx._ra401d42fdStep8()
	__ractx._ra401d42fdIf9()
	__ractx._ra401d42fdIf12()
	{
		__ractx.t2, __ractx.t3 = __ractx.v6.IsDir(), nil
		panic(_ra401d42fdReturn)
	}
}

var _ra401d42fdReturn = &struct{}{}

type _ra401d42fdLoop struct {
	id        int
	breakLoop bool
}

func _ra401d42fdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra401d42fdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra401d42fdReturn {
		panic(value)
	}
}
func _ra401d42fdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra401d42fdRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra401d42fdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra401d42fdLoop)
	if !_ra401d42fdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra401d42fdLoopMatches(signal _ra401d42fdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra401d42fdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra401d42fdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (w *World) ExistsFile(relative string) (result1 bool, result2 error) {
	__ractx := &_ra17ec3522Ctx{v0: w, v1: relative}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra17ec3522RecoverReturn(value)
	}()
	defer func() {
		_ra17ec3522RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra17ec3522Ctx struct {
	v0     *World
	v1     string
	t2     bool
	t3     error
	v4     string
	v5     error
	v6     error
	defers []func()
}

func (__ractx *_ra17ec3522Ctx) _ra17ec3522Cond2() bool {
	return __ractx.v0.IsHidden(__ractx.v1)
}
