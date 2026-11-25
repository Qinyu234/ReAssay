package world

func (__ractx *_ra213d151Ctx) execute() {
	__ractx._ra213d151If1()
	__ractx._ra213d151Step5()
	__ractx._ra213d151Step6()
	__ractx._ra213d151If7()
	__ractx._ra213d151Step10()
	__ractx._ra213d151If11()
	__ractx._ra213d151If15()
	{
		__ractx.t2, __ractx.t3 = __ractx.v5, nil
		panic(_ra213d151Return)
	}
}

var _ra213d151Return = &struct{}{}

type _ra213d151Loop struct {
	id        int
	breakLoop bool
}

func _ra213d151RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra213d151RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra213d151Return {
		panic(value)
	}
}
func _ra213d151RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra213d151RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra213d151RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra213d151Loop)
	if !_ra213d151LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra213d151LoopMatches(signal _ra213d151Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra213d151All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra213d151Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
