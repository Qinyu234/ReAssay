package llm

func (__ractx *_rabcfed001Ctx) _rabcfed001Cond18() bool {
	return __ractx.v9[1] != __ractx.v7 || __ractx.v9[2] != __ractx.v8
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Step20() {
	__ractx.v0.Errorf("upstream traceparent = %q, want trace=%s span=%s",
		__ractx.v2.header.Get("traceparent"), __ractx.v7, __ractx.v8)
}
func (__ractx *_rabcfed001Ctx) _rabcfed001Then19() {
	__ractx._rabcfed001Step20()
}
func (__ractx *_rabcfed001Ctx) _rabcfed001If17() {
	if __ractx._rabcfed001Cond18() {
		__ractx._rabcfed001Then19()
	}
}
func (__ractx *_rabcfed001Ctx) execute() {
	__ractx._rabcfed001Step1()
	__ractx._rabcfed001If2()
	{
		deferFn := __ractx.v3.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rabcfed001Step6()
	{
		deferFn := __ractx.v6.End
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rabcfed001Step7()
	__ractx._rabcfed001If8()
	__ractx._rabcfed001Step12()
	__ractx._rabcfed001If13()
	__ractx._rabcfed001If17()
}

var _rabcfed001Return = &struct{}{}

type _rabcfed001Loop struct {
	id        int
	breakLoop bool
}

func _rabcfed001RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabcfed001RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabcfed001Return {
		panic(value)
	}
}
func _rabcfed001RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabcfed001RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabcfed001RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabcfed001Loop)
	if !_rabcfed001LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabcfed001LoopMatches(signal _rabcfed001Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabcfed001All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabcfed001Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
