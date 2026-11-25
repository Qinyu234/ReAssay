package store

func (__ractx *_ra44d006a9Ctx) _ra44d006a9If8() {
	if __ractx._ra44d006a9Cond9() {
		__ractx._ra44d006a9Then10()
	}
}
func (__ractx *_ra44d006a9Ctx) _ra44d006a9Cond13() bool {
	return len(__ractx.v4) != 0
}
func (__ractx *_ra44d006a9Ctx) _ra44d006a9Step15() {
	__ractx.v0.Fatalf("an invalid Create produced %d sessions", len(__ractx.v4))
}
func (__ractx *_ra44d006a9Ctx) _ra44d006a9Then14() {
	__ractx._ra44d006a9Step15()
}
func (__ractx *_ra44d006a9Ctx) _ra44d006a9If12() {
	if __ractx._ra44d006a9Cond13() {
		__ractx._ra44d006a9Then14()
	}
}
func (__ractx *_ra44d006a9Ctx) execute() {
	__ractx._ra44d006a9Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra44d006a9Step2()
	__ractx._ra44d006a9Range3()
	__ractx._ra44d006a9Step7()
	__ractx._ra44d006a9If8()
	__ractx._ra44d006a9If12()
}

var _ra44d006a9Return = &struct{}{}

type _ra44d006a9Loop struct {
	id        int
	breakLoop bool
}

func _ra44d006a9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra44d006a9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra44d006a9Return {
		panic(value)
	}
}
func _ra44d006a9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra44d006a9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra44d006a9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra44d006a9Loop)
	if !_ra44d006a9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra44d006a9LoopMatches(signal _ra44d006a9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra44d006a9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra44d006a9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
