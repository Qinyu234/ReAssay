package commentlint

func (__ractx *_rafe7688eeCtx) execute() {
	__ractx._rafe7688eeStep1()
	__ractx._rafe7688eeFor2()
	{
		__ractx.t2 = __ractx.v3
		panic(_rafe7688eeReturn)
	}
}

var _rafe7688eeReturn = &struct{}{}

type _rafe7688eeLoop struct {
	id        int
	breakLoop bool
}

func _rafe7688eeRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafe7688eeRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafe7688eeReturn {
		panic(value)
	}
}
func _rafe7688eeRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafe7688eeRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafe7688eeRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafe7688eeLoop)
	if !_rafe7688eeLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafe7688eeLoopMatches(signal _rafe7688eeLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafe7688eeAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafe7688eeAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func scanHTML(path string, data []byte) (result1 []Finding) {
	__ractx := &_raf455fa3bCtx{v0: path, v1: data}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_raf455fa3bRecoverReturn(value)
	}()
	defer func() {
		_raf455fa3bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf455fa3bCtx struct {
	v0     string
	v1     []byte
	t2     []Finding
	v3     []Finding
	v4     int
	v5     int
	v6     int
	v7     int
	defers []func()
}

func (__ractx *_raf455fa3bCtx) _raf455fa3bStep1() {
	__ractx.v3 = make([]Finding, 0)
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bInit3() {
	__ractx.v4 = 0
}
func (__ractx *_raf455fa3bCtx) _raf455fa3bCond4() bool {
	return __ractx.v4 < len(__ractx.v1)
}
