package agent

func (__ractx *_rae1a80bf5Ctx) execute() {
	__ractx._rae1a80bf5Step1()
	__ractx._rae1a80bf5Step2()
	__ractx._rae1a80bf5Step3()
	__ractx._rae1a80bf5Step4()
	__ractx._rae1a80bf5Step5()
	__ractx._rae1a80bf5If6()
	{
		__ractx.t4 = __ractx.v6
		panic(_rae1a80bf5Return)
	}
}

var _rae1a80bf5Return = &struct{}{}

type _rae1a80bf5Loop struct {
	id        int
	breakLoop bool
}

func _rae1a80bf5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae1a80bf5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae1a80bf5Return {
		panic(value)
	}
}
func _rae1a80bf5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae1a80bf5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae1a80bf5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae1a80bf5Loop)
	if !_rae1a80bf5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae1a80bf5LoopMatches(signal _rae1a80bf5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae1a80bf5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae1a80bf5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
