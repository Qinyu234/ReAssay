package bash

func (__ractx *_ra8700a831Ctx) _ra8700a831Case37() {
	if __ractx._ra8700a831Case13() {
		__ractx._ra8700a831CaseBody14()
		return
	} else {
		__ractx._ra8700a831Case36()
	}
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Switch12() {
	__ractx.t16 = __ractx.v7
	__ractx._ra8700a831Case37()
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Loop11() {
	__ractx._ra8700a831Switch12()
}
func (__ractx *_ra8700a831Ctx) _ra8700a831Range9() {
	__ractx._ra8700a831RangeValue10()
	for _, __ractx.v7 = range __ractx.t15 {
		if _ra8700a831RunLoop(1, func() {
			__ractx._ra8700a831Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_ra8700a831Ctx) execute() {
	__ractx._ra8700a831If1()
	__ractx._ra8700a831Step4()
	__ractx._ra8700a831If5()
	__ractx._ra8700a831Range9()
	{
		__ractx.t4, __ractx.t5 = __ractx.v6, nil
		panic(_ra8700a831Return)
	}
}

var _ra8700a831Return = &struct{}{}

type _ra8700a831Loop struct {
	id        int
	breakLoop bool
}

func _ra8700a831RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8700a831RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8700a831Return {
		panic(value)
	}
}
func _ra8700a831RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8700a831RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8700a831RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8700a831Loop)
	if !_ra8700a831LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8700a831LoopMatches(signal _ra8700a831Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8700a831All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8700a831Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
