package world

func (__ractx *_ra15396d25Ctx) _ra15396d25Then20() {
	{
		__ractx.t2 = __ractx.v3
		panic(_ra15396d25Return)
	}
}
func (__ractx *_ra15396d25Ctx) _ra15396d25If18() {
	if __ractx._ra15396d25Cond19() {
		__ractx._ra15396d25Then20()
	}
}
func (__ractx *_ra15396d25Ctx) _ra15396d25Loop12() {
	__ractx._ra15396d25Step13()
	__ractx._ra15396d25If14()
	__ractx._ra15396d25If18()
}
func (__ractx *_ra15396d25Ctx) _ra15396d25For10() {
	for __ractx._ra15396d25Cond11() {
		if _ra15396d25RunLoop(1, func() {
			__ractx._ra15396d25Loop12()
		}) {
			return
		}
	}
}
func (__ractx *_ra15396d25Ctx) execute() {
	__ractx._ra15396d25Step1()
	__ractx._ra15396d25If2()
	__ractx._ra15396d25If5()
	__ractx._ra15396d25Step9()
	__ractx._ra15396d25For10()
	{
		__ractx.t2 = __ractx.v3
		panic(_ra15396d25Return)
	}
}

var _ra15396d25Return = &struct{}{}

type _ra15396d25Loop struct {
	id        int
	breakLoop bool
}

func _ra15396d25RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra15396d25RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra15396d25Return {
		panic(value)
	}
}
func _ra15396d25RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra15396d25RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra15396d25RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra15396d25Loop)
	if !_ra15396d25LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra15396d25LoopMatches(signal _ra15396d25Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra15396d25All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra15396d25Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
