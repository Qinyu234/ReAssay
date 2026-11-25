package perm

func (__ractx *_ra44443039Ctx) _ra44443039Loop9() {
	__ractx._ra44443039Step10()
	__ractx._ra44443039Range11()
}
func (__ractx *_ra44443039Ctx) _ra44443039Post18() {
	__ractx.v4++
}
func (__ractx *_ra44443039Ctx) _ra44443039For6() {
	__ractx._ra44443039Init7()
	for __ractx._ra44443039Cond8() {
		if _ra44443039RunLoop(2, func() {
			__ractx._ra44443039Loop9()
		}) {
			return
		}
		__ractx._ra44443039Post18()
	}
}
func (__ractx *_ra44443039Ctx) _ra44443039Loop5() {
	__ractx._ra44443039For6()
}
func (__ractx *_ra44443039Ctx) _ra44443039Range3() {
	__ractx._ra44443039RangeValue4()
	for _, __ractx.v3 = range __ractx.t8 {
		if _ra44443039RunLoop(1, func() {
			__ractx._ra44443039Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra44443039Ctx) execute() {
	__ractx._ra44443039Step1()
	__ractx._ra44443039Step2()
	__ractx._ra44443039Range3()
}

var _ra44443039Return = &struct{}{}

type _ra44443039Loop struct {
	id        int
	breakLoop bool
}

func _ra44443039RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra44443039RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra44443039Return {
		panic(value)
	}
}
func _ra44443039RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra44443039RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra44443039RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra44443039Loop)
	if !_ra44443039LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra44443039LoopMatches(signal _ra44443039Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra44443039All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra44443039Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
