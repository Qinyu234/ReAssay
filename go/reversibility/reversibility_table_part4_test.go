package reversibility

func (__ractx *_raed1b9193Ctx) execute() {
	__ractx._raed1b9193Step1()
	__ractx._raed1b9193If2()
	__ractx._raed1b9193If6()
	__ractx._raed1b9193Step10()
	__ractx._raed1b9193Range11()
	__ractx._raed1b9193Range19()
	__ractx._raed1b9193Step26()
	__ractx._raed1b9193Step27()
	__ractx._raed1b9193Range28()
	__ractx._raed1b9193Range36()
	__ractx._raed1b9193Range44()
}

var _raed1b9193Return = &struct{}{}

type _raed1b9193Loop struct {
	id        int
	breakLoop bool
}

func _raed1b9193RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raed1b9193RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raed1b9193Return {
		panic(value)
	}
}
func _raed1b9193RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raed1b9193RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raed1b9193RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raed1b9193Loop)
	if !_raed1b9193LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raed1b9193LoopMatches(signal _raed1b9193Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raed1b9193All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raed1b9193Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
