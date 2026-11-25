package cases

func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Step42() {
	__ractx.v0.Errorf("%s has only %d source files", __ractx.v6.ID, __ractx.v9)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Then41() {
	__ractx._ra5ba70c2Step42()
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2If39() {
	if __ractx._ra5ba70c2Cond40() {
		__ractx._ra5ba70c2Then41()
	}
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Loop23() {
	__ractx._ra5ba70c2If24()
	__ractx._ra5ba70c2Step28()
	__ractx._ra5ba70c2If29()
	__ractx._ra5ba70c2Step34()
	__ractx._ra5ba70c2If35()
	__ractx._ra5ba70c2If39()
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Range21() {
	__ractx._ra5ba70c2RangeValue22()
	for _, __ractx.v6 = range __ractx.t12 {
		if _ra5ba70c2RunLoop(1, func() {
			__ractx._ra5ba70c2Loop23()
		}) {
			return
		}
	}
}
func (__ractx *_ra5ba70c2Ctx) execute() {
	__ractx._ra5ba70c2Step1()
	__ractx._ra5ba70c2If2()
	__ractx._ra5ba70c2If6()
	__ractx._ra5ba70c2If11()
	__ractx._ra5ba70c2Step16()
	__ractx._ra5ba70c2If17()
	__ractx._ra5ba70c2Range21()
}

var _ra5ba70c2Return = &struct{}{}

type _ra5ba70c2Loop struct {
	id        int
	breakLoop bool
}

func _ra5ba70c2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5ba70c2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5ba70c2Return {
		panic(value)
	}
}
func _ra5ba70c2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5ba70c2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5ba70c2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5ba70c2Loop)
	if !_ra5ba70c2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5ba70c2LoopMatches(signal _ra5ba70c2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5ba70c2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5ba70c2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
