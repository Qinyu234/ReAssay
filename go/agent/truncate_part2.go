package agent

func (__ractx *_ra9522f219Ctx) _ra9522f219Loop17() {
	__ractx._ra9522f219Step18()
}
func (__ractx *_ra9522f219Ctx) _ra9522f219For15() {
	for __ractx._ra9522f219Cond16() {
		if _ra9522f219RunLoop(1, func() {
			__ractx._ra9522f219Loop17()
		}) {
			return
		}
	}
}
func (__ractx *_ra9522f219Ctx) execute() {
	__ractx._ra9522f219If1()
	__ractx._ra9522f219Step4()
	__ractx._ra9522f219If5()
	__ractx._ra9522f219Step9()
	__ractx._ra9522f219If10()
	__ractx._ra9522f219Step14()
	__ractx._ra9522f219For15()
	{
		__ractx.t1 = Result{Output: __ractx.v5, Truncated: true, FullPath: __ractx.v2}
		panic(_ra9522f219Return)
	}
}

var _ra9522f219Return = &struct{}{}

type _ra9522f219Loop struct {
	id        int
	breakLoop bool
}

func _ra9522f219RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9522f219RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9522f219Return {
		panic(value)
	}
}
func _ra9522f219RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9522f219RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9522f219RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9522f219Loop)
	if !_ra9522f219LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9522f219LoopMatches(signal _ra9522f219Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9522f219All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9522f219Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
