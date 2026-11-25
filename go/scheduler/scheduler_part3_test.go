package scheduler

func (__ractx *_rabbab4286Ctx) _rabbab4286If3() {
	if __ractx._rabbab4286Cond4() {
		__ractx._rabbab4286Then5()
	}
}
func (__ractx *_rabbab4286Ctx) _rabbab4286Cond8() bool {
	return __ractx.v4[1].Value != "visible"
}
func (__ractx *_rabbab4286Ctx) _rabbab4286Step10() {
	__ractx.v0.Fatalf("read value = %v, want visible", __ractx.v4[1].Value)
}
func (__ractx *_rabbab4286Ctx) _rabbab4286Then9() {
	__ractx._rabbab4286Step10()
}
func (__ractx *_rabbab4286Ctx) _rabbab4286If7() {
	if __ractx._rabbab4286Cond8() {
		__ractx._rabbab4286Then9()
	}
}
func (__ractx *_rabbab4286Ctx) _rabbab4286Cond12() bool {
	return __ractx.v4[1].Started.Before(__ractx.v4[0].Ended)
}
func (__ractx *_rabbab4286Ctx) _rabbab4286Step14() {
	__ractx.v0.Fatalf("read started %v before write ended %v", __ractx.v4[1].Started, __ractx.v4[0].Ended)
}
func (__ractx *_rabbab4286Ctx) _rabbab4286Then13() {
	__ractx._rabbab4286Step14()
}
func (__ractx *_rabbab4286Ctx) _rabbab4286If11() {
	if __ractx._rabbab4286Cond12() {
		__ractx._rabbab4286Then13()
	}
}
func (__ractx *_rabbab4286Ctx) execute() {
	{
		__ractx.v1 = *new(int32)
	}
	__ractx._rabbab4286Step1()
	{
		deferFn := __ractx.v3
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rabbab4286Step2()
	__ractx._rabbab4286If3()
	__ractx._rabbab4286If7()
	__ractx._rabbab4286If11()
}

var _rabbab4286Return = &struct{}{}

type _rabbab4286Loop struct {
	id        int
	breakLoop bool
}

func _rabbab4286RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabbab4286RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabbab4286Return {
		panic(value)
	}
}
func _rabbab4286RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabbab4286RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabbab4286RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabbab4286Loop)
	if !_rabbab4286LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabbab4286LoopMatches(signal _rabbab4286Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
