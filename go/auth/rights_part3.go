package auth

func (__ractx *_ra2519075aCtx) execute() {
	__ractx._ra2519075aIf1()
	__ractx._ra2519075aIf4()
	__ractx._ra2519075aIf7()
	__ractx._ra2519075aIf10()
	__ractx._ra2519075aIf14()
	__ractx._ra2519075aIf18()
	__ractx._ra2519075aIf22()
	__ractx._ra2519075aIf25()
	__ractx._ra2519075aIf29()
	{
		__ractx.t2 = nil
		panic(_ra2519075aReturn)
	}
}

var _ra2519075aReturn = &struct{}{}

type _ra2519075aLoop struct {
	id        int
	breakLoop bool
}

func _ra2519075aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2519075aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2519075aReturn {
		panic(value)
	}
}
func _ra2519075aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2519075aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2519075aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2519075aLoop)
	if !_ra2519075aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2519075aLoopMatches(signal _ra2519075aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2519075aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2519075aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func checkBudgetWithin(label string, child, parent int64) (result1 error) {
	__ractx := &_radf5c7c7dCtx{v0: label, v1: child, v2: parent}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_radf5c7c7dRecoverReturn(value)
	}()
	defer func() {
		_radf5c7c7dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _radf5c7c7dCtx struct {
	v0     string
	v1     int64
	v2     int64
	t3     error
	defers []func()
}

func (__ractx *_radf5c7c7dCtx) _radf5c7c7dCase2() bool {
	return __ractx.v2 == unlimitedBudget
}
