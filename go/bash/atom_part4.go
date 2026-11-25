package bash

func (__ractx *_rad995b200Ctx) _rad995b200If9() {
	if __ractx._rad995b200Cond10() {
		__ractx._rad995b200Then11()
	}
}
func (__ractx *_rad995b200Ctx) _rad995b200Step12() {
	__ractx.v15, __ractx.v16, __ractx.v17, __ractx.v18 = runExternal(__ractx.v0,
		__ractx.v1, __ractx.v13, __ractx.v4, __ractx.v2.External, __ractx.v2.Env)
}
func (__ractx *_rad995b200Ctx) _rad995b200Then7() {
	__ractx._rad995b200Step8()
	__ractx._rad995b200If9()
	__ractx._rad995b200Step12()
	{
		__ractx.t5, __ractx.t6, __ractx.t7, __ractx.t8,
			__ractx.t9 = __ractx.v15, __ractx.v16, __ractx.v17, __ractx.v3, __ractx.v18
		panic(_rad995b200Return)
	}
}
func (__ractx *_rad995b200Ctx) _rad995b200If5() {
	if __ractx._rad995b200Cond6() {
		__ractx._rad995b200Then7()
	}
}
func (__ractx *_rad995b200Ctx) _rad995b200Step13() {
	__ractx.v19, __ractx.v20, __ractx.v21 = exec(__ractx.v1, __ractx.v2.Step, __ractx.v3, __ractx.v4)
}
func (__ractx *_rad995b200Ctx) _rad995b200Cond15() bool {
	return __ractx.v21 != nil
}
func (__ractx *_rad995b200Ctx) _rad995b200Then16() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v19, 1, __ractx.v20, __ractx.v3, __ractx.v21
		panic(_rad995b200Return)
	}
}
func (__ractx *_rad995b200Ctx) _rad995b200If14() {
	if __ractx._rad995b200Cond15() {
		__ractx._rad995b200Then16()
	}
}
func (__ractx *_rad995b200Ctx) execute() {
	__ractx._rad995b200If1()
	__ractx._rad995b200If5()
	__ractx._rad995b200Step13()
	__ractx._rad995b200If14()
	{
		__ractx.t5, __ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v19, 0, __ractx.v20, __ractx.v3, nil
		panic(_rad995b200Return)
	}
}

var _rad995b200Return = &struct{}{}

type _rad995b200Loop struct {
	id        int
	breakLoop bool
}

func _rad995b200RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad995b200RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad995b200Return {
		panic(value)
	}
}
func _rad995b200RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad995b200RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad995b200RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad995b200Loop)
	if !_rad995b200LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad995b200LoopMatches(signal _rad995b200Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
