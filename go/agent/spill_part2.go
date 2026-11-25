package agent

func (__ractx *_ra5147691cCtx) execute() {
	__ractx._ra5147691cIf1()
	__ractx._ra5147691cStep5()
	__ractx._ra5147691cIf6()
	{
		deferFn := __ractx.v5.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra5147691cIf9()
	{
		__ractx.t2, __ractx.t3 = __ractx.v5.Name(), nil
		panic(_ra5147691cReturn)
	}
}

var _ra5147691cReturn = &struct{}{}

type _ra5147691cLoop struct {
	id        int
	breakLoop bool
}

func _ra5147691cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5147691cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5147691cReturn {
		panic(value)
	}
}
func _ra5147691cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5147691cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5147691cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5147691cLoop)
	if !_ra5147691cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5147691cLoopMatches(signal _ra5147691cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5147691cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5147691cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func spillDirs() (result1 []string) {
	__ractx := &_ra85a7e17Ctx{}
	defer func() {
		value := recover()
		result1 = __ractx.t0
		_ra85a7e17RecoverReturn(value)
	}()
	defer func() {
		_ra85a7e17RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra85a7e17Ctx struct {
	t0     []string
	v1     []string
	v2     string
	v3     error
	v4     string
	v5     error
	defers []func()
}

func (__ractx *_ra85a7e17Ctx) _ra85a7e17Cond2() bool {
	return __ractx.v3 == nil && __ractx.v2 != ""
}
