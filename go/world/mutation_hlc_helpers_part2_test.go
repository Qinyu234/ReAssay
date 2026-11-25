package world

func (__ractx *_rad37b2396Ctx) execute() {
	__ractx._rad37b2396Step1()
	__ractx._rad37b2396If2()
	__ractx._rad37b2396If6()
	__ractx._rad37b2396Step11()
	__ractx._rad37b2396If12()
	{
		__ractx.t4 = __ractx.v9
		panic(_rad37b2396Return)
	}
}

var _rad37b2396Return = &struct{}{}

type _rad37b2396Loop struct {
	id        int
	breakLoop bool
}

func _rad37b2396RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad37b2396RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad37b2396Return {
		panic(value)
	}
}
func _rad37b2396RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad37b2396RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad37b2396RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad37b2396Loop)
	if !_rad37b2396LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad37b2396LoopMatches(signal _rad37b2396Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad37b2396All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad37b2396Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
