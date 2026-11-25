package modelserver_test

func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Step19() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206Then18() {
	__ractx._ra9b1e1206Step19()
}
func (__ractx *_ra9b1e1206Ctx) _ra9b1e1206If16() {
	if __ractx._ra9b1e1206Cond17() {
		__ractx._ra9b1e1206Then18()
	}
}
func (__ractx *_ra9b1e1206Ctx) execute() {
	__ractx._ra9b1e1206Step1()
	__ractx._ra9b1e1206If2()
	__ractx._ra9b1e1206If6()
	__ractx._ra9b1e1206Step10()
	__ractx._ra9b1e1206If11()
	{
		deferFn := __ractx.v8.Body.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra9b1e1206Step15()
	__ractx._ra9b1e1206If16()
	{
		__ractx.t4, __ractx.t5 = __ractx.v8, __ractx.v9
		panic(_ra9b1e1206Return)
	}
}

var _ra9b1e1206Return = &struct{}{}

type _ra9b1e1206Loop struct {
	id        int
	breakLoop bool
}

func _ra9b1e1206RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9b1e1206RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9b1e1206Return {
		panic(value)
	}
}
func _ra9b1e1206RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9b1e1206RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9b1e1206RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9b1e1206Loop)
	if !_ra9b1e1206LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9b1e1206LoopMatches(signal _ra9b1e1206Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9b1e1206All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9b1e1206Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
