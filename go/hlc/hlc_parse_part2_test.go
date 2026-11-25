package hlc

func (__ractx *_race898e4Ctx) _race898e4Step14() {
	__ractx.v6 = []string{"", "abc", "0000000000000_00000000-n",
		"0000000000000-0000000-n", "0000000000000-000000000-n",
		"00000000000000-00000000-n", "-000000000001-00000000-n", "0000000000000-0000000a-n", "0000000000000-9999999999-n"}
}
func (__ractx *_race898e4Ctx) _race898e4RangeValue16() {
	__ractx.t12 = __ractx.v6
}
func (__ractx *_race898e4Ctx) _race898e4Cond19() bool {
	return __ractx.v9 == nil
}
func (__ractx *_race898e4Ctx) _race898e4IfInit20() {
	__ractx.v8, __ractx.v9 = ParseStamp(__ractx.v7)
}
func (__ractx *_race898e4Ctx) _race898e4Step22() {
	__ractx.v0.Errorf("ParseStamp(%q) should fail, actual %+v", __ractx.v7, __ractx.v8)
}
func (__ractx *_race898e4Ctx) _race898e4Then21() {
	__ractx._race898e4Step22()
}
func (__ractx *_race898e4Ctx) _race898e4If18() {
	__ractx._race898e4IfInit20()
	if __ractx._race898e4Cond19() {
		__ractx._race898e4Then21()
	}
}
func (__ractx *_race898e4Ctx) _race898e4Loop17() {
	__ractx._race898e4If18()
}
func (__ractx *_race898e4Ctx) _race898e4Range15() {
	__ractx._race898e4RangeValue16()
	for _, __ractx.v7 = range __ractx.t12 {
		if _race898e4RunLoop(2, func() {
			__ractx._race898e4Loop17()
		}) {
			return
		}
	}
}
func (__ractx *_race898e4Ctx) execute() {
	__ractx._race898e4Step1()
	__ractx._race898e4Range2()
	__ractx._race898e4Step14()
	__ractx._race898e4Range15()
}

var _race898e4Return = &struct{}{}

type _race898e4Loop struct {
	id        int
	breakLoop bool
}

func _race898e4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _race898e4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _race898e4Return {
		panic(value)
	}
}
func _race898e4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _race898e4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _race898e4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_race898e4Loop)
	if !_race898e4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _race898e4LoopMatches(signal _race898e4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
