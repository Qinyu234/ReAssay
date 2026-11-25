package agent

func (__ractx *_raaa421d51Ctx) _raaa421d51Case30() {
	if __ractx._raaa421d51Case23() {
		__ractx._raaa421d51CaseBody24()
		return
	} else {
		__ractx._raaa421d51SwitchDefault29()
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Case31() {
	if __ractx._raaa421d51Case17() {
		__ractx._raaa421d51CaseBody18()
		return
	} else {
		__ractx._raaa421d51Case30()
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Case32() {
	if __ractx._raaa421d51Case11() {
		__ractx._raaa421d51CaseBody12()
		return
	} else {
		__ractx._raaa421d51Case31()
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Case33() {
	if __ractx._raaa421d51Case5() {
		__ractx._raaa421d51CaseBody6()
		return
	} else {
		__ractx._raaa421d51Case32()
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Switch4() {
	__ractx.t18 = __ractx.v2.Name
	__ractx._raaa421d51Case33()
}
func (__ractx *_raaa421d51Ctx) execute() {
	__ractx._raaa421d51If1()
	__ractx._raaa421d51Switch4()
}

var _raaa421d51Return = &struct{}{}

type _raaa421d51Loop struct {
	id        int
	breakLoop bool
}

func _raaa421d51RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raaa421d51RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raaa421d51Return {
		panic(value)
	}
}
func _raaa421d51RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raaa421d51RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raaa421d51RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raaa421d51Loop)
	if !_raaa421d51LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raaa421d51LoopMatches(signal _raaa421d51Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raaa421d51All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raaa421d51Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
