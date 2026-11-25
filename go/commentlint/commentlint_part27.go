package commentlint

func (__ractx *_ra25df3199Ctx) _ra25df3199Case45() {
	if __ractx._ra25df3199Case10() {
		__ractx._ra25df3199CaseBody11()
		return
	} else {
		__ractx._ra25df3199Case44()
	}
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Case46() {
	if __ractx._ra25df3199Case7() {
		__ractx._ra25df3199CaseBody8()
		return
	} else {
		__ractx._ra25df3199Case45()
	}
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Switch6() {
	__ractx._ra25df3199Case46()
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Loop5() {
	__ractx._ra25df3199Switch6()
}
func (__ractx *_ra25df3199Ctx) _ra25df3199For2() {
	__ractx._ra25df3199Init3()
	for __ractx._ra25df3199Cond4() {
		if _ra25df3199RunLoop(1, func() {
			__ractx._ra25df3199Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra25df3199Ctx) execute() {
	__ractx._ra25df3199Step1()
	__ractx._ra25df3199For2()
	{
		__ractx.t2 = __ractx.v3
		panic(_ra25df3199Return)
	}
}

var _ra25df3199Return = &struct{}{}

type _ra25df3199Loop struct {
	id        int
	breakLoop bool
}

func _ra25df3199RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra25df3199RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra25df3199Return {
		panic(value)
	}
}
func _ra25df3199RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra25df3199RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra25df3199RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra25df3199Loop)
	if !_ra25df3199LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra25df3199LoopMatches(signal _ra25df3199Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra25df3199All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra25df3199Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
