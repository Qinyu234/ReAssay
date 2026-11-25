package bash

func (__ractx *_racc88c6f5Ctx) _racc88c6f5Case47() {
	if __ractx._racc88c6f5Case34() {
		__ractx._racc88c6f5CaseBody35()
		return
	} else {
		__ractx._racc88c6f5Case46()
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Case48() {
	if __ractx._racc88c6f5Case28() {
		__ractx._racc88c6f5CaseBody29()
		return
	} else {
		__ractx._racc88c6f5Case47()
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Case49() {
	if __ractx._racc88c6f5Case22() {
		__ractx._racc88c6f5CaseBody23()
		return
	} else {
		__ractx._racc88c6f5Case48()
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Case50() {
	if __ractx._racc88c6f5Case3() {
		__ractx._racc88c6f5CaseBody4()
		return
	} else {
		__ractx._racc88c6f5Case49()
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Switch2() {
	__ractx.t13 = __ractx.v2.kind
	__ractx._racc88c6f5Case50()
}
func (__ractx *_racc88c6f5Ctx) execute() {
	__ractx._racc88c6f5Step1()
	__ractx._racc88c6f5Switch2()
}

var _racc88c6f5Return = &struct{}{}

type _racc88c6f5Loop struct {
	id        int
	breakLoop bool
}

func _racc88c6f5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racc88c6f5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racc88c6f5Return {
		panic(value)
	}
}
func _racc88c6f5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racc88c6f5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _racc88c6f5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racc88c6f5Loop)
	if !_racc88c6f5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racc88c6f5LoopMatches(signal _racc88c6f5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racc88c6f5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racc88c6f5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
