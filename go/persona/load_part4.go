package persona

func (__ractx *_rac62960dCtx) _rac62960dThen56() {
	{
		__ractx.t2 = __ractx.v14
		panic(_rac62960dReturn)
	}
}
func (__ractx *_rac62960dCtx) _rac62960dIf53() {
	__ractx._rac62960dIfInit55()
	if __ractx._rac62960dCond54() {
		__ractx._rac62960dThen56()
	}
}
func (__ractx *_rac62960dCtx) _rac62960dStep57() {
	__ractx.v11[__ractx.v12] = clonePersona(__ractx.v13)
}
func (__ractx *_rac62960dCtx) _rac62960dLoop46() {
	__ractx._rac62960dIf47()
	__ractx._rac62960dIf50()
	__ractx._rac62960dIf53()
	__ractx._rac62960dStep57()
}
func (__ractx *_rac62960dCtx) _rac62960dRange44() {
	__ractx._rac62960dRangeValue45()
	for __ractx.v12, __ractx.v13 = range __ractx.t19 {
		if _rac62960dRunLoop(4, func() {
			__ractx._rac62960dLoop46()
		}) {
			return
		}
	}
}
func (__ractx *_rac62960dCtx) _rac62960dStep58() {
	__ractx.v0.personas[__ractx.v9.ID] = __ractx.v11
}
func (__ractx *_rac62960dCtx) _rac62960dLoop32() {
	__ractx._rac62960dIf33()
	__ractx._rac62960dIf36()
	__ractx._rac62960dIf39()
	__ractx._rac62960dStep43()
	__ractx._rac62960dRange44()
	__ractx._rac62960dStep58()
}
func (__ractx *_rac62960dCtx) _rac62960dRange30() {
	__ractx._rac62960dRangeValue31()
	for _, __ractx.v9 = range __ractx.t18 {
		if _rac62960dRunLoop(3, func() {
			__ractx._rac62960dLoop32()
		}) {
			return
		}
	}
}
func (__ractx *_rac62960dCtx) execute() {
	__ractx._rac62960dRange1()
	__ractx._rac62960dRange30()
	{
		__ractx.t2 = nil
		panic(_rac62960dReturn)
	}
}

var _rac62960dReturn = &struct{}{}

type _rac62960dLoop struct {
	id        int
	breakLoop bool
}

func _rac62960dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac62960dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac62960dReturn {
		panic(value)
	}
}
func _rac62960dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac62960dRecoverLoop(id, recover())
	}()
	fn()
	return
}
