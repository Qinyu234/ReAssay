package world

func (__ractx *_ra4c833a96Ctx) _ra4c833a96Case17() bool {
	return len(__ractx.v1.Pre) == 0
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Step19() {
	__ractx.v9 = Op{Kind: KindSedRestore, Path: __ractx.v1.Path, Pre: __ractx.v1.Post, Hint: __ractx.v8}
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Cond21() bool {
	return __ractx.v7 > 0
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Step23() {
	__ractx.v9.Anchor = EncodeAnchor(__ractx.v6.Lines[__ractx.v7-1], true)
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Then22() {
	__ractx._ra4c833a96Step23()
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96If20() {
	if __ractx._ra4c833a96Cond21() {
		__ractx._ra4c833a96Then22()
	}
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96CaseBody18() {
	__ractx._ra4c833a96Step19()
	__ractx._ra4c833a96If20()
	{
		__ractx.t2, __ractx.t3 = __ractx.v9, nil
		panic(_ra4c833a96Return)
	}
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96SwitchDefault24() {
	{
		__ractx.t2, __ractx.t3 = Op{Kind: KindSedRestore,
			Path: __ractx.v1.Path, Pre: __ractx.v1.Post, Post: __ractx.v1.Pre, Hint: __ractx.v8}, nil
		panic(_ra4c833a96Return)
	}
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Case25() {
	if __ractx._ra4c833a96Case17() {
		__ractx._ra4c833a96CaseBody18()
		return
	} else {
		__ractx._ra4c833a96SwitchDefault24()
	}
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Case26() {
	if __ractx._ra4c833a96Case15() {
		__ractx._ra4c833a96CaseBody16()
		return
	} else {
		__ractx._ra4c833a96Case25()
	}
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Switch14() {
	__ractx._ra4c833a96Case26()
}
func (__ractx *_ra4c833a96Ctx) execute() {
	__ractx._ra4c833a96Step1()
	__ractx._ra4c833a96If2()
	__ractx._ra4c833a96Step5()
	__ractx._ra4c833a96If6()
	__ractx._ra4c833a96Step9()
	__ractx._ra4c833a96If10()
	__ractx._ra4c833a96Step13()
	__ractx._ra4c833a96Switch14()
}

var _ra4c833a96Return = &struct{}{}

type _ra4c833a96Loop struct {
	id        int
	breakLoop bool
}

func _ra4c833a96RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4c833a96RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4c833a96Return {
		panic(value)
	}
}
func _ra4c833a96RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4c833a96RecoverLoop(id, recover())
	}()
	fn()
	return
}
