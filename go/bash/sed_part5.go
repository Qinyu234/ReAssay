package bash

func (__ractx *_ra1e098199Ctx) _ra1e098199Case64() {
	if __ractx._ra1e098199Case50() {
		__ractx._ra1e098199CaseBody51()
		return
	} else {
		__ractx._ra1e098199Case63()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Case65() {
	if __ractx._ra1e098199Case48() {
		__ractx._ra1e098199CaseBody49()
		return
	} else {
		__ractx._ra1e098199Case64()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Case66() {
	if __ractx._ra1e098199Case46() {
		__ractx._ra1e098199CaseBody47()
		return
	} else {
		__ractx._ra1e098199Case65()
	}
}
func (__ractx *_ra1e098199Ctx) _ra1e098199Switch45() {
	__ractx.t14 = __ractx.v9
	__ractx._ra1e098199Case66()
}
func (__ractx *_ra1e098199Ctx) execute() {
	__ractx._ra1e098199Step1()
	__ractx._ra1e098199If2()
	__ractx._ra1e098199Step5()
	__ractx._ra1e098199For6()
	__ractx._ra1e098199If10()
	__ractx._ra1e098199Step13()
	__ractx._ra1e098199If14()
	__ractx._ra1e098199If17()
	__ractx._ra1e098199Step20()
	__ractx._ra1e098199If21()
	__ractx._ra1e098199If41()
	__ractx._ra1e098199Step44()
	__ractx._ra1e098199Switch45()
}

var _ra1e098199Return = &struct{}{}

type _ra1e098199Loop struct {
	id        int
	breakLoop bool
}

func _ra1e098199RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1e098199RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1e098199Return {
		panic(value)
	}
}
func _ra1e098199RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1e098199RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1e098199RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1e098199Loop)
	if !_ra1e098199LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1e098199LoopMatches(signal _ra1e098199Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1e098199All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
