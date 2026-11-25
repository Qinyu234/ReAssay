package configuration_test

func (__ractx *_raeaca8f48Ctx) _raeaca8f48Step27() {
	__ractx.v0.Fatalf("failed Publish changed state: %+v / %+v", __ractx.v7, __ractx.v8)
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48Then26() {
	__ractx._raeaca8f48Step27()
}
func (__ractx *_raeaca8f48Ctx) _raeaca8f48If24() {
	if __ractx._raeaca8f48Cond25() {
		__ractx._raeaca8f48Then26()
	}
}
func (__ractx *_raeaca8f48Ctx) execute() {
	__ractx._raeaca8f48Step1()
	__ractx._raeaca8f48Step2()
	__ractx._raeaca8f48If3()
	__ractx._raeaca8f48If7()
	__ractx._raeaca8f48Step12()
	__ractx._raeaca8f48Step13()
	__ractx._raeaca8f48If14()
	__ractx._raeaca8f48Step19()
	__ractx._raeaca8f48If20()
	__ractx._raeaca8f48If24()
}

var _raeaca8f48Return = &struct{}{}

type _raeaca8f48Loop struct {
	id        int
	breakLoop bool
}

func _raeaca8f48RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raeaca8f48RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raeaca8f48Return {
		panic(value)
	}
}
func _raeaca8f48RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raeaca8f48RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raeaca8f48RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raeaca8f48Loop)
	if !_raeaca8f48LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raeaca8f48LoopMatches(signal _raeaca8f48Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raeaca8f48All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raeaca8f48Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
