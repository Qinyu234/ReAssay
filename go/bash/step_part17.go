package bash

var _rad62501a5Return = &struct{}{}

type _rad62501a5Loop struct {
	id        int
	breakLoop bool
}

func _rad62501a5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad62501a5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad62501a5Return {
		panic(value)
	}
}
func _rad62501a5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad62501a5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad62501a5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad62501a5Loop)
	if !_rad62501a5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad62501a5LoopMatches(signal _rad62501a5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad62501a5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad62501a5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseGrep(args []string) (result1 *step, result2 error) {
	__ractx := &_racf3d3bbdCtx{v0: args}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_racf3d3bbdRecoverReturn(value)
	}()
	defer func() {
		_racf3d3bbdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _racf3d3bbdCtx struct {
	v0     []string
	t1     *step
	t2     error
	v3     grepOpts
	v4     int
	v5     string
	v6     rune
	v7     []string
	v8     *step
	defers []func()
	t10    string
	t11    rune
}

func (__ractx *_racf3d3bbdCtx) _racf3d3bbdStep1() {
	__ractx.v4 = 0
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCond3() bool {
	return __ractx.v4 < len(__ractx.v0)
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdStep5() {
	__ractx.v5 = __ractx.v0[__ractx.v4]
}
func (__ractx *_racf3d3bbdCtx) _racf3d3bbdCond7() bool {
	return len(__ractx.v5) < 2 || __ractx.v5[0] != '-'
}
