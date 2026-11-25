package bash

func (__ractx *_ra867987f2Ctx) execute() {
	__ractx._ra867987f2Step1()
	__ractx._ra867987f2If2()
	__ractx._ra867987f2Step5()
	__ractx._ra867987f2If6()
	__ractx._ra867987f2Step9()
}

var _ra867987f2Return = &struct{}{}

type _ra867987f2Loop struct {
	id        int
	breakLoop bool
}

func _ra867987f2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra867987f2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra867987f2Return {
		panic(value)
	}
}
func _ra867987f2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra867987f2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra867987f2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra867987f2Loop)
	if !_ra867987f2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra867987f2LoopMatches(signal _ra867987f2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra867987f2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra867987f2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (r *readPaths) glob(pattern string) {
	__ractx := &_raa210684cCtx{v0: r, v1: pattern}
	defer func() {
		value := recover()
		_raa210684cRecoverReturn(value)
	}()
	defer func() {
		_raa210684cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa210684cCtx struct {
	v0     *readPaths
	v1     string
	v2     string
	v3     error
	v4     []string
	v5     string
	defers []func()
	t7     []string
}

func (__ractx *_raa210684cCtx) _raa210684cCond2() bool {
	return __ractx.v1 == ""
}
func (__ractx *_raa210684cCtx) _raa210684cThen3() {
	{
		panic(_raa210684cReturn)
	}
}
