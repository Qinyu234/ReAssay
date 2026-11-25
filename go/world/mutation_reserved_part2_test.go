package world

func (__ractx *_ra212fe180Ctx) _ra212fe180RangeValue15() {
	__ractx.t10 = []string{"COM10", "LPT10"}
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Cond18() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra212fe180Ctx) _ra212fe180IfInit19() {
	__ractx.v6 = __ractx.v2.WriteBytes(__ractx.v5, []byte("ok"))
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Step21() {
	__ractx.v0.Errorf("WriteBytes(%q) = %v, want success", __ractx.v5, __ractx.v6)
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Then20() {
	__ractx._ra212fe180Step21()
}
func (__ractx *_ra212fe180Ctx) _ra212fe180If17() {
	__ractx._ra212fe180IfInit19()
	if __ractx._ra212fe180Cond18() {
		__ractx._ra212fe180Then20()
	}
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Loop16() {
	__ractx._ra212fe180If17()
}
func (__ractx *_ra212fe180Ctx) _ra212fe180Range14() {
	__ractx._ra212fe180RangeValue15()
	for _, __ractx.v5 = range __ractx.t10 {
		if _ra212fe180RunLoop(3, func() {
			__ractx._ra212fe180Loop16()
		}) {
			return
		}
	}
}
func (__ractx *_ra212fe180Ctx) execute() {
	__ractx._ra212fe180Range1()
	__ractx._ra212fe180Step5()
	__ractx._ra212fe180Range6()
	__ractx._ra212fe180Range14()
}

var _ra212fe180Return = &struct{}{}

type _ra212fe180Loop struct {
	id        int
	breakLoop bool
}

func _ra212fe180RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra212fe180RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra212fe180Return {
		panic(value)
	}
}
func _ra212fe180RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra212fe180RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra212fe180RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra212fe180Loop)
	if !_ra212fe180LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra212fe180LoopMatches(signal _ra212fe180Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra212fe180All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
